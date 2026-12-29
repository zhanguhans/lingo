package common

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

type verificationValue struct {
	digest    string
	attempts  int
	expiresAt time.Time
}

const (
	EmailVerificationPurpose      = "v"
	PasswordResetPurpose          = "r"
	verificationMaxAttempts       = 5
	verificationRedisKeyPrefix    = "verification:v2:"
	verificationStoreTimeout      = 2 * time.Second
	maxVerificationCodeCharacters = 32
)

var verificationMutex sync.Mutex
var verificationMap = make(map[string]verificationValue)
var VerificationValidMinutes = 10
var verificationMemoryMaxSize = 4096

var redisRevokeVerificationScript = redis.NewScript(`
local value = redis.call("GET", KEYS[1])
if not value then
  return 0
end
local separator = string.find(value, ":", 1, true)
if separator and string.sub(value, 1, separator - 1) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
end
return 0
`)

var redisVerifyVerificationScript = redis.NewScript(`
local value = redis.call("GET", KEYS[1])
if not value then
  return 0
end

local separator = string.find(value, ":", 1, true)
if not separator then
  redis.call("DEL", KEYS[1])
  return 0
end

local digest = string.sub(value, 1, separator - 1)
local attempts = tonumber(string.sub(value, separator + 1))
if not attempts then
  redis.call("DEL", KEYS[1])
  return 0
end

if digest == ARGV[1] then
  return 1
end

attempts = attempts + 1
if attempts >= tonumber(ARGV[2]) then
  redis.call("DEL", KEYS[1])
  return 0
end

local ttl = redis.call("PTTL", KEYS[1])
if ttl > 0 then
  redis.call("SET", KEYS[1], digest .. ":" .. attempts, "PX", ttl)
else
  redis.call("DEL", KEYS[1])
end
return 0
`)

var redisConsumeVerificationScript = redis.NewScript(`
local value = redis.call("GET", KEYS[1])
if not value then
  return 0
end

local separator = string.find(value, ":", 1, true)
if not separator then
  redis.call("DEL", KEYS[1])
  return 0
end

local digest = string.sub(value, 1, separator - 1)
local attempts = tonumber(string.sub(value, separator + 1))
if not attempts then
  redis.call("DEL", KEYS[1])
  return 0
end

if digest == ARGV[1] then
  redis.call("DEL", KEYS[1])
  return 1
end

attempts = attempts + 1
if attempts >= tonumber(ARGV[2]) then
  redis.call("DEL", KEYS[1])
  return 0
end

local ttl = redis.call("PTTL", KEYS[1])
if ttl > 0 then
  redis.call("SET", KEYS[1], digest .. ":" .. attempts, "PX", ttl)
else
  redis.call("DEL", KEYS[1])
end
return 0
`)

// GenerateVerificationCode creates the longer opaque tokens used for links and
// temporary credentials. Short numeric codes use GenerateNumericVerificationCode.
func GenerateVerificationCode(length int) string {
	code := strings.ReplaceAll(uuid.New().String(), "-", "")
	if length == 0 {
		return code
	}
	return code[:length]
}

func GenerateNumericVerificationCode(length int) (string, error) {
	if length < 1 || length > maxVerificationCodeCharacters {
		return "", errors.New("verification code length is out of range")
	}

	code := make([]byte, length)
	for index := range code {
		digit, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		code[index] = byte('0' + digit.Int64())
	}
	return string(code), nil
}

func RegisterVerificationCodeWithKey(key string, code string, purpose string) error {
	key = strings.TrimSpace(key)
	code = strings.TrimSpace(code)
	if key == "" || code == "" {
		return errors.New("verification key and code are required")
	}

	expiration := time.Duration(VerificationValidMinutes) * time.Minute
	storeKey := verificationStoreKey(key, purpose)
	if expiration <= 0 {
		DeleteKey(key, purpose)
		return nil
	}
	digest := verificationCodeDigest(key, purpose, code)

	if useRedisVerificationStore() {
		ctx, cancel := context.WithTimeout(context.Background(), verificationStoreTimeout)
		defer cancel()
		return RDB.Set(ctx, storeKey, digest+":0", expiration).Err()
	}

	now := time.Now()
	verificationMutex.Lock()
	defer verificationMutex.Unlock()
	pruneExpiredVerificationsLocked(now)
	if _, exists := verificationMap[storeKey]; !exists {
		for len(verificationMap) >= verificationMemoryMaxSize {
			removeOldestVerificationLocked()
		}
	}
	verificationMap[storeKey] = verificationValue{
		digest:    digest,
		expiresAt: now.Add(expiration),
	}
	return nil
}

// VerifyCodeWithKey checks a code without consuming a correct code. Incorrect
// attempts are counted and the fifth incorrect attempt invalidates the code.
func VerifyCodeWithKey(key string, code string, purpose string) bool {
	key = strings.TrimSpace(key)
	code = strings.TrimSpace(code)
	if key == "" || code == "" {
		return false
	}
	storeKey := verificationStoreKey(key, purpose)
	digest := verificationCodeDigest(key, purpose, code)

	if useRedisVerificationStore() {
		return runVerificationScript(redisVerifyVerificationScript, storeKey, digest)
	}

	now := time.Now()
	verificationMutex.Lock()
	defer verificationMutex.Unlock()
	value, exists := verificationMap[storeKey]
	if !exists {
		return false
	}
	if !now.Before(value.expiresAt) {
		delete(verificationMap, storeKey)
		return false
	}
	if verificationDigestsEqual(value.digest, digest) {
		return true
	}
	recordFailedVerificationLocked(storeKey, value)
	return false
}

// ConsumeCodeWithKey atomically verifies and removes a single-use code so
// concurrent requests cannot replay the same token.
func ConsumeCodeWithKey(key string, code string, purpose string) bool {
	key = strings.TrimSpace(key)
	code = strings.TrimSpace(code)
	if key == "" || code == "" {
		return false
	}
	storeKey := verificationStoreKey(key, purpose)
	digest := verificationCodeDigest(key, purpose, code)

	if useRedisVerificationStore() {
		return runVerificationScript(redisConsumeVerificationScript, storeKey, digest)
	}

	now := time.Now()
	verificationMutex.Lock()
	defer verificationMutex.Unlock()
	value, exists := verificationMap[storeKey]
	if !exists {
		return false
	}
	if !now.Before(value.expiresAt) {
		delete(verificationMap, storeKey)
		return false
	}
	if verificationDigestsEqual(value.digest, digest) {
		delete(verificationMap, storeKey)
		return true
	}
	recordFailedVerificationLocked(storeKey, value)
	return false
}

// RevokeVerificationCodeWithKey cleans up an undelivered code without changing
// the expiry or failed-attempt count of a replacement issued by another request.
func RevokeVerificationCodeWithKey(key string, code string, purpose string) error {
	key = strings.TrimSpace(key)
	code = strings.TrimSpace(code)
	if key == "" || code == "" {
		return nil
	}
	storeKey := verificationStoreKey(key, purpose)
	digest := verificationCodeDigest(key, purpose, code)
	if useRedisVerificationStore() {
		ctx, cancel := context.WithTimeout(context.Background(), verificationStoreTimeout)
		defer cancel()
		return redisRevokeVerificationScript.Run(ctx, RDB, []string{storeKey}, digest).Err()
	}
	verificationMutex.Lock()
	defer verificationMutex.Unlock()
	if value, exists := verificationMap[storeKey]; exists && verificationDigestsEqual(value.digest, digest) {
		delete(verificationMap, storeKey)
	}
	return nil
}

func DeleteKey(key string, purpose string) {
	key = strings.TrimSpace(key)
	if key == "" {
		return
	}
	storeKey := verificationStoreKey(key, purpose)
	if useRedisVerificationStore() {
		ctx, cancel := context.WithTimeout(context.Background(), verificationStoreTimeout)
		defer cancel()
		if err := RDB.Del(ctx, storeKey).Err(); err != nil {
			SysError(LogText("failed to delete verification code from Redis"))
		}
		return
	}

	verificationMutex.Lock()
	delete(verificationMap, storeKey)
	verificationMutex.Unlock()
}

func useRedisVerificationStore() bool {
	return RedisEnabled && RDB != nil
}

func runVerificationScript(script *redis.Script, key string, digest string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), verificationStoreTimeout)
	defer cancel()
	result, err := script.Run(
		ctx,
		RDB,
		[]string{key},
		digest,
		verificationMaxAttempts,
	).Int64()
	if err != nil {
		SysError(LogText("failed to verify verification code in Redis"))
		return false
	}
	return result == 1
}

func verificationStoreKey(key string, purpose string) string {
	hash := sha256.Sum256([]byte(purpose + "\x00" + key))
	return verificationRedisKeyPrefix + hex.EncodeToString(hash[:])
}

func verificationCodeDigest(key string, purpose string, code string) string {
	hash := sha256.Sum256([]byte(purpose + "\x00" + key + "\x00" + code))
	return hex.EncodeToString(hash[:])
}

func verificationDigestsEqual(expected string, actual string) bool {
	if len(expected) != len(actual) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(actual)) == 1
}

func recordFailedVerificationLocked(key string, value verificationValue) {
	value.attempts += 1
	if value.attempts >= verificationMaxAttempts {
		delete(verificationMap, key)
		return
	}
	verificationMap[key] = value
}

func pruneExpiredVerificationsLocked(now time.Time) {
	for key, value := range verificationMap {
		if !now.Before(value.expiresAt) {
			delete(verificationMap, key)
		}
	}
}

func removeOldestVerificationLocked() {
	var oldestKey string
	var oldestExpiry time.Time
	for key, value := range verificationMap {
		if oldestKey == "" || value.expiresAt.Before(oldestExpiry) {
			oldestKey = key
			oldestExpiry = value.expiresAt
		}
	}
	if oldestKey != "" {
		delete(verificationMap, oldestKey)
	}
}

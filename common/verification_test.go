package common

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func preserveVerificationState(t *testing.T) {
	t.Helper()

	verificationMutex.Lock()
	originalMap := verificationMap
	originalMaxSize := verificationMemoryMaxSize
	verificationMap = make(map[string]verificationValue)
	verificationMemoryMaxSize = 4096
	verificationMutex.Unlock()
	originalMinutes := VerificationValidMinutes
	VerificationValidMinutes = 10
	originalRedisEnabled, originalRDB := RedisEnabled, RDB

	t.Cleanup(func() {
		verificationMutex.Lock()
		verificationMap = originalMap
		verificationMemoryMaxSize = originalMaxSize
		verificationMutex.Unlock()
		VerificationValidMinutes = originalMinutes
		RedisEnabled, RDB = originalRedisEnabled, originalRDB
	})
}

func TestGenerateNumericVerificationCodeReturnsSixDigits(t *testing.T) {
	code, err := GenerateNumericVerificationCode(6)
	require.NoError(t, err)
	assert.Regexp(t, regexp.MustCompile(`^\d{6}$`), code)

	_, err = GenerateNumericVerificationCode(0)
	assert.Error(t, err)
}

func TestVerificationCodeCorrectCheckDoesNotConsumeButConsumeDoes(t *testing.T) {
	preserveVerificationState(t)
	const key, code = "user@example.org", "123456"
	require.NoError(t, RegisterVerificationCodeWithKey(key, code, EmailVerificationPurpose))

	assert.True(t, VerifyCodeWithKey(key, code, EmailVerificationPurpose))
	assert.True(t, ConsumeCodeWithKey(key, code, EmailVerificationPurpose))
	assert.False(t, ConsumeCodeWithKey(key, code, EmailVerificationPurpose))
}

func TestVerificationCodeIsInvalidatedAfterFiveIncorrectAttempts(t *testing.T) {
	preserveVerificationState(t)
	const key, code = "user@example.org", "123456"
	require.NoError(t, RegisterVerificationCodeWithKey(key, code, EmailVerificationPurpose))

	for range verificationMaxAttempts - 1 {
		assert.False(t, VerifyCodeWithKey(key, "000000", EmailVerificationPurpose))
	}
	assert.True(t, VerifyCodeWithKey(key, code, EmailVerificationPurpose))

	assert.False(t, ConsumeCodeWithKey(key, "999999", EmailVerificationPurpose))
	assert.False(t, ConsumeCodeWithKey(key, code, EmailVerificationPurpose))
}

func TestVerificationMemoryStoreHasAHardEntryLimit(t *testing.T) {
	preserveVerificationState(t)
	verificationMemoryMaxSize = 2

	require.NoError(t, RegisterVerificationCodeWithKey("first@example.org", "111111", EmailVerificationPurpose))
	require.NoError(t, RegisterVerificationCodeWithKey("second@example.org", "222222", EmailVerificationPurpose))
	verificationMutex.Lock()
	now := time.Now()
	first := verificationMap[verificationStoreKey("first@example.org", EmailVerificationPurpose)]
	first.expiresAt = now.Add(time.Minute)
	verificationMap[verificationStoreKey("first@example.org", EmailVerificationPurpose)] = first
	second := verificationMap[verificationStoreKey("second@example.org", EmailVerificationPurpose)]
	second.expiresAt = now.Add(2 * time.Minute)
	verificationMap[verificationStoreKey("second@example.org", EmailVerificationPurpose)] = second
	verificationMutex.Unlock()
	require.NoError(t, RegisterVerificationCodeWithKey("third@example.org", "333333", EmailVerificationPurpose))

	verificationMutex.Lock()
	assert.Len(t, verificationMap, 2)
	verificationMutex.Unlock()
	assert.False(t, ConsumeCodeWithKey("first@example.org", "111111", EmailVerificationPurpose))
	assert.True(t, ConsumeCodeWithKey("second@example.org", "222222", EmailVerificationPurpose))
	assert.True(t, ConsumeCodeWithKey("third@example.org", "333333", EmailVerificationPurpose))
}

func useVerificationMiniRedis(t *testing.T) (*miniredis.Miniredis, *redis.Client, *redis.Client) {
	t.Helper()
	server := miniredis.RunT(t)
	clientA := redis.NewClient(&redis.Options{Addr: server.Addr()})
	clientB := redis.NewClient(&redis.Options{Addr: server.Addr()})
	require.NoError(t, clientA.Ping(context.Background()).Err())
	require.NoError(t, clientB.Ping(context.Background()).Err())
	RedisEnabled, RDB = true, clientA
	t.Cleanup(func() {
		_ = clientA.Close()
		_ = clientB.Close()
	})
	return server, clientA, clientB
}

func TestVerificationCodesAreSharedAndSingleUseAcrossRedisClients(t *testing.T) {
	preserveVerificationState(t)
	server, clientA, clientB := useVerificationMiniRedis(t)
	const key, code = "shared@example.org", "123456"

	RDB = clientA
	require.NoError(t, RegisterVerificationCodeWithKey(key, code, EmailVerificationPurpose))
	storeKey := verificationStoreKey(key, EmailVerificationPurpose)
	assert.Equal(t, 10*time.Minute, server.TTL(storeKey))

	RDB = clientB
	assert.True(t, VerifyCodeWithKey(key, code, EmailVerificationPurpose))
	assert.True(t, ConsumeCodeWithKey(key, code, EmailVerificationPurpose))
	RDB = clientA
	assert.False(t, ConsumeCodeWithKey(key, code, EmailVerificationPurpose))
}

func TestRedisVerificationStoreInvalidatesAfterFiveIncorrectAttempts(t *testing.T) {
	preserveVerificationState(t)
	_, _, _ = useVerificationMiniRedis(t)
	const key, code = "redis@example.org", "123456"
	require.NoError(t, RegisterVerificationCodeWithKey(key, code, EmailVerificationPurpose))

	for range verificationMaxAttempts {
		assert.False(t, VerifyCodeWithKey(key, "000000", EmailVerificationPurpose))
	}
	assert.False(t, VerifyCodeWithKey(key, code, EmailVerificationPurpose))
}

func TestRevokeVerificationCodePreservesReplacementAndAttemptLimit(t *testing.T) {
	for _, store := range []string{"memory", "redis"} {
		t.Run(store, func(t *testing.T) {
			preserveVerificationState(t)
			RedisEnabled = false
			var server *miniredis.Miniredis
			if store == "redis" {
				server, _, _ = useVerificationMiniRedis(t)
			}
			const email, code = "replacement@example.org", "123456"
			for _, purpose := range []string{EmailVerificationPurpose, PasswordResetPurpose} {
				require.NoError(t, RegisterVerificationCodeWithKey(email, "old-code", purpose))
				require.NoError(t, RegisterVerificationCodeWithKey(email, code, purpose))
				if server != nil {
					server.FastForward(time.Minute)
				}
				for range verificationMaxAttempts {
					require.NoError(t, RevokeVerificationCodeWithKey(email, "old-code", purpose))
				}
				if server != nil {
					assert.Equal(t, 9*time.Minute, server.TTL(verificationStoreKey(email, purpose)))
				}
				for range verificationMaxAttempts - 1 {
					assert.False(t, VerifyCodeWithKey(email, "wrong", purpose))
				}
				assert.True(t, VerifyCodeWithKey(email, code, purpose))
				require.NoError(t, RevokeVerificationCodeWithKey(email, code, purpose))
				assert.False(t, ConsumeCodeWithKey(email, code, purpose))
				require.NoError(t, RevokeVerificationCodeWithKey(email, code, purpose))
			}
		})
	}
}

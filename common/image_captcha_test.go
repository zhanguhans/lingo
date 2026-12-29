package common

import (
	"bytes"
	"context"
	"encoding/base64"
	"image/png"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func preserveImageCaptchaState(t *testing.T) {
	t.Helper()
	previousRedis, previousRDB := RedisEnabled, RDB
	RedisEnabled, RDB = false, nil
	imageCaptchaMutex.Lock()
	previousStore := imageCaptchaStore
	imageCaptchaStore = make(map[string]imageCaptchaValue)
	imageCaptchaMutex.Unlock()
	t.Cleanup(func() {
		RedisEnabled, RDB = previousRedis, previousRDB
		imageCaptchaMutex.Lock()
		imageCaptchaStore = previousStore
		imageCaptchaMutex.Unlock()
	})
}

func TestImageCaptchaReturnsAReadablePngChallenge(t *testing.T) {
	challenge, answer, err := createImageCaptcha()
	require.NoError(t, err)
	require.Len(t, answer, imageCaptchaLength)
	assert.NotEmpty(t, challenge.ID)
	assert.True(t, strings.HasPrefix(challenge.Image, "data:image/png;base64,"))

	encoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(challenge.Image, "data:image/png;base64,"))
	require.NoError(t, err)
	decoded, err := png.Decode(bytes.NewReader(encoded))
	require.NoError(t, err)
	assert.Equal(t, imageCaptchaCanvasWidth, decoded.Bounds().Dx())
	assert.Equal(t, imageCaptchaCanvasHeight, decoded.Bounds().Dy())
}

func TestConsumeImageCaptchaIsSingleAttemptAndSingleUse(t *testing.T) {
	preserveImageCaptchaState(t)
	challenge, answer, err := createImageCaptcha()
	require.NoError(t, err)
	imageCaptchaMutex.Lock()
	imageCaptchaStore[challenge.ID] = imageCaptchaValue{
		digest:    imageCaptchaDigest(challenge.ID, answer),
		expiresAt: time.Now().Add(imageCaptchaTTL),
	}
	imageCaptchaMutex.Unlock()

	assert.False(t, ConsumeImageCaptcha(challenge.ID, "WRONG"), "incorrect answers must fail")
	assert.False(t, ConsumeImageCaptcha(challenge.ID, answer), "a failed attempt must spend the challenge")
}

func TestConsumeImageCaptchaAcceptsTheAnswerOnlyOnce(t *testing.T) {
	preserveImageCaptchaState(t)
	challenge, err := NewImageCaptcha()
	require.NoError(t, err)
	imageCaptchaMutex.Lock()
	value := imageCaptchaStore[challenge.ID]
	imageCaptchaMutex.Unlock()
	require.NotZero(t, value.expiresAt)

	_, answer, err := createImageCaptcha()
	require.NoError(t, err)
	imageCaptchaMutex.Lock()
	imageCaptchaStore[challenge.ID] = imageCaptchaValue{
		digest:    imageCaptchaDigest(challenge.ID, answer),
		expiresAt: time.Now().Add(imageCaptchaTTL),
	}
	imageCaptchaMutex.Unlock()

	assert.True(t, ConsumeImageCaptcha(challenge.ID, strings.ToLower(answer)))
	assert.False(t, ConsumeImageCaptcha(challenge.ID, answer), "replayed challenges must fail")
}

func TestConsumeImageCaptchaRejectsExpiredChallenges(t *testing.T) {
	preserveImageCaptchaState(t)
	challenge, answer, err := createImageCaptcha()
	require.NoError(t, err)
	imageCaptchaMutex.Lock()
	imageCaptchaStore[challenge.ID] = imageCaptchaValue{
		digest:    imageCaptchaDigest(challenge.ID, answer),
		expiresAt: time.Now().Add(-time.Second),
	}
	imageCaptchaMutex.Unlock()

	assert.False(t, ConsumeImageCaptcha(challenge.ID, answer))
}

func TestConsumeImageCaptchaAllowsOnlyOneConcurrentAttempt(t *testing.T) {
	preserveImageCaptchaState(t)
	challenge, answer, err := createImageCaptcha()
	require.NoError(t, err)
	imageCaptchaMutex.Lock()
	imageCaptchaStore[challenge.ID] = imageCaptchaValue{
		digest:    imageCaptchaDigest(challenge.ID, answer),
		expiresAt: time.Now().Add(imageCaptchaTTL),
	}
	imageCaptchaMutex.Unlock()

	var successes atomic.Int32
	var wait sync.WaitGroup
	for range 8 {
		wait.Go(func() {
			if ConsumeImageCaptcha(challenge.ID, answer) {
				successes.Add(1)
			}
		})
	}
	wait.Wait()
	assert.Equal(t, int32(1), successes.Load())
}

func TestRedisImageCaptchaIsSharedAndSingleAttempt(t *testing.T) {
	preserveImageCaptchaState(t)
	server, clientA, clientB := useVerificationMiniRedis(t)
	for _, scenario := range []string{"correct", "incorrect", "expired", "concurrent"} {
		t.Run(scenario, func(t *testing.T) {
			RDB = clientA
			challenge, err := NewImageCaptcha()
			require.NoError(t, err)
			key := imageCaptchaRedisKeyPrefix + challenge.ID
			stored, err := clientA.Get(context.Background(), key).Bytes()
			require.NoError(t, err, "the challenge must be stored in Redis")
			require.Len(t, stored, 32)
			assert.Equal(t, imageCaptchaTTL, server.TTL(key))
			// Supply a known answer at the storage boundary; the public API must
			// never expose the answer in its response.
			const answer = "ABCDE"
			digest := imageCaptchaDigest(challenge.ID, answer)
			require.NoError(t, clientA.Set(context.Background(), key, digest[:], imageCaptchaTTL).Err())
			RDB = clientB
			switch scenario {
			case "correct":
				assert.True(t, ConsumeImageCaptcha(challenge.ID, strings.ToLower(answer)))
			case "incorrect":
				assert.False(t, ConsumeImageCaptcha(challenge.ID, "WRONG"))
			case "expired":
				server.FastForward(imageCaptchaTTL)
				assert.False(t, ConsumeImageCaptcha(challenge.ID, answer))
			case "concurrent":
				var successes atomic.Int32
				var wait sync.WaitGroup
				for range 2 {
					wait.Go(func() {
						if ConsumeImageCaptcha(challenge.ID, answer) {
							successes.Add(1)
						}
					})
				}
				wait.Wait()
				assert.Equal(t, int32(1), successes.Load())
			}
			assert.False(t, ConsumeImageCaptcha(challenge.ID, answer), "a challenge cannot be reused")
		})
	}
}

func TestImageCaptchaRejectsRedisFailuresWithoutMemoryFallback(t *testing.T) {
	preserveImageCaptchaState(t)
	server, _, _ := useVerificationMiniRedis(t)
	server.SetError("ERR unavailable")
	challenge, err := NewImageCaptcha()
	assert.Error(t, err)
	assert.Empty(t, challenge.ID)

	const id, answer = "memory-only", "ABCDE"
	imageCaptchaMutex.Lock()
	imageCaptchaStore[id] = imageCaptchaValue{
		digest:    imageCaptchaDigest(id, answer),
		expiresAt: time.Now().Add(imageCaptchaTTL),
	}
	imageCaptchaMutex.Unlock()
	t.Cleanup(func() {
		imageCaptchaMutex.Lock()
		delete(imageCaptchaStore, id)
		imageCaptchaMutex.Unlock()
	})
	assert.False(t, ConsumeImageCaptcha(id, answer))
	RDB = nil
	_, err = NewImageCaptcha()
	assert.Error(t, err)
	assert.False(t, ConsumeImageCaptcha(id, answer))
}

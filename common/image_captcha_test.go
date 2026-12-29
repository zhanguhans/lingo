package common

import (
	"bytes"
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
	wait.Add(8)
	for range 8 {
		wait.Go(func() {
			defer wait.Done()
			if ConsumeImageCaptcha(challenge.ID, answer) {
				successes.Add(1)
			}
		})
	}
	wait.Wait()
	assert.Equal(t, int32(1), successes.Load())
}

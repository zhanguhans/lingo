package common

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const (
	imageCaptchaLength         = 5
	imageCaptchaTTL            = 5 * time.Minute
	imageCaptchaMaxEntries     = 4096
	imageCaptchaCanvasWidth    = 180
	imageCaptchaCanvasHeight   = 56
	imageCaptchaSourceWidth    = 90
	imageCaptchaSourceHeight   = 28
	imageCaptchaMaxIdentifier  = 128
	imageCaptchaMaxAnswerBytes = 32
	imageCaptchaAlphabet       = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	imageCaptchaRedisKeyPrefix = "image-captcha:v1:"
)

type ImageCaptchaChallenge struct {
	ID    string `json:"captcha_id"`
	Image string `json:"image"`
}

type imageCaptchaValue struct {
	digest    [sha256.Size]byte
	expiresAt time.Time
}

var (
	imageCaptchaMutex sync.Mutex
	imageCaptchaStore = make(map[string]imageCaptchaValue)
)

// GET and DEL are kept in one script for Redis versions before GETDEL.
var redisConsumeImageCaptchaScript = redis.NewScript(`
local value = redis.call("GET", KEYS[1])
if value then
  redis.call("DEL", KEYS[1])
end
return value
`)

// NewImageCaptcha creates a single-use image challenge and returns its PNG as
// a data URL. The answer never leaves the server.
func NewImageCaptcha() (ImageCaptchaChallenge, error) {
	challenge, answer, err := createImageCaptcha()
	if err != nil {
		return ImageCaptchaChallenge{}, err
	}
	digest := imageCaptchaDigest(challenge.ID, answer)
	if RedisEnabled {
		if RDB == nil {
			return ImageCaptchaChallenge{}, errors.New("image captcha Redis store is unavailable")
		}
		ctx, cancel := context.WithTimeout(context.Background(), verificationStoreTimeout)
		defer cancel()
		if err := RDB.Set(ctx, imageCaptchaRedisKeyPrefix+challenge.ID, digest[:], imageCaptchaTTL).Err(); err != nil {
			return ImageCaptchaChallenge{}, err
		}
		return challenge, nil
	}

	now := time.Now()
	imageCaptchaMutex.Lock()
	defer imageCaptchaMutex.Unlock()
	pruneImageCaptchasLocked(now)
	for len(imageCaptchaStore) >= imageCaptchaMaxEntries {
		removeOldestImageCaptchaLocked()
	}
	imageCaptchaStore[challenge.ID] = imageCaptchaValue{
		digest:    digest,
		expiresAt: now.Add(imageCaptchaTTL),
	}
	return challenge, nil
}

// ConsumeImageCaptcha verifies and removes a challenge atomically. Any attempt
// spends the challenge, preventing repeated guesses against one image.
func ConsumeImageCaptcha(id string, answer string) bool {
	id = strings.TrimSpace(id)
	answer = normalizeImageCaptchaAnswer(answer)
	if id == "" || len(id) > imageCaptchaMaxIdentifier || answer == "" || len(answer) > imageCaptchaMaxAnswerBytes {
		return false
	}
	actual := imageCaptchaDigest(id, answer)
	if RedisEnabled {
		if RDB == nil {
			SysError(LogText("Image captcha Redis store is unavailable"))
			return false
		}
		ctx, cancel := context.WithTimeout(context.Background(), verificationStoreTimeout)
		defer cancel()
		expected, err := redisConsumeImageCaptchaScript.Run(ctx, RDB, []string{imageCaptchaRedisKeyPrefix + id}).Text()
		if err != nil {
			if !errors.Is(err, redis.Nil) {
				SysError(LogText("Failed to consume image captcha in Redis"))
			}
			return false
		}
		return subtle.ConstantTimeCompare([]byte(expected), actual[:]) == 1
	}

	imageCaptchaMutex.Lock()
	value, exists := imageCaptchaStore[id]
	delete(imageCaptchaStore, id)
	imageCaptchaMutex.Unlock()
	if !exists || !time.Now().Before(value.expiresAt) {
		return false
	}

	return subtle.ConstantTimeCompare(value.digest[:], actual[:]) == 1
}

func createImageCaptcha() (ImageCaptchaChallenge, string, error) {
	idBytes := make([]byte, 18)
	if _, err := rand.Read(idBytes); err != nil {
		return ImageCaptchaChallenge{}, "", err
	}
	id := base64.RawURLEncoding.EncodeToString(idBytes)

	answerBytes := make([]byte, imageCaptchaLength)
	for index := range answerBytes {
		choice, err := secureRandomInt(len(imageCaptchaAlphabet))
		if err != nil {
			return ImageCaptchaChallenge{}, "", err
		}
		answerBytes[index] = imageCaptchaAlphabet[choice]
	}
	answer := string(answerBytes)

	imageData, err := renderImageCaptcha(answer)
	if err != nil {
		return ImageCaptchaChallenge{}, "", err
	}
	return ImageCaptchaChallenge{
		ID:    id,
		Image: "data:image/png;base64," + base64.StdEncoding.EncodeToString(imageData),
	}, answer, nil
}

func renderImageCaptcha(answer string) ([]byte, error) {
	source := image.NewRGBA(image.Rect(0, 0, imageCaptchaSourceWidth, imageCaptchaSourceHeight))
	draw.Draw(source, source.Bounds(), image.NewUniform(color.RGBA{R: 244, G: 247, B: 251, A: 255}), image.Point{}, draw.Src)

	for index, character := range answer {
		jitterX, err := secureRandomInt(3)
		if err != nil {
			return nil, err
		}
		jitterY, err := secureRandomInt(5)
		if err != nil {
			return nil, err
		}
		ink := color.RGBA{
			R: uint8(20 + index*4),
			G: uint8(55 + index*3),
			B: uint8(95 + index*5),
			A: 255,
		}
		drawer := font.Drawer{
			Dst:  source,
			Src:  image.NewUniform(ink),
			Face: basicfont.Face7x13,
			Dot:  fixed.P(7+index*15+jitterX, 19+jitterY-2),
		}
		drawer.DrawString(string(character))
	}

	canvas := image.NewRGBA(image.Rect(0, 0, imageCaptchaCanvasWidth, imageCaptchaCanvasHeight))
	xdraw.NearestNeighbor.Scale(canvas, canvas.Bounds(), source, source.Bounds(), xdraw.Src, nil)

	lineColors := []color.RGBA{
		{R: 102, G: 170, B: 212, A: 255},
		{R: 133, G: 194, B: 196, A: 255},
		{R: 156, G: 173, B: 216, A: 255},
	}
	for index := range 4 {
		startX, err := secureRandomInt(imageCaptchaCanvasWidth)
		if err != nil {
			return nil, err
		}
		startY, err := secureRandomInt(imageCaptchaCanvasHeight)
		if err != nil {
			return nil, err
		}
		endX, err := secureRandomInt(imageCaptchaCanvasWidth)
		if err != nil {
			return nil, err
		}
		endY, err := secureRandomInt(imageCaptchaCanvasHeight)
		if err != nil {
			return nil, err
		}
		drawCaptchaLine(canvas, startX, startY, endX, endY, lineColors[index%len(lineColors)])
	}

	for range 110 {
		x, err := secureRandomInt(imageCaptchaCanvasWidth)
		if err != nil {
			return nil, err
		}
		y, err := secureRandomInt(imageCaptchaCanvasHeight)
		if err != nil {
			return nil, err
		}
		canvas.SetRGBA(x, y, lineColors[(x+y)%len(lineColors)])
	}

	var encoded bytes.Buffer
	if err := png.Encode(&encoded, canvas); err != nil {
		return nil, err
	}
	if encoded.Len() == 0 {
		return nil, errors.New("empty captcha image")
	}
	return encoded.Bytes(), nil
}

func drawCaptchaLine(target *image.RGBA, startX int, startY int, endX int, endY int, ink color.RGBA) {
	dx := absInt(endX - startX)
	stepX := 1
	if startX > endX {
		stepX = -1
	}
	dy := -absInt(endY - startY)
	stepY := 1
	if startY > endY {
		stepY = -1
	}
	lineError := dx + dy
	for {
		target.SetRGBA(startX, startY, ink)
		if startX == endX && startY == endY {
			return
		}
		twiceError := 2 * lineError
		if twiceError >= dy {
			lineError += dy
			startX += stepX
		}
		if twiceError <= dx {
			lineError += dx
			startY += stepY
		}
	}
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func secureRandomInt(maxValue int) (int, error) {
	if maxValue <= 0 {
		return 0, errors.New("random value range must be positive")
	}
	value, err := rand.Int(rand.Reader, big.NewInt(int64(maxValue)))
	if err != nil {
		return 0, err
	}
	return int(value.Int64()), nil
}

func normalizeImageCaptchaAnswer(answer string) string {
	return strings.ToUpper(strings.TrimSpace(answer))
}

func imageCaptchaDigest(id string, answer string) [sha256.Size]byte {
	return sha256.Sum256([]byte(id + ":" + normalizeImageCaptchaAnswer(answer)))
}

func pruneImageCaptchasLocked(now time.Time) {
	for id, value := range imageCaptchaStore {
		if !now.Before(value.expiresAt) {
			delete(imageCaptchaStore, id)
		}
	}
}

func removeOldestImageCaptchaLocked() {
	var oldestID string
	var oldestExpiry time.Time
	for id, value := range imageCaptchaStore {
		if oldestID == "" || value.expiresAt.Before(oldestExpiry) {
			oldestID = id
			oldestExpiry = value.expiresAt
		}
	}
	if oldestID != "" {
		delete(imageCaptchaStore, oldestID)
	}
}

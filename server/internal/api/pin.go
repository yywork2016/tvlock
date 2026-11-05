package api

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"strconv"
	"strings"
	"time"

	"kidslock/server/internal/store"
)

// 家长 PIN 的口令学处理：PBKDF2-HMAC-SHA256 + 每家庭随机盐。
//
// 与 TV 端 PinHasher.kt 使用同一种编码 `迭代次数:salt(base64):hash(base64)`，
// 因此服务端生成的 verifier 可以直接下发给电视离线校验——手机与电视共用一套 PIN，
// 断网时家长仍能在电视上解锁（方案 §13）。
//
// 只存 verifier，不存明文；连错 5 次锁定 10 分钟，锁定状态落库，
// 换设备登录也不能提前解除。

const (
	pinIterations  = 20000
	pinKeyLen      = 32
	pinSaltLen     = 16
	maxPINAttempts = 5
	pinLockPeriod  = 10 * time.Minute
)

// pbkdf2SHA256 是 RFC 8018 PBKDF2 的最小实现。
// 不引第三方包，避免离线构建时依赖 x/crypto 的下载。
func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	prf := hmac.New(sha256.New, password)
	hashLen := prf.Size()
	blocks := (keyLen + hashLen - 1) / hashLen
	out := make([]byte, 0, blocks*hashLen)
	buf := make([]byte, 4)
	u := make([]byte, hashLen)
	t := make([]byte, hashLen)
	for block := 1; block <= blocks; block++ {
		prf.Reset()
		prf.Write(salt)
		buf[0] = byte(block >> 24)
		buf[1] = byte(block >> 16)
		buf[2] = byte(block >> 8)
		buf[3] = byte(block)
		prf.Write(buf)
		u = prf.Sum(u[:0])
		copy(t, u)
		for i := 1; i < iter; i++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(u[:0])
			for j := 0; j < hashLen; j++ {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}

// makePINVerifier 生成 `迭代次数:salt:hash`，与 TV 端格式一致。
func makePINVerifier(pin string) (string, error) {
	salt := make([]byte, pinSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	sum := pbkdf2SHA256([]byte(pin), salt, pinIterations, pinKeyLen)
	return strconv.Itoa(pinIterations) + ":" +
		base64.StdEncoding.EncodeToString(salt) + ":" +
		base64.StdEncoding.EncodeToString(sum), nil
}

// verifyPINVerifier 常量时间比对；格式非法一律返回 false。
func verifyPINVerifier(pin, verifier string) bool {
	parts := strings.Split(verifier, ":")
	if len(parts) != 3 {
		return false
	}
	iter, err := strconv.Atoi(parts[0])
	if err != nil || iter <= 0 || iter > 2_000_000 {
		return false
	}
	salt, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil || len(salt) == 0 {
		return false
	}
	want, err := base64.StdEncoding.DecodeString(parts[2])
	if err != nil || len(want) == 0 {
		return false
	}
	got := pbkdf2SHA256([]byte(pin), salt, iter, len(want))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// legacyPINHash 是历史版本的单轮摘要（无盐），仅用于老库平滑升级。
func legacyPINHash(familyID, pin string) string {
	sum := sha256.Sum256([]byte(familyID + ":" + pin))
	return hexString(sum[:])
}

func hexString(b []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, v := range b {
		out[i*2] = digits[v>>4]
		out[i*2+1] = digits[v&0x0f]
	}
	return string(out)
}

// pinLockedFor 返回剩余锁定时间；未锁定返回 0。
func pinLockedFor(s *store.FamilySettings) time.Duration {
	if s == nil || s.PINLockedUntil == "" {
		return 0
	}
	until, err := store.ParseTS(s.PINLockedUntil)
	if err != nil {
		return 0
	}
	if d := until.Sub(store.Now()); d > 0 {
		return d
	}
	return 0
}

func pinRemainingAttempts(s *store.FamilySettings) int {
	if s == nil {
		return maxPINAttempts
	}
	left := maxPINAttempts - s.PINFailCount
	if left < 0 {
		return 0
	}
	return left
}

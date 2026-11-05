package api

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type devLoginReq struct {
	Openid   string `json:"openid"`
	Nickname string `json:"nickname"`
}

// devLogin 是 M2 阶段的 Mock 家长登录，后续替换为微信 code2Session。
func (h *Handler) devLogin(c *gin.Context) {
	if !h.cfg.DevLoginEnabled {
		fail(c, forbidden("dev login is disabled; configure KIDSLOCK_WX_APPID/SECRET, or set KIDSLOCK_DEV_LOGIN=true for local development"))
		return
	}
	var req devLoginReq
	_ = c.ShouldBindJSON(&req)

	user, family, children, isNew, err := h.st.DevLogin(req.Openid, req.Nickname)
	if err != nil {
		fail(c, err)
		return
	}

	token, expiresIn, err := h.issueParentToken(user.ID)
	if err != nil {
		fail(c, err)
		return
	}

	ok(c, gin.H{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   expiresIn,
		"login_mode":   "dev-login",
		"user":         user,
		"family":       family,
		"children":     children,
		"is_new":       isNew,
	})
}

// issueParentToken 是家长 JWT 的唯一签发入口，dev-login 与 wx-login 共用。
func (h *Handler) issueParentToken(userID string) (string, int, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub": userID,
		"typ": "parent",
		"iat": now.Unix(),
		"exp": now.Add(h.cfg.ParentTokenTTL).Unix(),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(h.cfg.JWTSecret))
	if err != nil {
		return "", 0, err
	}
	return signed, int(h.cfg.ParentTokenTTL.Seconds()), nil
}

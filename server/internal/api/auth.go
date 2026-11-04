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
	var req devLoginReq
	_ = c.ShouldBindJSON(&req)

	user, family, children, isNew, err := h.st.DevLogin(req.Openid, req.Nickname)
	if err != nil {
		fail(c, err)
		return
	}

	now := time.Now()
	expires := now.Add(h.cfg.ParentTokenTTL)
	claims := jwt.MapClaims{
		"sub": user.ID,
		"typ": "parent",
		"iat": now.Unix(),
		"exp": expires.Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(h.cfg.JWTSecret))
	if err != nil {
		fail(c, err)
		return
	}

	ok(c, gin.H{
		"access_token": signed,
		"token_type":   "Bearer",
		"expires_in":   int(h.cfg.ParentTokenTTL.Seconds()),
		"user":         user,
		"family":       family,
		"children":     children,
		"is_new":       isNew,
	})
}

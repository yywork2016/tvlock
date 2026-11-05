package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type wxLoginReq struct {
	Code     string `json:"code"`
	Nickname string `json:"nickname"`
}

type code2SessionResp struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

// wxLogin 用 wx.login 的 code 换取 openid。
// 未配置 KIDSLOCK_WX_APPID / KIDSLOCK_WX_APPSECRET 时返回 40401，
// 小程序 request.js 会据此回退到 dev-login，保证本地开发仍可完整走通。
func (h *Handler) wxLogin(c *gin.Context) {
	if h.cfg.WxAppID == "" || h.cfg.WxAppSecret == "" {
		if h.cfg.DevLoginEnabled {
			fail(c, notFound("wx login not configured; use /v1/auth/dev-login"))
		} else {
			fail(c, notFound("wx login not configured; dev-login is disabled on this server"))
		}
		return
	}
	var req wxLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	code := strings.TrimSpace(req.Code)
	if code == "" {
		fail(c, badRequest("code required"))
		return
	}

	openid, sessionKey, err := h.code2Session(code)
	if err != nil {
		fail(c, badRequest(err.Error()))
		return
	}
	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		nickname = "微信用户"
	}
	user, family, children, isNew, err := h.st.DevLogin("wx_"+openid, nickname)
	if err != nil {
		fail(c, err)
		return
	}
	// 虚拟支付的用户态签名（signature）要用 session_key 算，每次登录都会刷新，
	// 这里必须覆盖保存；保存失败不阻断登录，只是用户暂时无法下单。
	if sessionKey != "" {
		if err := h.st.SetWxSessionKey(user.ID, sessionKey); err != nil {
			log.Printf("save session key for %s: %v", user.ID, err)
		}
	}
	token, expiresIn, err := h.issueParentToken(user.ID)
	if err != nil {
		fail(c, err)
		return
	}

	h.audit("parent", user.ID, "auth.wx_login", user.ID, gin.H{"is_new": isNew}, c.ClientIP())
	ok(c, gin.H{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   expiresIn,
		"login_mode":   "wx-login",
		"user":         user,
		"family":       family,
		"children":     children,
		"is_new":       isNew,
	})
}

func (h *Handler) code2Session(code string) (string, string, error) {
	endpoint := "https://api.weixin.qq.com/sns/jscode2session?" + url.Values{
		"appid":      {h.cfg.WxAppID},
		"secret":     {h.cfg.WxAppSecret},
		"js_code":    {code},
		"grant_type": {"authorization_code"},
	}.Encode()

	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Get(endpoint)
	if err != nil {
		return "", "", fmt.Errorf("微信登录服务不可达，请稍后重试")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if err != nil {
		return "", "", fmt.Errorf("微信登录响应读取失败")
	}
	var out code2SessionResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", "", fmt.Errorf("微信登录响应解析失败")
	}
	if out.ErrCode != 0 || out.OpenID == "" {
		msg := out.ErrMsg
		if msg == "" {
			msg = "code2session 未返回 openid"
		}
		return "", "", fmt.Errorf("微信登录失败：%s", msg)
	}
	return out.OpenID, out.SessionKey, nil
}

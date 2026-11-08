package api

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	codeOK           = 0
	codeBadRequest   = 40001
	codeUnauthorized = 40101
	codeForbidden    = 40301
	codeNotFound     = 40401
	codeConflict     = 40901
	// codeDailyLimit 表示今日可观看时长已用完，TV 据此进入「今日结束」而非报错重试。
	codeDailyLimit  = 40902
	codeExpired     = 41001
	codeTooMany     = 42901
	codeNoQuestion  = 42201
	codeInternal    = 50001
	codeUnavailable = 50301
)

type apiError struct {
	Status int
	Code   int
	Msg    string
}

func (e *apiError) Error() string { return e.Msg }

func badRequest(msg string) *apiError { return &apiError{http.StatusBadRequest, codeBadRequest, msg} }
func unauthorized(msg string) *apiError {
	return &apiError{http.StatusUnauthorized, codeUnauthorized, msg}
}
func forbidden(msg string) *apiError  { return &apiError{http.StatusForbidden, codeForbidden, msg} }
func notFound(msg string) *apiError   { return &apiError{http.StatusNotFound, codeNotFound, msg} }
func conflict(msg string) *apiError   { return &apiError{http.StatusConflict, codeConflict, msg} }
func expiredErr(msg string) *apiError { return &apiError{http.StatusGone, codeExpired, msg} }
func tooMany(msg string) *apiError    { return &apiError{http.StatusTooManyRequests, codeTooMany, msg} }

// unavailable 用于「外部依赖未配置/不可用」，与参数错误区分开，
// 前端可以据此提示去配置而不是让用户反复改请求。
func unavailable(msg string) *apiError {
	return &apiError{http.StatusServiceUnavailable, codeUnavailable, msg}
}

// dailyLimitErr 携带额度明细，TV 可以直接展示「今日已用 60/60 分钟」。
func dailyLimitErr(msg string) *apiError {
	return &apiError{http.StatusConflict, codeDailyLimit, msg}
}

type envelope struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Data      any    `json:"data,omitempty"`
	RequestID string `json:"requestId,omitempty"`
}

func ok(c *gin.Context, data any) {
	c.JSON(http.StatusOK, envelope{Code: codeOK, Message: "ok", Data: data, RequestID: requestID(c)})
}

func fail(c *gin.Context, err error) {
	var ae *apiError
	if errors.As(err, &ae) {
		c.AbortWithStatusJSON(ae.Status, envelope{Code: ae.Code, Message: ae.Msg, RequestID: requestID(c)})
		return
	}
	log.Printf("request %s failed: %v", requestID(c), err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, envelope{Code: codeInternal, Message: "internal error", RequestID: requestID(c)})
}

func requestID(c *gin.Context) string {
	if v, ok := c.Get(ctxRequestID); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

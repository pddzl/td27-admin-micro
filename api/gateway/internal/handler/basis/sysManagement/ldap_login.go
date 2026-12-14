package sysManagement

import (
	"context"
	"net/http"

	"td27/api/gateway/internal/svc"
	"td27/pkg/api"
	"td27/rpc/basis/types/sysManagement/user_pb"
)

type LdapLoginHandler struct {
	svcCtx *svc.ServiceContext
}

func NewLdapLoginHandler(svcCtx *svc.ServiceContext) *LdapLoginHandler {
	return &LdapLoginHandler{svcCtx: svcCtx}
}

func (h *LdapLoginHandler) LdapLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username  string `json:"username" validate:"required"`
		Password  string `json:"password" validate:"required"`
		CaptchaId string `json:"captcha_id" validate:"required"`
		Captcha   string `json:"captcha" validate:"required"`
	}

	if err := api.DecodeAndValidate(r.Body, &req); err != nil {
		api.FailWithRequest(w, http.StatusBadRequest, err.Error())
		return
	}

	if !GetCaptchaStore().Verify(req.CaptchaId, req.Captcha, true) {
		api.FailWithRequest(w, http.StatusBadRequest, "invalid or expired captcha")
		return
	}

	resp, err := h.svcCtx.UserClient.LdapLogin(context.Background(), &user_pb.LdapLoginReq{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		api.FailWithRequest(w, http.StatusOK, err.Error())
		return
	}

	api.OkWithDetailed(w, resp, "登录成功")
}

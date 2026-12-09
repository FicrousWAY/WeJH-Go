package userCenterClient

import (
	"encoding/json"
	"wejh-go/app/apiException"
	"wejh-go/app/utils/fetch"
	"wejh-go/config/api/userCenterApi"
)

type UserCenterResponse struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

func FetchHandleOfPost(form map[string]any, url userCenterApi.UserCenterApi) (*UserCenterResponse, error) {
	f := fetch.Fetch{}
	f.Init()
	res, err := f.PostJsonForm(userCenterApi.UserCenterHost+string(url), form)
	if err != nil {
		return nil, apiException.RequestError
	}
	rc := UserCenterResponse{}
	err = json.Unmarshal(res, &rc)
	if err != nil {
		return nil, apiException.RequestError
	}
	return &rc, nil
} // 向用户中心发送 JSON 请求并解析响应

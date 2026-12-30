// Package userCenterClient 是统一用户中心的客户端，把对方的响应码映射为旧版业务错误。
package userCenterClient

import (
	"wejh-go/app/apiException"
	"wejh-go/app/infrastructure/httpclient"
)

// Client 是统一用户中心客户端。
type Client struct {
	host string
}

// New 创建客户端；host 以 / 结尾（biz.user_center.host）。
func New(host string) *Client {
	return &Client{host: host}
} // 创建统一用户中心客户端

// Login 校验学号与密码。
func (c *Client) Login(studentID, password string) error {
	code, err := c.post("api/auth", map[string]any{"stu_id": studentID, "password": password})
	if err != nil {
		return err
	}
	switch code {
	case 200:
		return nil
	case 404:
		return apiException.UserNotFind
	case 409:
		return apiException.NoThatPasswordOrWrong
	}
	return apiException.ServerError
} // 校验学号与密码

// Register 免验证注册；对方表示账号已激活时返回 ReactiveError。未列出的响应码视为成功（旧版行为）。
func (c *Client) Register(studentID, password, iid, email string) error {
	code, err := c.post("api/activation/notVerify", map[string]any{"stu_id": studentID, "password": password, "iid": iid, "email": email})
	if err != nil {
		return err
	}
	switch code {
	case 400, 402:
		return apiException.StudentNumAndIidError
	case 401:
		return apiException.PwdError
	case 403:
		return apiException.ReactiveError
	}
	return nil
} // 免验证注册

// DeleteAccount 注销账号；401 视为已注销（旧版行为）。
func (c *Client) DeleteAccount(studentID, iid string) error {
	code, err := c.post("api/del", map[string]any{"stuid": studentID, "iid": iid})
	if err != nil {
		return err
	}
	switch code {
	case 200, 401:
		return nil
	case 400:
		return apiException.StudentNumAndIidError
	}
	return apiException.ServerError
} // 注销账号

// ResetPassword 重置密码。
func (c *Client) ResetPassword(studentID, iid, password string) error {
	code, err := c.post("api/repass", map[string]any{"stuid": studentID, "iid": iid, "pwd": password})
	if err != nil {
		return err
	}
	switch code {
	case 200:
		return nil
	case 400:
		return apiException.StudentNumAndIidError
	case 401:
		return apiException.PwdError
	case 413:
		return apiException.UpdateSame
	}
	return apiException.ServerError
} // 重置密码

// post 发送 JSON 请求并返回响应码；传输失败或响应无法解析时为 RequestError。
func (c *Client) post(path string, body map[string]any) (int, error) {
	var session httpclient.Session
	var resp struct {
		Code int `json:"code"`
	}
	if err := session.PostJSON(c.host+path, body, &resp); err != nil {
		return 0, apiException.RequestError
	}
	return resp.Code, nil
} // 请求统一用户中心

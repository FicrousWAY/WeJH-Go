// Package wechatClient 是微信小程序登录接口的客户端。应用只用到 code2Session 这一个接口。
package wechatClient

import (
	"fmt"
	"net/url"

	"wejh-go/app/infrastructure/httpclient"
)

const code2SessionURL = "https://api.weixin.qq.com/sns/jscode2session"

// Client 是微信小程序客户端。
type Client struct {
	endpoint, appID, appSecret string
}

// New 创建微信小程序客户端。
func New(appID, appSecret string) *Client {
	return &Client{endpoint: code2SessionURL, appID: appID, appSecret: appSecret}
} // 创建微信小程序客户端

// OpenID 用小程序 wx.login 得到的 code 换取用户的 openID。
func (c *Client) OpenID(code string) (string, error) {
	query := url.Values{"appid": {c.appID}, "secret": {c.appSecret}, "js_code": {code}, "grant_type": {"authorization_code"}}
	var resp struct {
		ErrCode int64  `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
		OpenID  string `json:"openid"`
	}
	var session httpclient.Session
	if err := session.Get(c.endpoint+"?"+query.Encode(), &resp); err != nil {
		return "", err
	}
	if resp.ErrCode != 0 {
		return "", fmt.Errorf("code2Session: errcode=%d, errmsg=%s", resp.ErrCode, resp.ErrMsg)
	}
	return resp.OpenID, nil
} // 换取 openID

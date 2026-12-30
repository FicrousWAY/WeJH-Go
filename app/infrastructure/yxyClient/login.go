package yxyClient

import (
	"math/rand/v2"
	"net/url"

	"wejh-go/app/apiException"
)

// userInfo 是登录接口返回的用户信息。
type userInfo struct {
	UID            string `mapstructure:"uid"`
	BindCardStatus int    `mapstructure:"bind_card_status"`
}

// NewDeviceID 生成易校园设备号：32 位随机字母与数字。
func NewDeviceID() string {
	const letters = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	id := make([]byte, 32)
	for i := range id {
		id[i] = letters[rand.IntN(len(letters))]
	}
	return string(id)
} // 生成易校园设备号

// SecurityToken 取发送验证码所需的安全令牌；与旧版一致，不检查响应码。
func (c *Client) SecurityToken(deviceID string) (string, error) {
	r, err := c.get(pathSecurityToken, url.Values{"device_id": {deviceID}})
	if err != nil {
		return "", err
	}
	data, err := decode[struct {
		SecurityToken string `mapstructure:"security_token"`
	}](r)
	return data.SecurityToken, err
} // 获取安全令牌

// SendCode 发送登录验证码；手机号没有注册易校园时返回 NotBindYxy。
func (c *Client) SendCode(securityToken, deviceID, phoneNum string) error {
	r, err := c.post(pathSendCode, map[string]string{
		"phone_num": phoneNum, "security_token": securityToken, "captcha": "", "device_id": deviceID,
	})
	if err != nil {
		return err
	}
	if err := r.check(errorCodes{110005: apiException.WrongPhoneNum, 110006: apiException.SendVerificationCodeLimit}); err != nil {
		return err
	}
	if r.Data.(map[string]interface{})["user_exists"] == false { // 成功响应必须带数据，缺失时 panic（旧版行为）
		return apiException.NotBindYxy
	}
	return nil
} // 发送登录验证码

// LoginByCode 以验证码登录，返回易校园 uid；没有绑定校园卡时返回 NotBindCard。
func (c *Client) LoginByCode(code, deviceID, phoneNum string) (string, error) {
	r, err := c.post(pathLoginByCode, map[string]string{"phone_num": phoneNum, "code": code, "device_id": deviceID})
	if err != nil {
		return "", err
	}
	err = r.check(errorCodes{
		110005: apiException.WrongPhoneNum,
		110007: apiException.WrongVerificationCode,
		110008: apiException.WrongVerificationCode,
	})
	if err != nil {
		return "", err
	}
	data, err := decode[userInfo](r)
	if err != nil {
		return "", err
	}
	if data.BindCardStatus == 0 {
		return "", apiException.NotBindCard
	}
	return data.UID, nil
} // 验证码登录

// silentLogin 在后台刷新易校园会话。旧版在返回校园卡结果之前等待它完成并忽略其结果，
// 用户因此多等一次外部往返；改为后台执行后请求照常发出，响应不再等待。
func (c *Client) silentLogin(deviceID, uid, phoneNum string) {
	c.background.Add(1)
	go func() {
		defer c.background.Done()
		_, _ = c.post(pathSilentLogin, map[string]string{"uid": uid, "device_id": deviceID, "phone_num": phoneNum})
	}() // 刷新会话
} // 后台静默登录

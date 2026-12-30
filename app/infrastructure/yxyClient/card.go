package yxyClient

import (
	"context"
	"net/url"

	"wejh-go/app/apiException"
)

// 校园卡接口共有的业务错误。
var cardErrors = errorCodes{
	100101: apiException.YxySessionExpired,
	100102: apiException.YxySessionExpired,
	100103: apiException.NotBindCard,
}

// cardRecordErrors 在公共错误之外增加了查询时间格式错误。
var cardRecordErrors = errorCodes{
	100002: apiException.ParamError,
	100101: apiException.YxySessionExpired,
	100102: apiException.YxySessionExpired,
	100103: apiException.NotBindCard,
}

type cardRecord struct {
	Address string `json:"address" mapstructure:"address"`
	Money   string `json:"money" mapstructure:"money"`
	Time    string `json:"time" mapstructure:"time"`
}

// CardBalance 查询校园卡余额，成功后在后台刷新会话。
func (c *Client) CardBalance(deviceID, uid, phoneNum string) (interface{}, error) {
	data, err := query[struct {
		Balance string `mapstructure:"balance"`
	}](c, pathCardBalance, url.Values{"device_id": {deviceID}, "uid": {uid}}, cardErrors)
	if err != nil {
		return nil, err
	}
	c.silentLogin(deviceID, uid, phoneNum)
	return data.Balance, nil
} // 校园卡余额

// CardRecords 查询校园卡消费记录，成功后在后台刷新会话。
func (c *Client) CardRecords(deviceID, uid, phoneNum, queryTime string) (interface{}, error) {
	data, err := query[struct {
		List []cardRecord `mapstructure:"list"`
	}](c, pathCardRecords, url.Values{"device_id": {deviceID}, "uid": {uid}, "query_time": {queryTime}}, cardRecordErrors)
	if err != nil {
		return nil, err
	}
	c.silentLogin(deviceID, uid, phoneNum)
	return data.List, nil
} // 校园卡消费记录

// ForgetCardToken 删除校园卡授权令牌缓存；该键由易校园服务写入同一个 Redis，删除失败时忽略。
func (c *Client) ForgetCardToken(ctx context.Context, uid string) {
	_ = c.cache.Del(ctx, "card:auth_token:"+uid)
} // 删除授权令牌缓存

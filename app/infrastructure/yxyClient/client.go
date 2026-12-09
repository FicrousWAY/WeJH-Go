// Package yxyClient 把旧版 yxyServices（易校园 HTTP 客户端及其房间号、用电记录的 Redis 缓存）适配为 yxy.Client 端口。
package yxyClient

import (
	"context"

	"wejh-go/app/application/yxy"

	"github.com/go-redis/redis/v8"
)

// Client 是 yxy.Client 的实现。
type Client struct{}

var _ yxy.Client = Client{}

// BusInfo 查询校车信息。
func (Client) BusInfo(search string) (interface{}, error) {
	return GetBusInfo(search)
} // 校车信息

// BusAnnouncement 查询校车公告。
func (Client) BusAnnouncement(page, pageSize int) (interface{}, error) {
	return GetAnnouncement(page, pageSize)
} // 校车公告

// CardBalance 查询校园卡余额（*string）。
func (Client) CardBalance(deviceID, uid, phoneNum string) (interface{}, error) {
	return GetCardBalance(deviceID, uid, phoneNum)
} // 校园卡余额

// CardRecords 查询校园卡消费记录，返回旧版响应中的 List。
func (Client) CardRecords(deviceID, uid, phoneNum, queryTime string) (interface{}, error) {
	records, err := GetCardConsumptionRecord(deviceID, uid, phoneNum, queryTime)
	if err != nil {
		return nil, err
	}
	return records.List, nil
} // 校园卡消费记录

// ElecBalance 查询电费余额。
func (Client) ElecBalance(uid, campus string) (interface{}, error) {
	return ElectricityBalance(uid, campus)
} // 电费余额

// ElecRoomStrConcat 取房间号（Redis 缓存 7 天）。
func (Client) ElecRoomStrConcat(uid, campus string) (string, error) {
	room, err := GetElecRoomStrConcat(uid, campus)
	if err != nil {
		return "", err
	}
	return *room, nil
} // 电费房间号

// ElecRechargeRecords 查询充值记录，返回 List。
func (Client) ElecRechargeRecords(uid, campus, page, room string) (interface{}, error) {
	records, err := ElectricityRechargeRecords(uid, campus, page, room)
	if err != nil {
		return nil, err
	}
	return records.List, nil
} // 电费充值记录

// ElecConsumptionRecords 查询用电记录（Redis 缓存到当天午夜），返回 List。
func (Client) ElecConsumptionRecords(uid, campus, room string) (interface{}, error) {
	records, err := GetElecConsumptionRecords(uid, campus, room)
	if err != nil {
		return nil, err
	}
	return records.List, nil
} // 电费使用记录

// TokenCache 返回删除校园卡授权令牌缓存的函数（后台 context，忽略错误）。
func TokenCache(client *redis.Client) yxy.TokenCache {
	return func(uid string) {
		_ = client.Del(context.Background(), "card:auth_token:"+uid)
	} // 删除令牌缓存
} // 构造令牌缓存删除函数

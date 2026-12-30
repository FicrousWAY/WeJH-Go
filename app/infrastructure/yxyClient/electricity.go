package yxyClient

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"time"

	"wejh-go/app/apiException"

	"github.com/go-redis/redis/v8"
)

var (
	elecBalanceErrors = errorCodes{100103: apiException.NotBindCard, 110102: apiException.CampusMismatch}
	elecRecordErrors  = errorCodes{110103: apiException.CampusMismatch}
)

type elecBalance struct {
	DisplayRoomName string  `json:"display_room_name" mapstructure:"display_room_name"`
	RoomStrConcat   string  `json:"room_str_concat" mapstructure:"room_str_concat"`
	Soc             float64 `json:"soc" mapstructure:"surplus"`
}

type rechargeRecord struct {
	Money    string `json:"money" mapstructure:"money"`
	Datetime string `json:"datetime" mapstructure:"datetime"`
}

// consumptionRecords 的 JSON 形式同时是 Redis 缓存的格式，新旧版本共用。
type consumptionRecords struct {
	List []struct {
		Used     string `json:"used" mapstructure:"usage"`
		Datetime string `json:"datetime" mapstructure:"datetime"`
	} `json:"list" mapstructure:"list"`
}

func (c *Client) elecBalance(uid, campus string) (elecBalance, error) {
	return query[elecBalance](c, pathElecBalance, url.Values{"uid": {uid}, "campus": {campus}}, elecBalanceErrors)
} // 请求电费余额

// ElecBalance 查询电费余额。
func (c *Client) ElecBalance(uid, campus string) (interface{}, error) {
	return c.elecBalance(uid, campus)
} // 电费余额

// ElecRoomStrConcat 取房间号，缓存 7 天。
func (c *Client) ElecRoomStrConcat(ctx context.Context, uid, campus string) (string, error) {
	key := "elec:room_str_concat:" + campus + ":" + uid
	room, err := c.cache.Get(ctx, key).Result()
	if !errors.Is(err, redis.Nil) {
		return room, err
	}
	balance, err := c.elecBalance(uid, campus)
	if err != nil {
		return "", err
	}
	return balance.RoomStrConcat, c.cache.Set(ctx, key, balance.RoomStrConcat, 7*24*time.Hour).Err()
} // 电费房间号

// ElecRechargeRecords 查询充值记录。
func (c *Client) ElecRechargeRecords(uid, campus, page, room string) (interface{}, error) {
	data, err := query[struct {
		List []rechargeRecord `mapstructure:"list"`
	}](c, pathElecRecharge, url.Values{"uid": {uid}, "campus": {campus}, "page": {page}, "room_str_concat": {room}}, elecRecordErrors)
	return data.List, err
} // 电费充值记录

// ElecConsumptionRecords 查询用电记录，缓存到当天午夜。
func (c *Client) ElecConsumptionRecords(ctx context.Context, uid, campus, room string) (interface{}, error) {
	key := "elec:consumption_records:" + room
	cached, err := c.cache.Get(ctx, key).Bytes()
	if err == nil {
		var records consumptionRecords
		err = json.Unmarshal(cached, &records)
		return records.List, err
	}
	if !errors.Is(err, redis.Nil) {
		return nil, err
	}
	records, err := query[consumptionRecords](c, pathElecConsumption, url.Values{"uid": {uid}, "campus": {campus}, "room_str_concat": {room}}, elecRecordErrors)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(records)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	midnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	return records.List, c.cache.Set(ctx, key, raw, midnight.Sub(now)).Err()
} // 电费使用记录

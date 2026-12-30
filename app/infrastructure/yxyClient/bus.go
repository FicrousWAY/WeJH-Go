package yxyClient

import (
	"net/url"
	"strconv"
)

type busInfo struct {
	UpdatedAt string `json:"updated_at" mapstructure:"updated_at"`
	List      []struct {
		Name     string   `json:"name" mapstructure:"name"`
		Price    int      `json:"price" mapstructure:"price"`
		Stations []string `json:"stations" mapstructure:"stations"`
		BusTime  []struct {
			DepartureTime string `json:"departure_time" mapstructure:"departure_time"`
			RemainSeats   int    `json:"remain_seats" mapstructure:"remain_seats"`
			OrderedSeats  int    `json:"ordered_seats" mapstructure:"ordered_seats"`
		} `json:"bus_time" mapstructure:"bus_time"`
	} `json:"list" mapstructure:"list"`
}

type busAnnouncement struct {
	UpdatedAt string `json:"updated_at" mapstructure:"updated_at"`
	Total     int    `json:"total" mapstructure:"total"`
	List      []struct {
		Title       string   `json:"title" mapstructure:"title"`
		Author      string   `json:"author" mapstructure:"author"`
		PublishedAt string   `json:"published_at" mapstructure:"published_at"`
		Abstract    string   `json:"abstract" mapstructure:"abstract"`
		Content     []string `json:"content" mapstructure:"content"`
	} `json:"list" mapstructure:"list"`
}

// BusInfo 查询校车信息。
func (c *Client) BusInfo(search string) (interface{}, error) {
	return query[busInfo](c, pathBusInfo, url.Values{"search": {search}}, nil)
} // 校车信息

// BusAnnouncement 查询校车公告。
func (c *Client) BusAnnouncement(page, pageSize int) (interface{}, error) {
	return query[busAnnouncement](c, pathBusAnnouncement, url.Values{"page": {strconv.Itoa(page)}, "page_size": {strconv.Itoa(pageSize)}}, nil)
} // 校车公告

package funnelClient

import (
	"net/url"
	"wejh-go/app/apiException"
	"wejh-go/app/application/academic"
	"wejh-go/config/api/funnelApi"
)

func GetCurrentBorrow(u academic.Credentials) (interface{}, error) {
	if u.OauthPassword == "" {
		return nil, apiException.NoThatPasswordOrWrong
	}
	form := url.Values{}
	form.Add("username", u.StudentID)
	form.Add("password", u.OauthPassword)
	return FetchHandleOfPost(form, funnelApi.FunnelHost, funnelApi.LibraryCurrent)
} // 查询图书馆当前借阅

func GetHistoryBorrow(u academic.Credentials) (interface{}, error) {
	if u.OauthPassword == "" {
		return nil, apiException.NoThatPasswordOrWrong
	}
	form := url.Values{}
	form.Add("username", u.StudentID)
	form.Add("password", u.OauthPassword)

	return FetchHandleOfPost(form, funnelApi.FunnelHost, funnelApi.LibraryHistory)
} // 查询图书馆历史借阅

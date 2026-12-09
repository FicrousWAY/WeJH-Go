package funnelClient

import (
	"net/url"
	"wejh-go/app/application/academic"
	"wejh-go/config/api/funnelApi"
)

func genTermForm(u academic.Credentials, year, term string, loginType funnelApi.LoginType) url.Values {
	var password string

	if loginType == funnelApi.Oauth {
		password = u.OauthPassword
	} else {
		password = u.ZFPassword
	}

	form := url.Values{}
	form.Add("username", u.StudentID)
	form.Add("password", password)
	form.Add("type", string(loginType))
	form.Add("year", year)
	form.Add("term", term)
	return form
} // 构造学期类查询表单

func GetClassTable(u academic.Credentials, year, term, host string, loginType funnelApi.LoginType) (interface{}, error) {
	form := genTermForm(u, year, term, loginType)
	return FetchHandleOfPost(form, host, funnelApi.ZFClassTable)
} // 查询课表

func GetScore(u academic.Credentials, year, term, host string, loginType funnelApi.LoginType) (interface{}, error) {
	form := genTermForm(u, year, term, loginType)
	return FetchHandleOfPost(form, host, funnelApi.ZFScore)
} // 查询期末成绩

func GetMidTermScore(u academic.Credentials, year, term, host string, loginType funnelApi.LoginType) (interface{}, error) {
	form := genTermForm(u, year, term, loginType)
	return FetchHandleOfPost(form, host, funnelApi.ZFMidTermScore)
} // 查询期中成绩

func GetExam(u academic.Credentials, year, term, host string, loginType funnelApi.LoginType) (interface{}, error) {
	form := genTermForm(u, year, term, loginType)
	return FetchHandleOfPost(form, host, funnelApi.ZFExam)
} // 查询考试安排

func GetRoom(u academic.Credentials, year, term, campus, weekday, week, sections, host string, loginType funnelApi.LoginType) (interface{}, error) {
	form := genTermForm(u, year, term, loginType)
	form.Add("campus", campus)
	form.Add("weekday", weekday)
	form.Add("week", week)
	form.Add("sections", sections)
	return FetchHandleOfPost(form, host, funnelApi.ZFRoom)
} // 查询空教室

func BindPassword(u academic.Credentials, year, term, host string, loginType funnelApi.LoginType) (interface{}, error) {
	var password string
	if loginType == "ZF" {
		password = u.ZFPassword
	} else if loginType == "OAUTH" {
		password = u.OauthPassword
	}
	form := url.Values{}
	form.Add("username", u.StudentID)
	form.Add("password", password)
	form.Add("type", string(loginType))
	form.Add("year", year)
	form.Add("term", term)
	return FetchHandleOfPost(form, host, funnelApi.ZFClassTable)
} // 以课表查询校验教务/统一身份认证密码

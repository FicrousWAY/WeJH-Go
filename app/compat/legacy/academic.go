package legacy

import (
	"errors"

	"wejh-go/app/apiException"
	"wejh-go/app/application/academic"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// 以下请求体与旧版 zfController 一致（含 binding 规则）。
type termForm struct {
	Year string `json:"year" binding:"required"`
	Term string `json:"term" binding:"required"`
}
type roomForm struct {
	Year     string `json:"year" binding:"required"`
	Term     string `json:"term" binding:"required"`
	Campus   string `json:"campus" binding:"required"`
	Weekday  string `json:"weekday" binding:"required"`
	Sections string `json:"sections" binding:"required"`
	Week     string `json:"week" binding:"required"`
}

// academicError 把查询错误映射回旧版：缓存错误为系统异常，其余原样交给 AbortWithError。
func academicError(c *gin.Context, err error) {
	var cacheErr academic.CacheError
	if errors.As(err, &cacheErr) {
		apiException.AbortWithException(c, apiException.ServerError, cacheErr.Err)
		return
	}
	apiException.AbortWithError(c, err)
} // 映射查询错误

// termQuery 是课表、成绩、期中成绩、考试共用的适配逻辑：先解码请求体，再检查登录。
func termQuery(c *gin.Context, svc academic.Service, users user.Service, kind string) {
	var postForm termForm
	if err := c.ShouldBindJSON(&postForm); err != nil {
		apiException.AbortWithException(c, apiException.ParamError, err)
		return
	}
	u, err := currentUser(c, users)
	if err != nil {
		apiException.AbortWithException(c, apiException.NotLogin, err)
		return
	}
	result, err := svc.Term(c, u, kind, postForm.Year, postForm.Term)
	if err != nil {
		academicError(c, err)
		return
	}
	utils.JsonSuccessResponse(c, result)
} // 学期类查询

// GetClassTable 适配 POST /api/func/zf/classtable。
func GetClassTable(svc academic.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		termQuery(c, svc, users, academic.ClassTable)
	} // 查询课表
} // 适配旧版课表

// GetScore 适配 POST /api/func/zf/score。
func GetScore(svc academic.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		termQuery(c, svc, users, academic.Score)
	} // 查询期末成绩
} // 适配旧版期末成绩

// GetMidTermScore 适配 POST /api/func/zf/midtermscore。
func GetMidTermScore(svc academic.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		termQuery(c, svc, users, academic.MidTermScore)
	} // 查询期中成绩
} // 适配旧版期中成绩

// GetExam 适配 POST /api/func/zf/exam。
func GetExam(svc academic.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		termQuery(c, svc, users, academic.Exam)
	} // 查询考试
} // 适配旧版考试

// GetRoom 适配 POST /api/func/zf/room。
func GetRoom(svc academic.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm roomForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		u, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		result, err := svc.Room(c, u, academic.RoomQuery{Year: postForm.Year, Term: postForm.Term, Campus: postForm.Campus,
			Weekday: postForm.Weekday, Sections: postForm.Sections, Week: postForm.Week})
		if err != nil {
			academicError(c, err)
			return
		}
		utils.JsonSuccessResponse(c, result)
	} // 查询空教室
} // 适配旧版空教室

// libraryQuery 是图书馆两个接口共用的适配逻辑（无请求体）。
func libraryQuery(c *gin.Context, users user.Service, query func(u *user.User) (interface{}, error)) {
	u, err := currentUser(c, users)
	if err != nil {
		apiException.AbortWithException(c, apiException.NotLogin, err)
		return
	}
	list, err := query(u)
	if err != nil {
		apiException.AbortWithError(c, err)
		return
	}
	utils.JsonSuccessResponse(c, list)
} // 图书馆查询

// GetLibraryCurrent 适配 POST /api/func/library/current。
func GetLibraryCurrent(svc academic.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		libraryQuery(c, users, func(u *user.User) (interface{}, error) { return svc.LibraryCurrent(c, u) }) // 当前借阅
	} // 查询当前借阅
} // 适配旧版当前借阅

// GetLibraryHistory 适配 POST /api/func/library/history。
func GetLibraryHistory(svc academic.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		libraryQuery(c, users, func(u *user.User) (interface{}, error) { return svc.LibraryHistory(c, u) }) // 历史借阅
	} // 查询历史借阅
} // 适配旧版历史借阅

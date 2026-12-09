package legacy

import (
	"net/http"
	"time"

	"wejh-go/app/apiException"
	"wejh-go/app/application/sysconfig"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// 以下请求体与旧版 adminController/init.go 一致（无 binding 规则）。
type systemInfoForm struct {
	YearValue          string `json:"yearValue"`
	TermValue          string `json:"termValue"`
	TermStartDateValue string `json:"termStartDateValue"`
	ScoreYearValue     string `json:"scoreYearValue"`
	ScoreTermValue     string `json:"scoreTermValue"`
	SchoolBusUrlValue  string `json:"schoolBusUrlValue"`
	JpgUrlValue        string `json:"jpgUrlValue"`
	FileUrlValue       string `json:"fileUrlValue"`
	RegisterTips       string `json:"registerTips"`
}
type encryptForm struct {
	EncryptKey string `json:"encryptKey"`
}

// SetInit 适配 GET /api/init；与旧版一致，出错时写入系统异常后仍继续写成功响应。
func SetInit(store *sysconfig.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := store.SetInit(); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
		}
		utils.JsonSuccessResponse(c, nil)
	} // 标记已初始化
} // 适配旧版初始化

// ResetInit 适配 GET /api/admin/set/reset。
func ResetInit(store *sysconfig.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := store.ResetInit(); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 重置初始化状态
} // 适配旧版重置初始化

// SetSystemInfo 适配 POST /api/systeminfo 与 POST /api/admin/set/systeminfo。
func SetSystemInfo(store *sysconfig.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm systemInfoForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		err := store.SetSystemInfo(sysconfig.SystemInfo{Year: postForm.YearValue, Term: postForm.TermValue,
			TermStartDate: postForm.TermStartDateValue, ScoreYear: postForm.ScoreYearValue, ScoreTerm: postForm.ScoreTermValue,
			JpgURL: postForm.JpgUrlValue, FileURL: postForm.FileUrlValue, RegisterTips: postForm.RegisterTips, SchoolBusURL: postForm.SchoolBusUrlValue})
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 设置系统信息
} // 适配旧版设置系统信息

// SetEncryptKey 适配 POST /api/encrypt 与 POST /api/admin/set/encrypt。
func SetEncryptKey(store *sysconfig.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm encryptForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if err := store.SetEncryptKey(postForm.EncryptKey); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 设置加密密钥
} // 适配旧版设置加密密钥

// Info 适配 POST /api/info：学期第几周按学期开始日期所在周的周一起算，未开学为 -1（算法与旧版一致）。
func Info(store *sysconfig.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		term, schoolBusURL, jpgURL, fileURL, registerTips := store.Info()
		startTime, _ := time.ParseInLocation("2006-01-02", term.StartDate, time.Local)
		currentTime := time.Now()
		daysToMonday := (int(time.Monday) - int(startTime.Weekday()) + 7) % 7
		weekStart := startTime.AddDate(0, 0, daysToMonday)
		today := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), 0, 0, 0, 0, time.Local)
		days := int(today.Sub(weekStart) / (24 * time.Hour))
		week := -1
		if days >= 0 {
			week = days/7 + 1
		}
		utils.JsonSuccessResponse(c, gin.H{
			"time":          currentTime,
			"is_begin":      week > 0,
			"termStartDate": term.StartDate,
			"termYear":      term.Year,
			"term":          term.Term,
			"scoreYear":     term.ScoreYear,
			"scoreTerm":     term.ScoreTerm,
			"week":          week,
			"schoolBusUrl":  schoolBusURL,
			"jpgUrl":        jpgURL,
			"fileUrl":       fileURL,
			"registerTips":  registerTips,
		})
	} // 返回系统信息
} // 适配旧版系统信息

// GetBusConfig 适配 GET /api/func/bus/config：未配置时返回 NotFound，否则 302 跳转。
func GetBusConfig(store *sysconfig.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		url := store.BusConfigURL()
		if url == "" {
			apiException.AbortWithException(c, apiException.NotFound, nil)
			return
		}
		c.Redirect(http.StatusFound, url)
	} // 跳转校车配置
} // 适配旧版校车配置

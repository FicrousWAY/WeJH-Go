package legacy

import (
	"net/http"
	"net/url"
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

// busConfigForm 与 upstream main 的 adminController.busConfigForm 一致（PR #119）。
type busConfigForm struct {
	URL string `json:"url" binding:"required"`
}

type encryptForm struct {
	EncryptKey string `json:"encryptKey"`
}

// SetInit 适配 GET /api/init；与旧版一致，出错时写入系统异常后仍继续写成功响应。
//
//	@Summary		完成初始化
//	@Description	标记系统已初始化，之后只开放其余接口。仅在初始化前开放，无需登录。写入失败时旧版先写 200500 信封再写成功信封，正文是两个 JSON 拼接。成功时 data 为 null。
//	@Tags			init
//	@Produce		json
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404]
//	@x-init-state	"uninitialized"
//	@Router			/init [get]
func SetInit(store *sysconfig.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := store.SetInit(); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
		}
		utils.JsonSuccessResponse(c, nil)
	} // 标记已初始化
} // 适配旧版初始化

// ResetInit 适配 GET /api/admin/set/reset。
//
//	@Summary		重置初始化状态
//	@Description	重置后系统回到未初始化状态，只开放 /init、/encrypt、/systeminfo。成功时 data 为 null。
//	@Tags			admin
//	@Produce		json
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200502,200503]
//	@x-auth			"admin"
//	@x-init-state	"initialized"
//	@Router			/admin/set/reset [get]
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
//
//	@Summary		设置系统信息
//	@Description	只写入非空字段。同一处理函数也挂在初始化前的 POST /systeminfo。成功时 data 为 null。
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			body	body		systemInfoForm	true	"系统信息"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"admin"
//	@x-init-state	"initialized"
//	@Router			/admin/set/systeminfo [post]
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
//
//	@Summary		设置加密密钥
//	@Description	同一处理函数也挂在初始化前的 POST /encrypt。成功时 data 为 null。
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			body	body		encryptForm	true	"密钥"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"admin"
//	@x-init-state	"initialized"
//	@Router			/admin/set/encrypt [post]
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

// systemInfoDTO 是 /api/info 的 data；字段按 JSON 键的字母序声明，与旧版 gin.H 的输出顺序逐字节一致。
type systemInfoDTO struct {
	FileURL       string    `json:"fileUrl"`       // 文件地址前缀
	IsBegin       bool      `json:"is_begin"`      // 是否已开学（week > 0）
	JpgURL        string    `json:"jpgUrl"`        // 图片地址前缀
	RegisterTips  string    `json:"registerTips"`  // 注册提示
	SchoolBusURL  string    `json:"schoolBusUrl"`  // 校车页面地址
	ScoreTerm     string    `json:"scoreTerm"`     // 成绩查询学期
	ScoreYear     string    `json:"scoreYear"`     // 成绩查询学年
	Term          string    `json:"term"`          // 当前学期
	TermStartDate string    `json:"termStartDate"` // 学期开始日期（YYYY-MM-DD）
	TermYear      string    `json:"termYear"`      // 当前学年
	Time          time.Time `json:"time"`          // 服务器当前时间
	Week          int       `json:"week"`          // 当前教学周，未开学为 -1
}

// Info 适配 POST /api/info：学期第几周按学期开始日期所在周的周一起算，未开学为 -1（算法与旧版一致）。
//
//	@Summary		系统信息
//	@Description	返回当前学期、教学周、成绩学期与若干地址前缀。系统初始化后可用，无需登录。
//	@Tags			system
//	@Produce		json
//	@Success		200	{object}	Envelope{data=systemInfoDTO}
//	@x-error-codes	[200404]
//	@x-init-state	"initialized"
//	@Router			/info [post]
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
		utils.JsonSuccessResponse(c, systemInfoDTO{
			FileURL:       fileURL,
			IsBegin:       week > 0,
			JpgURL:        jpgURL,
			RegisterTips:  registerTips,
			SchoolBusURL:  schoolBusURL,
			ScoreTerm:     term.ScoreTerm,
			ScoreYear:     term.ScoreYear,
			Term:          term.Term,
			TermStartDate: term.StartDate,
			TermYear:      term.Year,
			Time:          currentTime,
			Week:          week,
		})
	} // 返回系统信息
} // 适配旧版系统信息

// GetBusConfig 适配 GET /api/func/bus/config：未配置时返回 NotFound，否则 302 跳转。
//
//	@Summary		跳转校车配置
//	@Description	已配置时 302 跳转到配置地址（正文为 text/html）；未配置时返回 200404。
//	@Tags			bus
//	@Produce		json,html
//	@Success		302		{string}	string	"跳转到校车配置地址"
//	@Header			302		{string}	Location	"校车配置地址"
//	@Success		200		{object}	Envelope	"未配置时的 200404 信封"
//	@x-error-codes	[200404,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/func/bus/config [get]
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

// 以下两个函数只承载初始化前挂载点的 Swagger 注解：同一处理函数挂在 /init 组（无需登录、仅初始化前开放）
// 与 /admin/set 组（管理员、仅初始化后开放），一个注解块无法同时表达两种 x-auth 与 x-init-state。

// setEncryptKeyBeforeInit 对应 POST /api/encrypt（处理函数为 SetEncryptKey）。
//
//	@Summary		设置加密密钥（初始化前）
//	@Description	与 /admin/set/encrypt 相同的处理函数。仅在系统初始化前开放，无需登录。成功时 data 为 null。
//	@Tags			init
//	@Accept			json
//	@Produce		json
//	@Param			body	body		encryptForm	true	"密钥"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501]
//	@x-init-state	"uninitialized"
//	@Router			/encrypt [post]
func setEncryptKeyBeforeInit() {} // 仅用于文档

// setSystemInfoBeforeInit 对应 POST /api/systeminfo（处理函数为 SetSystemInfo）。
//
//	@Summary		设置系统信息（初始化前）
//	@Description	与 /admin/set/systeminfo 相同的处理函数。仅在系统初始化前开放，无需登录。只写入非空字段。成功时 data 为 null。
//	@Tags			init
//	@Accept			json
//	@Produce		json
//	@Param			body	body		systemInfoForm	true	"系统信息"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501]
//	@x-init-state	"uninitialized"
//	@Router			/systeminfo [post]
func setSystemInfoBeforeInit() {} // 仅用于文档

// SetBusConfig 适配 POST /api/admin/set/busconfig（upstream main 6c9d098 / PR #119 新增，D-055）；
// 与 upstream 一致：地址必须是带主机名的 http 或 https URL，保存后由 GET /api/func/bus/config 跳转。
//
//	@Summary		设置校车配置地址
//	@Description	url 必填，且必须是带主机名的 http 或 https 地址（否则 200501）。保存后 GET /func/bus/config 跳转到该地址。成功时 data 为 null。
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			body	body		busConfigForm	true	"校车配置地址"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"admin"
//	@x-init-state	"initialized"
//	@Router			/admin/set/busconfig [post]
func SetBusConfig(store *sysconfig.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var form busConfigForm
		if err := c.ShouldBindJSON(&form); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		u, err := url.Parse(form.URL)
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		if err := store.SetBusConfigURL(form.URL); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 校验并保存校车配置地址
} // 适配 upstream 设置校车配置地址

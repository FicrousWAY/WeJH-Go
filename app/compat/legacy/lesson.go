package legacy

import (
	"wejh-go/app/apiException"
	"wejh-go/app/application/lesson"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
)

// lessonDTO 复刻旧版 models.Lesson 的 JSON 字段名与顺序（主键键名为 "ID"）。
type lessonDTO struct {
	ID          int    `json:"ID"`
	Username    string `json:"username"`
	Campus      string `json:"campus"`
	LessonName  string `json:"lessonName"`
	LessonPlace string `json:"lessonPlace"`
	Sections    string `json:"sections"`
	Week        string `json:"week"`
	Weekday     string `json:"weekday"`
	Term        string `json:"term"`
	Year        string `json:"year"`
}

// 以下请求体与旧版 lessonController 中的定义逐字段一致（含 binding 规则）。
type lessonForm struct {
	ID          int    `json:"ID"`
	Campus      string `json:"campus" binding:"required"`
	LessonName  string `json:"lessonName" binding:"required"`
	LessonPlace string `json:"lessonPlace" binding:"required"`
	Sections    string `json:"sections" binding:"required"`
	Week        string `json:"week" binding:"required"`
	Weekday     string `json:"weekday" binding:"required"`
	Term        string `json:"term" binding:"required"`
	Year        string `json:"year" binding:"required"`
}
type fetchLessonForm struct {
	Term string `json:"term" binding:"required"`
	Year string `json:"year" binding:"required"`
}
type deleteLessonForm struct {
	ID int `json:"ID" binding:"required"`
}

// CreateLesson 适配 POST /api/func/lesson/create。
//
//	@Summary		新增自定义课程
//	@Description	先校验请求体再检查登录（与旧版顺序一致）。成功时 data 为 null。
//	@Tags			lesson
//	@Accept			json
//	@Produce		json
//	@Param			body	body		lessonForm	true	"课程（ID 被忽略）"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/func/lesson/create [post]
func CreateLesson(svc lesson.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm lessonForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		user, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		if err := svc.Create(c, postForm.toLesson(0, user.Username)); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 为当前用户创建课程
} // 适配旧版创建课程

// GetLesson 适配 POST /api/func/lesson/get。
//
//	@Summary		查询自定义课程
//	@Description	按学年与学期返回当前用户的自定义课程。
//	@Tags			lesson
//	@Accept			json
//	@Produce		json
//	@Param			body	body		fetchLessonForm	true	"学年与学期"
//	@Success		200		{object}	LessonListEnvelope
//	@x-error-codes	[200404,200500,200501,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/func/lesson/get [post]
func GetLesson(svc lesson.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm fetchLessonForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		user, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		list, err := svc.List(c, user.Username, postForm.Term, postForm.Year)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, toLessonDTOs(list))
	} // 查询当前用户某学期的课程
} // 适配旧版查询课程

// UpdateLesson 适配 POST /api/func/lesson/update；ID 为 0 时与旧版一样返回参数错误。
//
//	@Summary		修改自定义课程
//	@Description	ID 为 0 时返回 200501。只更新属于当前用户的课程（D-049 修复 Q-004）：不属于本人或不存在的 ID 不做任何修改，仍返回成功。成功时 data 为 null。
//	@Tags			lesson
//	@Accept			json
//	@Produce		json
//	@Param			body	body		lessonForm	true	"课程"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/func/lesson/update [post]
func UpdateLesson(svc lesson.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm lessonForm
		if err := c.ShouldBindJSON(&postForm); err != nil || postForm.ID == 0 {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		user, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		if err := svc.Update(c, postForm.toLesson(postForm.ID, user.Username)); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 更新当前用户的课程
} // 适配旧版更新课程

// DeleteLesson 适配 POST /api/func/lesson/delete；按 D-049 修复 Q-004：读取会话用户，只删除本人的课程。
//
//	@Summary		删除自定义课程
//	@Description	只删除属于当前用户的课程（D-049 修复 Q-004）：不属于本人或不存在的 ID 不做任何删除，仍返回成功；会话对应的用户不存在时返回 200503。成功时 data 为 null。
//	@Tags			lesson
//	@Accept			json
//	@Produce		json
//	@Param			body	body		deleteLessonForm	true	"课程 ID"
//	@Success		200		{object}	Envelope
//	@x-error-codes	[200404,200500,200501,200503]
//	@x-auth			"login"
//	@x-init-state	"initialized"
//	@Router			/func/lesson/delete [post]
func DeleteLesson(svc lesson.Service, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm deleteLessonForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		user, err := currentUser(c, users)
		if err != nil {
			apiException.AbortWithException(c, apiException.NotLogin, err)
			return
		}
		if err := svc.Delete(c, int64(postForm.ID), user.Username); err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, nil)
	} // 删除当前用户的课程
} // 适配旧版删除课程

func (f lessonForm) toLesson(id int, username string) lesson.Lesson {
	return lesson.Lesson{ID: int64(id), Username: username, Campus: f.Campus, LessonName: f.LessonName, LessonPlace: f.LessonPlace,
		Sections: f.Sections, Week: f.Week, Weekday: f.Weekday, Term: f.Term, Year: f.Year}
} // 请求体映射为应用层课程

// toLessonDTOs 保持 nil 与空切片的区别（null 与 []）。
func toLessonDTOs(list []lesson.Lesson) []lessonDTO {
	if list == nil {
		return nil
	}
	out := make([]lessonDTO, 0, len(list))
	for _, l := range list {
		out = append(out, lessonDTO{ID: int(l.ID), Username: l.Username, Campus: l.Campus, LessonName: l.LessonName, LessonPlace: l.LessonPlace,
			Sections: l.Sections, Week: l.Week, Weekday: l.Weekday, Term: l.Term, Year: l.Year})
	}
	return out
} // 映射为旧版课程 DTO

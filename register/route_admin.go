package register

import (
	"wejh-go/app/compat/legacy"

	"github.com/gin-gonic/gin"
)

// 注册杂项路由
func adminRouterInit(r *gin.RouterGroup, deps dependencies) {

	admin := r.Group("/admin", legacy.RequireAdmin(deps.user))
	{
		admin.GET("/check", legacy.CheckAdmin(deps.user))
		announcement := admin.Group("/announcement")
		{
			announcement.POST("/create", legacy.CreateAnnouncement(deps.announcement))
			announcement.POST("/delete", legacy.DeleteAnnouncement(deps.announcement))
			announcement.POST("/update", legacy.UpdateAnnouncement(deps.announcement))
		}
		applist := admin.Group("/applist")
		{
			applist.POST("/create", legacy.CreateAppList(deps.applist))
			applist.POST("/delete", legacy.DeleteAppList(deps.applist))
			applist.POST("/update", legacy.UpdateAppList(deps.applist))
		}
		schoolbus := admin.Group("/schoolbus")
		{
			schoolbus.POST("/create", legacy.CreateSchoolBus(deps.schoolBus))
			schoolbus.POST("/delete", legacy.DeleteSchoolBus(deps.schoolBus))
			schoolbus.POST("/update", legacy.UpdateSchoolBus(deps.schoolBus))
		}
		set := admin.Group("/set")
		{
			set.GET("/reset", legacy.ResetInit(deps.sysconfig))
			set.POST("/encrypt", legacy.SetEncryptKey(deps.sysconfig))
			set.POST("/systeminfo", legacy.SetSystemInfo(deps.sysconfig))
			set.POST("/busconfig", legacy.SetBusConfig(deps.sysconfig)) // upstream main PR #119（D-055）
		}
		user := admin.Group("/user")
		{
			user.POST("/create", legacy.CreateAdminAccount(deps.user))
			user.GET("/status", legacy.GetUserBindStatus(deps.user))
		}
		theme := admin.Group("/theme")
		{
			theme.POST("/create", legacy.CreateTheme(deps.theme))
			theme.PUT("/update", legacy.UpdateTheme(deps.theme))
			theme.GET("/get", legacy.GetAllTheme(deps.theme))
			theme.DELETE("/delete", legacy.DeleteTheme(deps.theme))
			theme.POST("/permission/create", legacy.AddThemePermission(deps.theme))
			theme.GET("/permission/get", legacy.GetThemePermission(deps.theme))
		}
	}

	forU := r.Group("/foru", legacy.RequireLostAndFoundAdmin(deps.user))
	{
		forU.POST("/upload_img", legacy.UploadImg(deps.imageUpload, deps.sysconfig.WebpURL))
		lost := forU.Group("/lost")
		{
			lost.POST("", legacy.InsertLostRecord(deps.lostfound, deps.user))
			lost.PUT("", legacy.UpdateLostRecord(deps.lostfound, deps.user))
			lost.GET("", legacy.GetLostRecordsByAdmin(deps.lostfound, deps.user))
			lost.DELETE("", legacy.DeleteLostRecord(deps.lostfound, deps.user))
		}
		notice := forU.Group("/information")
		{
			notice.POST("", legacy.InsertNotice(deps.notice, deps.user))
			notice.GET("", legacy.GetNoticeByAdmin(deps.notice, deps.user))
			notice.DELETE("", legacy.DeleteNotice(deps.notice, deps.user))
			notice.PUT("", legacy.UpdateNotice(deps.notice, deps.user))
		}
	}

	// 物资借用
	stuAC := r.Group("/stuac", legacy.RequireSuppliesAdmin(deps.user))
	{
		suppliesBorrow := stuAC.Group("/supplies-borrow")
		{
			qa := suppliesBorrow.Group("/qa")
			{
				qa.GET("", legacy.GetQAListByAdmin(deps.qa, deps.user))
				qa.POST("", legacy.CreateQA(deps.qa, deps.user))
				qa.PUT("", legacy.UpdateQA(deps.qa, deps.user))
				qa.DELETE("", legacy.DeleteQA(deps.qa, deps.user))
			}
			supplies := suppliesBorrow.Group("/supplies")
			{
				supplies.POST("", legacy.InsertSupplies(deps.supply, deps.user))
				supplies.PUT("", legacy.UpdateSupplies(deps.supply, deps.user))
				supplies.DELETE("", legacy.DeleteSupplies(deps.supply, deps.user))
				supplies.GET("", legacy.GetSuppliesByAdmin(deps.supply, deps.user))
			}
			suppliesBorrow.GET("/student-info", legacy.GetPersonalInfoByAdmin(deps.personalInfo, deps.user))
			suppliesBorrow.POST("/supplies-import", legacy.InsertSuppliesRecord(deps.importExport, deps.user))
			suppliesBorrow.GET("/supplies-export", legacy.ExportSuppliesRecord(deps.importExport, deps.user, deps.sysconfig.FileURL))

			suppliesBorrow.GET("record", legacy.GetSuppliesRecordByAdmin(deps.adminBorrow, deps.user))
			suppliesBorrow.POST("supplies-check", legacy.CheckRecordByAdmin(deps.adminBorrow, deps.user))
			suppliesBorrow.POST("batch-supplies-check", legacy.BatchCheckRecordByAdmin(deps.adminBorrow, deps.user))
			suppliesBorrow.POST("cancel-reject", legacy.CancelRejectRecordByAdmin(deps.adminBorrow, deps.user))
			suppliesBorrow.POST("supplies-return", legacy.ReturnRecordByAdmin(deps.adminBorrow, deps.user))
			suppliesBorrow.POST("batch-supplies-return", legacy.BatchReturnRecordByAdmin(deps.adminBorrow, deps.user))
			suppliesBorrow.POST("supplies-cancel", legacy.CancelReturnRecordByAdmin(deps.adminBorrow, deps.user))
			suppliesBorrow.PUT("supplies-update", legacy.UpdateRecordByAdmin(deps.adminBorrow, deps.user))

		}
	}
} // 注册管理端路由

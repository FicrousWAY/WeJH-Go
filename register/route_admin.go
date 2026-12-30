package register

import (
	"wejh-go/app/compat/legacy"

	"github.com/gin-gonic/gin"
)

// 注册杂项路由
func adminRouterInit(r *gin.RouterGroup, deps dependencies) {

	admin := r.Group("/admin", legacy.RequireAdmin(deps.user))
	{
		admin.GET("/check", legacy.CheckAdmin)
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
			lost.POST("", legacy.InsertLostRecord(deps.lostfound))
			lost.PUT("", legacy.UpdateLostRecord(deps.lostfound))
			lost.GET("", legacy.GetLostRecordsByAdmin(deps.lostfound))
			lost.DELETE("", legacy.DeleteLostRecord(deps.lostfound))
		}
		notice := forU.Group("/information")
		{
			notice.POST("", legacy.InsertNotice(deps.notice))
			notice.GET("", legacy.GetNoticeByAdmin(deps.notice))
			notice.DELETE("", legacy.DeleteNotice(deps.notice))
			notice.PUT("", legacy.UpdateNotice(deps.notice))
		}
	}

	// 物资借用
	stuAC := r.Group("/stuac", legacy.RequireSuppliesAdmin(deps.user))
	{
		suppliesBorrow := stuAC.Group("/supplies-borrow")
		{
			qa := suppliesBorrow.Group("/qa")
			{
				qa.GET("", legacy.GetQAListByAdmin(deps.qa))
				qa.POST("", legacy.CreateQA(deps.qa))
				qa.PUT("", legacy.UpdateQA(deps.qa))
				qa.DELETE("", legacy.DeleteQA(deps.qa))
			}
			supplies := suppliesBorrow.Group("/supplies")
			{
				supplies.POST("", legacy.InsertSupplies(deps.supply))
				supplies.PUT("", legacy.UpdateSupplies(deps.supply))
				supplies.DELETE("", legacy.DeleteSupplies(deps.supply))
				supplies.GET("", legacy.GetSuppliesByAdmin(deps.supply))
			}
			suppliesBorrow.GET("/student-info", legacy.GetPersonalInfoByAdmin(deps.personalInfo))
			suppliesBorrow.POST("/supplies-import", legacy.InsertSuppliesRecord(deps.importExport))
			suppliesBorrow.GET("/supplies-export", legacy.ExportSuppliesRecord(deps.importExport, deps.sysconfig.FileURL))

			suppliesBorrow.GET("record", legacy.GetSuppliesRecordByAdmin(deps.adminBorrow))
			suppliesBorrow.POST("supplies-check", legacy.CheckRecordByAdmin(deps.adminBorrow))
			suppliesBorrow.POST("batch-supplies-check", legacy.BatchCheckRecordByAdmin(deps.adminBorrow))
			suppliesBorrow.POST("cancel-reject", legacy.CancelRejectRecordByAdmin(deps.adminBorrow))
			suppliesBorrow.POST("supplies-return", legacy.ReturnRecordByAdmin(deps.adminBorrow))
			suppliesBorrow.POST("batch-supplies-return", legacy.BatchReturnRecordByAdmin(deps.adminBorrow))
			suppliesBorrow.POST("supplies-cancel", legacy.CancelReturnRecordByAdmin(deps.adminBorrow))
			suppliesBorrow.PUT("supplies-update", legacy.UpdateRecordByAdmin(deps.adminBorrow))

		}
	}
} // 注册管理端路由

package router

import (
	"wejh-go/app/compat/legacy"
	"wejh-go/app/controllers/funcControllers/libraryController"
	"wejh-go/app/controllers/funcControllers/zfController"
	"wejh-go/app/controllers/yxyController/busController"
	"wejh-go/app/controllers/yxyController/electricityController"
	"wejh-go/app/controllers/yxyController/schoolCardController"
	"wejh-go/app/midwares"

	"github.com/gin-gonic/gin"
)

func funcRouterInit(r *gin.RouterGroup, deps dependencies) {
	fun := r.Group("/func")
	{
		customizeHome := fun.Group("/home", midwares.CheckLogin)
		{
			customizeHome.GET("/get", legacy.GetCustomizeHome(deps.customizeHome, deps.user))
			customizeHome.POST("/update", legacy.UpdateCustomizeHome(deps.customizeHome, deps.user))
		}

		lesson := fun.Group("/lesson", midwares.CheckLogin)
		{
			lesson.POST("/create", legacy.CreateLesson(deps.lesson, deps.user))
			lesson.POST("/get", legacy.GetLesson(deps.lesson, deps.user))
			lesson.POST("/update", legacy.UpdateLesson(deps.lesson, deps.user))
			lesson.POST("/delete", legacy.DeleteLesson(deps.lesson))
		}

		electricity := fun.Group("/electricity", midwares.CheckLogin)
		{
			electricity.GET("/balance", electricityController.GetBalance)
			electricity.POST("/record", electricityController.GetRechargeRecords)
			electricity.GET("/consumption", electricityController.GetConsumptionRecords)
			electricity.GET("/subscription", electricityController.GetLowBatteryAlertSubscription)
			electricity.POST("/subscription", electricityController.SubscribeLowBatteryAlert)
		}

		bus := fun.Group("/bus", midwares.CheckLogin)
		{
			bus.GET("/info", busController.GetBusInfo)
			bus.GET("/announcement", busController.GetBusAnnouncement)
			bus.GET("/config", busController.GetBusConfig)
		}

		card := fun.Group("/card", midwares.CheckLogin)
		{
			card.GET("/balance", schoolCardController.GetBalance)
			card.POST("/record", schoolCardController.GetConsumptionRecord)
		}

		library := fun.Group("/library", midwares.CheckLogin)
		{
			library.POST("/current", libraryController.GetCurrent)
			library.POST("/history", libraryController.GetHistory)
		}

		zf := fun.Group("/zf", midwares.CheckLogin)
		{
			zf.POST("/classtable", zfController.GetClassTable)
			zf.POST("/exam", zfController.GetExam)
			zf.POST("/room", zfController.GetRoom)
			zf.POST("/score", zfController.GetScore)
			zf.POST("/midtermscore", zfController.GetMidTermScore)
		}

		lost := fun.Group("/lost", midwares.CheckLogin)
		{
			lost.GET("", legacy.GetLostRecords(deps.lostfound))
			lost.GET("/kind_list", legacy.GetLostKindList(deps.lostfound))
		}

		notice := fun.Group("/information", midwares.CheckLogin)
		{
			notice.GET("", legacy.GetNotice(deps.notice))
		}

		// 正装借用
		suppliesBorrow := fun.Group("/supplies-borrow", midwares.CheckLogin)
		{
			suppliesBorrow.GET("/qa", legacy.GetQAList(deps.qa))
			suppliesBorrow.GET("/supplies", legacy.GetSuppliesList(deps.supply))
			info := suppliesBorrow.Group("/info")
			{
				info.GET("", legacy.GetPersonalInfo(deps.personalInfo, deps.user))
				info.POST("", legacy.SavePersonalInfo(deps.personalInfo, deps.user))
			}
			borrow := suppliesBorrow.Group("/borrow")
			{
				borrow.POST("", legacy.ApplyBorrow(deps.borrow, deps.user))
				borrow.GET("", legacy.GetBorrowRecord(deps.borrow, deps.user))
				borrow.DELETE("", legacy.CancelBorrow(deps.borrow, deps.user))
			}
		}

		// 主题色
		theme := fun.Group("/theme", midwares.CheckLogin)
		{
			theme.GET("/get", legacy.GetThemeList(deps.theme, deps.user))
			theme.POST("/choose", legacy.ChooseCurrentTheme(deps.theme, deps.user))
		}
	}
} // 注册功能路由

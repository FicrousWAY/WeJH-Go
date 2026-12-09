package register

import (
	"wejh-go/app/compat/legacy"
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
			electricity.GET("/balance", legacy.GetElecBalance(deps.yxy, deps.user))
			electricity.POST("/record", legacy.GetElecRechargeRecords(deps.yxy, deps.user))
			electricity.GET("/consumption", legacy.GetElecConsumptionRecords(deps.yxy, deps.user))
			electricity.GET("/subscription", legacy.GetLowBatteryAlertSubscription(deps.yxy, deps.user))
			electricity.POST("/subscription", legacy.SubscribeLowBatteryAlert(deps.yxy, deps.user))
		}

		bus := fun.Group("/bus", midwares.CheckLogin)
		{
			bus.GET("/info", legacy.GetBusInfo(deps.yxy))
			bus.GET("/announcement", legacy.GetBusAnnouncement(deps.yxy))
			bus.GET("/config", legacy.GetBusConfig(deps.sysconfig))
		}

		card := fun.Group("/card", midwares.CheckLogin)
		{
			card.GET("/balance", legacy.GetCardBalance(deps.yxy, deps.user))
			card.POST("/record", legacy.GetCardRecord(deps.yxy, deps.user))
		}

		library := fun.Group("/library", midwares.CheckLogin)
		{
			library.POST("/current", legacy.GetLibraryCurrent(deps.academic, deps.user))
			library.POST("/history", legacy.GetLibraryHistory(deps.academic, deps.user))
		}

		zf := fun.Group("/zf", midwares.CheckLogin)
		{
			zf.POST("/classtable", legacy.GetClassTable(deps.academic, deps.user))
			zf.POST("/exam", legacy.GetExam(deps.academic, deps.user))
			zf.POST("/room", legacy.GetRoom(deps.academic, deps.user))
			zf.POST("/score", legacy.GetScore(deps.academic, deps.user))
			zf.POST("/midtermscore", legacy.GetMidTermScore(deps.academic, deps.user))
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

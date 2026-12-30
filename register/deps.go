package register

import (
	"os"
	"strings"
	"wejh-go/app/apiException"
	"wejh-go/app/application/academic"
	"wejh-go/app/application/announcement"
	"wejh-go/app/application/applist"
	"wejh-go/app/application/customizehome"
	"wejh-go/app/application/imageupload"
	"wejh-go/app/application/lesson"
	"wejh-go/app/application/lostfound"
	"wejh-go/app/application/notice"
	"wejh-go/app/application/schoolbus"
	"wejh-go/app/application/supplies"
	"wejh-go/app/application/sysconfig"
	"wejh-go/app/application/theme"
	"wejh-go/app/application/user"
	"wejh-go/app/application/yxy"
	"wejh-go/app/infrastructure/funnelClient"
	"wejh-go/app/infrastructure/yxyClient"
	"wejh-go/app/repositories/announcementRepository"
	"wejh-go/app/repositories/applistRepository"
	"wejh-go/app/repositories/customizeHomeRepository"
	"wejh-go/app/repositories/lessonRepository"
	"wejh-go/app/repositories/lostFoundRepository"
	"wejh-go/app/repositories/noticeRepository"
	"wejh-go/app/repositories/schoolBusRepository"
	"wejh-go/app/repositories/suppliesRepository"
	"wejh-go/app/repositories/sysconfigRepository"
	"wejh-go/app/repositories/themeRepository"
	"wejh-go/app/repositories/userRepository"
	"wejh-go/app/repositories/yxyRepository"
	"wejh-go/dao/query"

	"github.com/google/uuid"
)

// dependencies 汇总兼容层适配器所需的新应用 API 实现，显式构造、显式传递。
type dependencies struct {
	yxy           yxy.Service
	academic      academic.Service
	sysconfig     *sysconfig.Store
	announcement  announcement.Service
	applist       applist.Service
	customizeHome customizehome.Service
	lesson        lesson.Service
	notice        notice.Service
	schoolBus     schoolbus.Service
	lostfound     lostfound.Service
	imageUpload   imageupload.Service
	qa            supplies.QAService
	personalInfo  supplies.PersonalInfoService
	supply        supplies.SupplyService
	borrow        supplies.BorrowService
	adminBorrow   supplies.AdminBorrowService
	importExport  supplies.ImportExportService
	theme         theme.Service
	user          user.Service
}

func newDependencies(res Resources) dependencies {
	q := query.Use(res.DB) // 不使用 SetDefault 全局变量，显式传递查询入口
	conf := sysconfig.NewStore(sysconfigRepository.New(q), sysconfigRepository.NewCache(res.Redis))
	removeImage := imageRemover(conf)
	users := user.NewService(userRepository.New(q), conf.EncryptKey, accountPorts(res))
	supply := suppliesRepository.New(q)
	return dependencies{
		sysconfig: conf,
		yxy: yxy.NewService(res.Yxy, yxyRepository.New(q), users, yxy.Errors{
			NotBindYxy: apiException.NotBindYxy, SessionExpired: apiException.YxySessionExpired, NotBindCard: apiException.NotBindCard,
			CampusMismatch: apiException.CampusMismatch, ParamError: apiException.ParamError,
		}),
		academic:      academic.NewService(res.Funnel, funnelClient.RoomCache{Client: res.Redis}, users),
		announcement:  announcement.NewService(announcementRepository.New(q)),
		applist:       applist.NewService(applistRepository.New(q)),
		customizeHome: customizehome.NewService(customizeHomeRepository.New(q)),
		lesson:        lesson.NewService(lessonRepository.New(q)),
		notice:        notice.NewService(noticeRepository.New(q), removeImage),
		schoolBus:     schoolbus.NewService(schoolBusRepository.New(q)),
		lostfound:     lostfound.NewService(lostFoundRepository.New(q), removeImage),
		imageUpload:   imageupload.NewService(uuid.NewString),
		qa:            supplies.NewQAService(supply),
		personalInfo:  supplies.NewPersonalInfoService(supply, conf.EncryptKey),
		supply:        supplies.NewSupplyService(supply, removeImage, conf.EncryptKey),
		borrow:        supplies.NewBorrowService(supply, supply, conf.EncryptKey),
		adminBorrow:   supplies.NewAdminBorrowService(supply, conf.EncryptKey),
		importExport:  supplies.NewImportExportService(supply, conf.EncryptKey),
		theme:         theme.NewService(themeRepository.New(q), users),
		user:          users,
	}
} // 组装路由依赖

// accountPorts 把账户用例用到的外部调用接到各服务的客户端。
func accountPorts(res Resources) user.Ports {
	return user.Ports{
		Login:         res.UserCenter.Login,
		Register:      res.UserCenter.Register,
		DeleteAccount: res.UserCenter.DeleteAccount,
		ResetPass:     res.UserCenter.ResetPassword,
		ReactiveErr:   apiException.ReactiveError,
		InvalidCredential: func(err error) bool {
			return err == apiException.NoThatPasswordOrWrong || err == apiException.OAuthNotUpdate
		}, // 判断是否为密码失效
		PickFunnelHost: func(zf, oauth bool) (string, error) {
			host, _, err := res.Funnel.PickHost(zf, oauth)
			return host, err
		}, // 选择可用的 funnel 地址
		BindFunnel: func(studentID, password, year, term, host, loginType string) error {
			cred := academic.Credentials{StudentID: studentID, ZFPassword: password, OauthPassword: password}
			return res.Funnel.VerifyPassword(cred, year, term, host, loginType)
		}, // 客户端按登录方式只使用其中一个密码
		NewDeviceID:      yxyClient.NewDeviceID,
		YxySecurityToken: res.Yxy.SecurityToken,
		YxySendCode:      res.Yxy.SendCode,
		YxyLoginByCode:   res.Yxy.LoginByCode,
		Wechat:           res.Wechat.OpenID,
	}
} // 组装账户外部端口

// imageRemover 与旧版一致：去掉 webp URL 前缀（每次都读取配置）后删除 ./img 下的文件，忽略错误。
// 空 URL 得到 "./img/"，目录为空时会删除该目录本身（旧版行为）。
func imageRemover(conf *sysconfig.Store) func(url string) {
	return func(url string) {
		_ = os.Remove("./img/" + strings.TrimPrefix(url, conf.WebpURL()))
	} // 删除图片文件
} // 构造图片删除函数

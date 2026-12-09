package register

import (
	"github.com/google/uuid"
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
	"wejh-go/app/application/themepreference"
	"wejh-go/app/application/user"
	"wejh-go/app/application/yxy"
	"wejh-go/app/infrastructure/funnelClient"
	"wejh-go/app/infrastructure/yxyClient"
	"wejh-go/app/models"
	"wejh-go/app/repositories/announcementRepository"
	"wejh-go/app/repositories/applistRepository"
	"wejh-go/app/repositories/customizeHomeRepository"
	"wejh-go/app/repositories/lessonRepository"
	"wejh-go/app/repositories/lostFoundRepository"
	"wejh-go/app/repositories/noticeRepository"
	"wejh-go/app/repositories/schoolBusRepository"
	"wejh-go/app/repositories/suppliesRepository"
	"wejh-go/app/repositories/sysconfigRepository"
	"wejh-go/app/repositories/themePreferenceRepository"
	"wejh-go/app/repositories/themeRepository"
	"wejh-go/app/repositories/userRepository"
	"wejh-go/app/repositories/yxyRepository"
	"wejh-go/app/services/funnelServices"
	"wejh-go/app/services/userCenterServices"
	"wejh-go/app/services/yxyServices"
	"wejh-go/app/utils"
	"wejh-go/app/utils/circuitBreaker"
	"wejh-go/config/api/funnelApi"
	"wejh-go/config/database"
	"wejh-go/config/redis"
	"wejh-go/config/wechat"
	"wejh-go/dao/query"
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
	themePref     themepreference.Service
	user          user.Service
}

func newDependencies() dependencies {
	q := query.Use(database.DB)                                                                                                             // 不使用 SetDefault 全局变量，显式传递查询入口
	conf := sysconfig.NewStore(sysconfigRepository.New(q), sysconfigRepository.NewCache(redis.RedisClient), func(err error) { print(err) }) // 缓存未命中时与旧版一样 print(err)
	removeImage := imageRemover(conf)
	users := user.NewService(userRepository.New(q), conf.EncryptKey, accountPorts())
	return dependencies{
		sysconfig: conf,
		yxy: yxy.NewService(yxyClient.Client{}, yxyRepository.New(q), yxyClient.TokenCache(redis.RedisClient), yxy.Errors{
			NotBindYxy: apiException.NotBindYxy, SessionExpired: apiException.YxySessionExpired, NotBindCard: apiException.NotBindCard,
			CampusMismatch: apiException.CampusMismatch, ParamError: apiException.ParamError,
		}),
		academic:      academic.NewService(funnelClient.Client{}, funnelClient.RoomCache{Client: redis.RedisClient}, users),
		announcement:  announcement.NewService(announcementRepository.New(q)),
		applist:       applist.NewService(applistRepository.New(q)),
		customizeHome: customizehome.NewService(customizeHomeRepository.New(q)),
		lesson:        lesson.NewService(lessonRepository.New(q)),
		notice:        notice.NewService(noticeRepository.New(q), removeImage),
		schoolBus:     schoolbus.NewService(schoolBusRepository.New(q)),
		lostfound:     lostfound.NewService(lostFoundRepository.New(q), removeImage),
		imageUpload:   imageupload.NewService(uuid.NewString),
		qa:            supplies.NewQAService(suppliesRepository.New(q)),
		personalInfo:  supplies.NewPersonalInfoService(suppliesRepository.New(q), conf.EncryptKey),
		supply:        supplies.NewSupplyService(suppliesRepository.New(q), removeImage, conf.EncryptKey),
		borrow:        supplies.NewBorrowService(suppliesRepository.New(q), suppliesRepository.New(q), conf.EncryptKey),
		adminBorrow:   supplies.NewAdminBorrowService(suppliesRepository.New(q), conf.EncryptKey),
		importExport:  supplies.NewImportExportService(suppliesRepository.New(q), conf.EncryptKey),
		theme:         theme.NewService(themeRepository.New(q)),
		themePref:     themepreference.NewService(themePreferenceRepository.New(q)),
		user:          users,
	}
} // 组装路由依赖

// accountPorts 把账户用例用到的外部调用接到旧版客户端（B-003，在外部集成迁移时替换）。
func accountPorts() user.Ports {
	return user.Ports{
		Login:         userCenterServices.Login,
		Register:      userCenterServices.RegWithoutVerify,
		DeleteAccount: userCenterServices.DelAccount,
		ResetPass:     userCenterServices.ResetPass,
		ReactiveErr:   apiException.ReactiveError,
		InvalidCredential: func(err error) bool {
			return err == apiException.NoThatPasswordOrWrong || err == apiException.OAuthNotUpdate
		}, // 旧版 DelPassword 按 == 比较
		PickFunnelHost: func(zf, oauth bool) (string, error) {
			host, _, err := circuitBreaker.CB.GetApi(zf, oauth)
			return host, err
		}, // 熔断器选择 funnel 地址
		BindFunnel: func(studentID, password, year, term, host, loginType string) error {
			u := &models.User{StudentID: studentID, ZFPassword: password, OauthPassword: password}
			_, err := funnelServices.BindPassword(u, year, term, host, funnelApi.LoginType(loginType))
			return err
		}, // 旧版 funnel 只读取学号与对应类型的密码
		NewDeviceID: utils.GenerateRandomDeviceID,
		YxySecurityToken: func(deviceID string) (string, error) {
			data, err := yxyServices.GetSecurityToken(deviceID)
			if err != nil {
				return "", err
			}
			return data.SecurityToken, nil
		}, // 易校园安全令牌
		YxySendCode: yxyServices.SendVerificationCode,
		YxyLoginByCode: func(code, deviceID, phoneNum string) (string, error) {
			info, err := yxyServices.LoginByCode(code, deviceID, phoneNum)
			if err != nil {
				return "", err
			}
			return info.UID, nil
		}, // 易校园验证码登录
		Wechat: func(code string) (string, error) {
			session, err := wechat.MiniProgram.GetAuth().Code2Session(code)
			if err != nil {
				return "", err
			}
			return session.OpenID, nil
		}, // 小程序 code 换 openID
	}
} // 组装账户外部端口

// imageRemover 与旧版一致：去掉 webp URL 前缀（每次都读取配置）后删除 ./img 下的文件，忽略错误。
// 空 URL 得到 "./img/"，目录为空时会删除该目录本身（旧版行为）。
func imageRemover(conf *sysconfig.Store) func(url string) {
	return func(url string) {
		_ = os.Remove("./img/" + strings.TrimPrefix(url, conf.WebpURL()))
	} // 删除图片文件
} // 构造图片删除函数

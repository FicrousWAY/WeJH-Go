package session

import (
	"bytes"
	"context"
	"encoding/base32"
	"encoding/gob"
	"errors"
	"net/http"
	"strings"
	"time"

	ginsessions "github.com/gin-contrib/sessions"
	"github.com/go-redis/redis/v8"
	"github.com/gorilla/securecookie"
	"github.com/gorilla/sessions"
)

// 会话在 Redis 中的格式，与旧版使用的 boj/redistore 完全相同，新旧两个版本可以共用同一批会话：
// 键为 session_<id>，值为 Values 的 gob 编码，带过期时间；Cookie 中只保存签名后的 id。
const (
	keyPrefix     = "session_"
	maxValueBytes = 4096
	defaultMaxAge = 86400 * 30 // Cookie 默认有效期（秒），登录时由 setSession 改为 7 天
)

// redisStore 是基于应用共用 Redis 客户端的会话存储。
// 旧版的 redistore 使用另一套客户端（redigo），每次取连接都先发送 PING，一次会话读写要两次往返；
// go-redis 自行检查连接并在连接失效时重试，因此这里每次读写只有一次往返。
type redisStore struct {
	client  *redis.Client
	codecs  []securecookie.Codec
	options *sessions.Options
}

func newRedisStore(client *redis.Client, keyPairs ...[]byte) *redisStore {
	return &redisStore{client: client, codecs: securecookie.CodecsFromPairs(keyPairs...), options: &sessions.Options{Path: "/", MaxAge: defaultMaxAge}}
} // 创建会话存储

var _ ginsessions.Store = (*redisStore)(nil)

// Options 设置新会话的默认 Cookie 选项。
func (s *redisStore) Options(o ginsessions.Options) {
	s.options = o.ToGorillaOptions()
} // 设置默认选项

// Get 返回本次请求的会话，同一请求内只加载一次。
func (s *redisStore) Get(r *http.Request, name string) (*sessions.Session, error) {
	return sessions.GetRegistry(r).Get(s, name)
} // 取会话

// New 由 Cookie 加载会话；没有 Cookie、签名无效或 Redis 中已不存在时返回新会话。
func (s *redisStore) New(r *http.Request, name string) (*sessions.Session, error) {
	session := sessions.NewSession(s, name)
	options := *s.options
	session.Options = &options
	session.IsNew = true
	c, err := r.Cookie(name)
	if err != nil {
		return session, nil
	}
	if err := securecookie.DecodeMulti(name, c.Value, &session.ID, s.codecs...); err != nil {
		return session, err
	}
	data, err := s.client.Get(r.Context(), keyPrefix+session.ID).Bytes()
	if errors.Is(err, redis.Nil) {
		return session, nil
	}
	if err != nil {
		return session, err
	}
	err = gob.NewDecoder(bytes.NewReader(data)).Decode(&session.Values)
	session.IsNew = err != nil
	return session, err
} // 加载会话

// Save 写入会话并设置 Cookie；MaxAge 不大于 0 时删除会话。
func (s *redisStore) Save(r *http.Request, w http.ResponseWriter, session *sessions.Session) error {
	ctx := context.WithoutCancel(r.Context()) // 与旧版一致：客户端提前断开时仍完成写入
	if session.Options.MaxAge <= 0 {
		if err := s.client.Del(ctx, keyPrefix+session.ID).Err(); err != nil {
			return err
		}
		http.SetCookie(w, sessions.NewCookie(session.Name(), "", session.Options))
		return nil
	}
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(session.Values); err != nil {
		return err
	}
	if buf.Len() > maxValueBytes {
		return errors.New("SessionStore: the value to store is too big")
	}
	if session.ID == "" {
		session.ID = strings.TrimRight(base32.StdEncoding.EncodeToString(securecookie.GenerateRandomKey(32)), "=")
	}
	ttl := time.Duration(session.Options.MaxAge) * time.Second
	if err := s.client.SetEX(ctx, keyPrefix+session.ID, buf.Bytes(), ttl).Err(); err != nil {
		return err
	}
	encoded, err := securecookie.EncodeMulti(session.Name(), session.ID, s.codecs...)
	if err != nil {
		return err
	}
	http.SetCookie(w, sessions.NewCookie(session.Name(), encoded, session.Options))
	return nil
} // 保存会话

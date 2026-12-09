// Package app 定义 user 上下文的用例服务，由 adapter 调用。
// app 直接依赖 infra/repo + infra/util（不做接口代理）。
package app

import (
	"context"
	"time"

	maliErr "github.com/maliboot/maligo/error"

	"github.com/maliboot/maligo-skeleton/user/client"
	"github.com/maliboot/maligo-skeleton/user/client/enum"
	"github.com/maliboot/maligo-skeleton/user/client/req"
	"github.com/maliboot/maligo-skeleton/user/client/resp"
	"github.com/maliboot/maligo-skeleton/user/domain"
	"github.com/maliboot/maligo-skeleton/user/infra/repo"
	"github.com/maliboot/maligo-skeleton/user/infra/util"
)

// tokenTTL 默认登录令牌有效期。
const tokenTTL = 20 * time.Hour

// UserService 是用户上下文的用例入口：Register / Login / Me。
type UserService struct {
	users  *repo.User
	passwd *util.Password
	tokens *util.Token
}

// NewUserService 装配用例服务：repo → app。
func NewUserService(users *repo.User, passwd *util.Password, tokens *util.Token) *UserService {
	return &UserService{users: users, passwd: passwd, tokens: tokens}
}

// Register 注册：账号去重 → 密码散列 → 落库。
// 账号规范化由 domain.NewUser 与 repo 的查询统一处理。
func (s *UserService) Register(ctx context.Context, q *req.RegisterReq) (*resp.UserResp, error) {
	exists, err := s.users.ExistsByAccount(ctx, q.Account)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, maliErr.New(client.CodeUserAccountTaken)
	}

	hash, err := s.passwd.Hash(ctx, q.Password)
	if err != nil {
		return nil, err
	}

	u, err := domain.NewUser(q.Account, hash, q.Nickname)
	if err != nil {
		return nil, err
	}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, err
	}

	return toUserResp(u), nil
}

// Login 密码登录：校验账密 → 签发 JWT。
func (s *UserService) Login(ctx context.Context, q *req.LoginReq) (*resp.LoginResp, error) {
	u, err := s.users.FindByAccount(ctx, q.Account)
	if err != nil {
		// 未找到也按「账号或密码错误」处理，避免账号枚举。
		if repo.IsNotFound(err) {
			return nil, maliErr.New(maliErr.CodeUserLoginFailed)
		}
		return nil, err
	}

	if err := u.CanLogin(); err != nil {
		return nil, err
	}
	if !s.passwd.Verify(ctx, q.Password, u.PasswordHash) {
		return nil, maliErr.New(maliErr.CodeUserLoginFailed)
	}

	now := time.Now()
	if err := u.MarkLoggedIn(now); err != nil {
		return nil, err
	}
	if err := s.users.UpdateLastLoginAt(ctx, u.ID, now); err != nil {
		return nil, err
	}

	token, expire, err := s.tokens.Issue(u.ID, tokenTTL)
	if err != nil {
		return nil, err
	}

	return &resp.LoginResp{
		Token:  token,
		Expire: expire,
		User:   toUserResp(u),
	}, nil
}

// Me 按 ID 查当前用户。
func (s *UserService) Me(ctx context.Context, userID int64) (*resp.UserResp, error) {
	u, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, repo.NotFoundUser(err)
	}
	return u, nil
}

// FindByID 实现 client/api.UserService 跨上下文契约。
func (s *UserService) FindByID(ctx context.Context, id int64) (*resp.UserResp, error) {
	return s.Me(ctx, id)
}

// toUserResp 把领域聚合映射为用户视图。Register/Login 落库或查询后
// 直接由聚合构造视图，省去再次按 ID 查询。
func toUserResp(u *domain.User) *resp.UserResp {
	return &resp.UserResp{
		ID:        u.ID,
		Account:   u.Account,
		Nickname:  u.Nickname,
		Status:    enum.FromActive(u.Active),
		CreatedAt: u.CreatedAt,
	}
}

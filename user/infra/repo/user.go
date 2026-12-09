// Package repo 定义 user 的仓储：写路径操作 domain.User，读路径直出 resp，
// 复用 maligo 的 repo.AbstractRepository（CRUD/软删/事务）。
package repo

import (
	"context"
	"database/sql"
	"errors"
	"time"

	godb "go.laravel.com/db"

	maliErr "github.com/maliboot/maligo/error"
	maliRepo "github.com/maliboot/maligo/repo"

	"github.com/maliboot/maligo-skeleton/user/client/enum"
	"github.com/maliboot/maligo-skeleton/user/client/resp"
	"github.com/maliboot/maligo-skeleton/user/domain"
	"github.com/maliboot/maligo-skeleton/user/infra/do/db"
)

// User 是用户 DO 唯一的仓储，嵌入 maligo 的 AbstractRepository[db.User]。
type User struct {
	maliRepo.AbstractRepository[db.User]
}

// NewUser 构造仓储。非单例，由组合根装配一次。
func NewUser() *User {
	return &User{}
}

// Create 把聚合落库并回填自增主键与创建时间。
func (r *User) Create(ctx context.Context, u *domain.User) error {
	doUser := db.User{
		Account:      u.Account,
		PasswordHash: u.PasswordHash,
		Nickname:     u.Nickname,
		Status:       statusOf(u.Active),
	}
	if err := r.AbstractRepository.Create(ctx, &doUser); err != nil {
		return err
	}
	u.ID = doUser.ID
	u.CreatedAt = doUser.CreatedAt
	return nil
}

// UpdateLastLoginAt 记录一次成功登录的时间。
func (r *User) UpdateLastLoginAt(ctx context.Context, id int64, at time.Time) error {
	return r.AbstractRepository.Update(ctx, id, godb.Values{"last_login_at": at})
}

// FindByAccount 按账号查聚合（登录校验用）；未找到返回 *db.NotFoundError。
// 查询前先规范化账号，保证大小写/空白不敏感的登录。
func (r *User) FindByAccount(ctx context.Context, account string) (*domain.User, error) {
	doUser, err := r.AbstractRepository.First(ctx, [][]string{{"account", domain.NormalizeAccount(account)}})
	if err != nil {
		return nil, err
	}
	return toDomain(doUser), nil
}

// FindByID 按 ID 查展示数据（读直出 resp）；未找到返回 *db.NotFoundError。
func (r *User) FindByID(ctx context.Context, id int64) (*resp.UserResp, error) {
	doUser, err := r.AbstractRepository.Find(ctx, id)
	if err != nil {
		return nil, err
	}
	return toResp(doUser), nil
}

// ExistsByAccount 判断账号是否已被占用；查询前先规范化账号。
func (r *User) ExistsByAccount(ctx context.Context, account string) (bool, error) {
	_, err := r.AbstractRepository.First(ctx, [][]string{{"account", domain.NormalizeAccount(account)}})
	if err == nil {
		return true, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return false, err
}

// IsNotFound 判断错误是否为「记录未找到」。
func IsNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

// NotFoundUser 把「记录未找到」映射为用户不存在的业务错误。
func NotFoundUser(err error) error {
	if IsNotFound(err) {
		return maliErr.NewMsg(maliErr.CodeNotFound, "用户不存在")
	}
	return err
}

func statusOf(active bool) int8 {
	if active {
		return db.StatusActive
	}
	return db.StatusDisabled
}

func toDomain(u *db.User) *domain.User {
	return domain.RestoreUser(
		u.ID,
		u.Account,
		u.PasswordHash,
		u.Nickname,
		u.Status == db.StatusActive,
		u.CreatedAt,
		u.LastLoginAt,
	)
}

func toResp(u *db.User) *resp.UserResp {
	return &resp.UserResp{
		ID:        u.ID,
		Account:   u.Account,
		Nickname:  u.Nickname,
		Status:    enum.FromActive(u.Status == db.StatusActive),
		CreatedAt: u.CreatedAt,
	}
}

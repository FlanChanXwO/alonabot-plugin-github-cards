package store

import (
	"context"
	_ "embed"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

//go:embed sql/reference_repo.sql
var referenceRepoSQL string

// AutoLinks 读取会话的自动卡片开关。该会话没有设置时沿用插件配置。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//   - fallback：插件配置中的自动卡片开关。
//
// 返回当前是否启用自动卡片；读取设置失败时返回错误。
func (s *Store) AutoLinks(ctx context.Context, target Target, fallback bool) (bool, error) {
	db, err := s.database(ctx)
	if err != nil {
		return false, err
	}
	var settings chatSettings
	err = db.Select(colAuto).Where(target.conditions()).Take(&settings).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}
	if settings.Auto == nil {
		return fallback, nil
	}
	return *settings.Auto, nil
}

// SetAutoLinks 更新会话的自动卡片开关，保留同一会话的默认仓库。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//   - enabled：该会话是否启用自动卡片。
//
// 保存设置失败时返回错误。
func (s *Store) SetAutoLinks(ctx context.Context, target Target, enabled bool) error {
	db, err := s.database(ctx)
	if err != nil {
		return err
	}
	settings := chatSettings{Target: target, Auto: &enabled}
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: colInstance}, {Name: colSession}},
		DoUpdates: clause.AssignmentColumns([]string{colAuto}),
	}).Create(&settings).Error
}

// DefaultRepo 读取会话显式设置的默认仓库，不从订阅推断。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//
// 返回仓库名及是否已设置；查询失败时返回错误。
func (s *Store) DefaultRepo(ctx context.Context, target Target) (repo string, ok bool, err error) {
	db, err := s.database(ctx)
	if err != nil {
		return "", false, err
	}
	var settings chatSettings
	err = db.Select(colRepo).Where(target.conditions()).Take(&settings).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", false, err
	}
	if settings.Repo == nil {
		return "", false, nil
	}
	return *settings.Repo, true, nil
}

// SetDefaultRepo 保存会话的默认仓库，不改变自动卡片开关。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//   - repo：规范化的 owner/repo 仓库名。
//
// 保存默认仓库失败时返回错误。
func (s *Store) SetDefaultRepo(ctx context.Context, target Target, repo string) error {
	db, err := s.database(ctx)
	if err != nil {
		return err
	}
	return upsertDefaultRepo(db, target, repo)
}

// ReferenceRepo 为省略仓库名的 Issue 或 PR 编号确定归属。优先使用默认仓库，其次使用该会话唯一订阅的仓库。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//
// 返回仓库名；无法确定时返回空串，查询失败时返回错误。
func (s *Store) ReferenceRepo(ctx context.Context, target Target) (string, error) {
	db, err := s.database(ctx)
	if err != nil {
		return "", err
	}
	var name string
	err = db.Raw(referenceRepoSQL, target.Instance, target.Session, target.Instance, target.Session).Row().Scan(&name)
	return name, err
}

// upsertDefaultRepo 更新默认仓库并保留自动卡片开关，可在订阅事务内使用。
//
// 参数：
//   - db：已绑定上下文的受管连接或现有事务。
//   - target：会话所属的适配器实例及会话地址。
//   - repo：规范化的 owner/repo 仓库名。
//
// 写入失败时返回错误。
func upsertDefaultRepo(db *gorm.DB, target Target, repo string) error {
	settings := chatSettings{Target: target, Repo: &repo}
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: colInstance}, {Name: colSession}},
		DoUpdates: clause.AssignmentColumns([]string{colRepo}),
	}).Create(&settings).Error
}

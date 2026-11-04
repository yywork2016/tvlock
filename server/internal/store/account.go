package store

import (
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

// DevLogin 是 M2 的 Mock 登录：没有微信 AppID 时先按 openid 建号，真实接入后替换为 code2Session。
func (s *Store) DevLogin(openid, nickname string) (*User, *Family, []Child, bool, error) {
	if openid == "" {
		openid = "dev_" + uuid.NewString()
	}
	if nickname == "" {
		nickname = "家长"
	}

	var u User
	err := s.DB.QueryRow(`SELECT id, wx_openid, COALESCE(nickname,''), status, created_at FROM users WHERE wx_openid = ?`, openid).
		Scan(&u.ID, &u.WxOpenID, &u.Nickname, &u.Status, &u.CreatedAt)
	if err == nil {
		family, children, err := s.familyOf(u.ID)
		return &u, family, children, false, err
	}
	if err != sql.ErrNoRows {
		return nil, nil, nil, false, err
	}

	tx, err := s.DB.Begin()
	if err != nil {
		return nil, nil, nil, false, err
	}
	defer tx.Rollback()

	now := TS(Now())
	u = User{ID: uuid.NewString(), WxOpenID: openid, Nickname: nickname, Status: "active", CreatedAt: now}
	if _, err := tx.Exec(`INSERT INTO users (id, wx_openid, nickname, status, created_at) VALUES (?,?,?,?,?)`,
		u.ID, u.WxOpenID, u.Nickname, u.Status, u.CreatedAt); err != nil {
		return nil, nil, nil, false, err
	}

	family := &Family{ID: uuid.NewString(), OwnerID: u.ID, Name: nickname + "的家", CreatedAt: now}
	if _, err := tx.Exec(`INSERT INTO families (id, owner_id, name, created_at) VALUES (?,?,?,?)`,
		family.ID, family.OwnerID, family.Name, family.CreatedAt); err != nil {
		return nil, nil, nil, false, err
	}

	children := []Child{
		{ID: uuid.NewString(), FamilyID: family.ID, Name: "小明", Grade: 3},
		{ID: uuid.NewString(), FamilyID: family.ID, Name: "小兰", Grade: 1},
	}
	for _, c := range children {
		if _, err := tx.Exec(`INSERT INTO children (id, family_id, name, grade, created_at) VALUES (?,?,?,?,?)`,
			c.ID, c.FamilyID, c.Name, c.Grade, now); err != nil {
			return nil, nil, nil, false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, nil, false, err
	}
	return &u, family, children, true, nil
}

func (s *Store) familyOf(userID string) (*Family, []Child, error) {
	var f Family
	err := s.DB.QueryRow(`SELECT id, owner_id, name, created_at FROM families WHERE owner_id = ? LIMIT 1`, userID).
		Scan(&f.ID, &f.OwnerID, &f.Name, &f.CreatedAt)
	if err != nil {
		return nil, nil, fmt.Errorf("load family: %w", err)
	}
	children, err := s.ListChildren(f.ID)
	return &f, children, err
}

func (s *Store) UserByID(userID string) (*User, error) {
	var u User
	err := s.DB.QueryRow(`SELECT id, wx_openid, COALESCE(nickname,''), status, created_at FROM users WHERE id = ?`, userID).
		Scan(&u.ID, &u.WxOpenID, &u.Nickname, &u.Status, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) FamilyByOwner(userID string) (*Family, error) {
	var f Family
	err := s.DB.QueryRow(`SELECT id, owner_id, name, created_at FROM families WHERE owner_id = ? LIMIT 1`, userID).
		Scan(&f.ID, &f.OwnerID, &f.Name, &f.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (s *Store) ListChildren(familyID string) ([]Child, error) {
	rows, err := s.DB.Query(`SELECT id, family_id, name, grade, avatar FROM children WHERE family_id = ? ORDER BY grade, name`, familyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Child
	for rows.Next() {
		var c Child
		var avatar sql.NullString
		if err := rows.Scan(&c.ID, &c.FamilyID, &c.Name, &c.Grade, &avatar); err != nil {
			return nil, err
		}
		c.Avatar = ns(avatar)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) Child(familyID, childID string) (*Child, error) {
	var c Child
	var avatar sql.NullString
	err := s.DB.QueryRow(`SELECT id, family_id, name, grade, avatar FROM children WHERE id = ? AND family_id = ?`, childID, familyID).
		Scan(&c.ID, &c.FamilyID, &c.Name, &c.Grade, &avatar)
	if err != nil {
		return nil, err
	}
	c.Avatar = ns(avatar)
	return &c, nil
}

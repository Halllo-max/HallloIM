// cmd/user/rpc/internal/model/user_model.go
package model

import "time"

type User struct {
    ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
    Username  string    `gorm:"column:username;uniqueIndex;size:50;not null"`
    Password  string    `gorm:"column:password;size:255;not null"`
    Email     string    `gorm:"column:email;uniqueIndex;size:100;not null"`
    Status    int32     `gorm:"column:status;default:1;comment:1=正常,0=禁用"`
    CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
    UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (User) TableName() string {
    return "users_im"
}

type Friend struct {
    ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
    UserID    int64     `gorm:"column:user_id;not null;index"`
    FriendID  int64     `gorm:"column:friend_id;not null;index"`
    Remark    string    `gorm:"column:remark;size:100"`           // 好友备注
    Status    int32     `gorm:"column:status;default:1;comment:1=正常,2=已删除,3=待确认"`
    CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
    UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Friend) TableName() string {
    return "friends_im"
}
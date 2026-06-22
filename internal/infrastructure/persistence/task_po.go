package persistence

import (
	"gorm.io/datatypes"
)

type StatusEnum uint

const (
	StatusWait       StatusEnum = 0
	StatusRunning    StatusEnum = iota
	StatusParsing    StatusEnum = iota
	StatusFindAnswer StatusEnum = iota
	StatusSaving     StatusEnum = iota
	StatusError      StatusEnum = iota
	StatusSuccess    StatusEnum = iota
	StatusForbidden  StatusEnum = iota
)

// TaskPO 任务持久化对象（Persistent Object）
type TaskPO struct {
	ID        uint           `gorm:"primaryKey"`
	Filename  string         `gorm:"not null;type:varchar(255)"`
	Filepath  string         `gorm:"not null;type:varchar(255);uniqueIndex"`
	Info      datatypes.JSON `gorm:"type:json"`
	Uid       int            `gorm:"not null;type:int;index"`
	Status    StatusEnum     `gorm:"not null;type:int"`
	CreatedAt int64          `gorm:"autoCreateTime:milli"`
	UpdatedAt int64          `gorm:"autoUpdateTime:milli"`
}

// TableName 指定表名
func (TaskPO) TableName() string {
	return "tasks"
}

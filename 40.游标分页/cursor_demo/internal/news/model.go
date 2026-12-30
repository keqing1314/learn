package news

import "time"

// 新闻状态
const (
	StatusDraft     int8 = 0 // 草稿
	StatusPublished int8 = 1 // 已发布
)

// News 新闻表 model
type News struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Title     string    `gorm:"type:varchar(255);not null" json:"title"`              // 标题
	Content   string    `gorm:"type:text;not null" json:"content"`                    // 正文
	Author    string    `gorm:"type:varchar(100);not null;default:''" json:"author"`  // 作者
	Category  string    `gorm:"type:varchar(50);not null;default:''" json:"category"` // 分类
	Status    int8      `gorm:"type:tinyint;not null;default:0" json:"status"`        // 状态：0草稿 1已发布
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (News) TableName() string {
	return "news"
}

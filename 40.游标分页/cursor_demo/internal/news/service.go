package news

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

type ListResult struct {
	List       []News `json:"list"`
	NextCursor string `json:"next_cursor"`
	HasMore    bool   `json:"has_more"`
}

// cursor 记录上一页最后一条数据的位置（created_at + id 保证排序唯一）
type cursor struct {
	CreatedAt time.Time
	ID        uint
}

var ErrInvalidCursor = errors.New("无效的分页游标")

// 游标base64编码
func encodeCursor(c cursor) string {
	raw := fmt.Sprintf("%d:%d", c.CreatedAt.UnixNano(), c.ID)
	return base64.URLEncoding.EncodeToString([]byte(raw))
}

// 游标base64解码
func decodeCursor(s string) (cursor, error) {
	b, err := base64.URLEncoding.DecodeString(s)
	if err != nil {
		return cursor{}, err
	}
	parts := strings.SplitN(string(b), ":", 2)
	if len(parts) != 2 {
		return cursor{}, ErrInvalidCursor
	}
	ns, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return cursor{}, err
	}
	id, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		return cursor{}, err
	}
	return cursor{time.Unix(0, ns), uint(id)}, nil
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

var ErrStatus = errors.New("文章状态错误!")

func (s *Service) Add(ctx context.Context, news *News) error {
	if !checkStatus(news.Status) {
		return ErrStatus
	}

	if err := gorm.G[News](s.db).Create(ctx, news); err != nil {
		return err
	}

	return nil
}

// 检查文章状态是否是已发布或者草稿，其他都是非法的
func checkStatus(status int8) bool {
	return status == StatusDraft || status == StatusPublished
}

const (
	defaultPage = 10
	maxPage     = 50
)

func (s *Service) List(ctx context.Context, cursorStr string, size int, status *int8) (*ListResult, error) {
	if size <= 0 {
		size = defaultPage
	}
	if size > maxPage {
		size = maxPage
	}

	query := gorm.G[News](s.db).Scopes()

	if status != nil {
		if !checkStatus(*status) {
			return nil, ErrStatus
		}
		query = query.Where("status = ?", *status)
	}

	if strings.TrimSpace(cursorStr) != "" {
		cur, err := decodeCursor(cursorStr)
		if err != nil {
			return nil, err
		}
		// 补充一种命名参数的方式，区别于？位置参数，可以重复使用
		query = query.Where("created_at < @created_at OR (created_at = @created_at AND id < @id)",
			sql.Named("created_at", cur.CreatedAt),
			sql.Named("id", cur.ID),
		)
	}
	// 多查一条为了判断后续是否有数据
	rows, err := query.Order("created_at DESC, id DESC").Limit(size + 1).Find(ctx)
	if err != nil {
		return nil, err
	}
	// len(rows)比size大后面有数据，小于等于就是没有数据
	hasMore := len(rows) > size
	if hasMore {
		// 有数据就缩容，过滤多查的那条数据
		rows = rows[:size]
	}
	if rows == nil {
		// 如果查询为空就返回空，不返回nil
		rows = []News{}
	}

	res := &ListResult{List: rows, HasMore: hasMore}
	// 如果有值就设置游标
	if hasMore {
		// 游标就是查询的最后一条数据的创建时间和id，作为接下来的查询条件
		last := rows[len(rows)-1]
		// base64编码这个构建的游标
		res.NextCursor = encodeCursor(cursor{last.CreatedAt, last.ID})
	}

	return res, nil
}

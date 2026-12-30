package news

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

const (
	defaultPageSize = 10
	maxPageSize     = 50
)

var ErrInvalidCursor = errors.New("无效的分页游标")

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

// 游标进行base64编码
func encodeCursor(c cursor) string {
	raw := fmt.Sprintf("%d:%d", c.CreatedAt.UnixNano(), c.ID)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// 对前端返回的游标进行解码
func decodeCursor(s string) (cursor, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return cursor{}, ErrInvalidCursor
	}
	parts := strings.SplitN(string(b), ":", 2)
	if len(parts) != 2 {
		return cursor{}, ErrInvalidCursor
	}
	ns, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return cursor{}, ErrInvalidCursor
	}
	id, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		return cursor{}, ErrInvalidCursor
	}
	return cursor{CreatedAt: time.Unix(0, ns), ID: uint(id)}, nil
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

var ErrStatus = errors.New("状态错误，只能是草稿(0)或发布(1)")

// 创建新闻
func (s *Service) Add(ctx context.Context, news *News) error {
	if !checkStatus(news.Status) {
		return ErrStatus
	}

	if err := gorm.G[News](s.db).Create(ctx, news); err != nil {
		return err
	}
	return nil
}

// 检查文章状态
func checkStatus(status int8) bool {
	return status == StatusDraft || status == StatusPublished
}

// 游标分页查询新闻列表，按 created_at、id 倒序
// status 为 nil 表示不筛选状态
func (s *Service) List(ctx context.Context, cursorStr string, size int, status *int8) (*ListResult, error) {
	// 防止请求携带小于0的size
	if size <= 0 {
		size = defaultPageSize
	}
	// 防止请求携带巨大的size
	if size > maxPageSize {
		size = maxPageSize
	}

	// 创建查询链式条件query
	query := gorm.G[News](s.db).Scopes()

	// 检查status状态，有就筛选
	if status != nil {
		// 校验状态条件
		if !checkStatus(*status) {
			return nil, ErrStatus
		}
		query = query.Where("status = ?", status)
	}

	// 根据游标来构建查询条件
	if strings.TrimSpace(cursorStr) != "" {
		// 游标base64解码
		cur, err := decodeCursor(cursorStr)
		if err != nil {
			return nil, err
		}
		// 这里只查询上一个数据后面的数据，一是创建时间小于的，而是创建时间相同但是id小于的
		query = query.Where("created_at < ? OR (created_at = ? AND id < ?)", cur.CreatedAt, cur.CreatedAt, cur.ID)
	}

	// 查询最终数据并排序
	// 这里多查一条数据，用来判断是否还有数据
	rows, err := query.Order("created_at DESC, id DESC").Limit(size + 1).Find(ctx)
	if err != nil {
		return nil, err
	}
	// 判断是否还有数据
	hasMore := len(rows) > size
	if hasMore {
		// 缩容将多查询的数据过滤掉
		rows = rows[:size]
	}
	if rows == nil {
		// 查询为空，不返回nil而是空
		rows = []News{}
	}

	res := &ListResult{List: rows, HasMore: hasMore}
	if hasMore {
		last := rows[len(rows)-1]
		res.NextCursor = encodeCursor(cursor{last.CreatedAt, last.ID})
	}
	return res, nil
}

package v1

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	listKeyPrefix    = "notif:list:"
	unreadKeyPrefix  = "notif:unread:"
	notifTTL         = 30 * 24 * time.Hour
	maxNotifications = 200
)

type Store struct {
	client *redis.Client
}

func NewStore(client *redis.Client) *Store {
	return &Store{client: client}
}

func listKey(userId string) string   { return listKeyPrefix + userId }
func unreadKey(userId string) string { return unreadKeyPrefix + userId }

func (s *Store) Save(ctx context.Context, n *Notification) error {
	if n.NotificationId == "" {
		id, _ := uuid.NewV7()
		n.NotificationId = id.String()
	}
	if n.CreatedAt.IsZero() {
		n.CreatedAt = time.Now()
	}
	data, err := json.Marshal(n)
	if err != nil {
		return fmt.Errorf("marshal notification: %w", err)
	}
	key := listKey(n.UserId)
	pipe := s.client.Pipeline()
	pipe.LPush(ctx, key, data)
	pipe.LTrim(ctx, key, 0, maxNotifications-1)
	pipe.Expire(ctx, key, notifTTL)
	if !n.IsRead {
		pipe.Incr(ctx, unreadKey(n.UserId))
		pipe.Expire(ctx, unreadKey(n.UserId), notifTTL)
	}
	_, err = pipe.Exec(ctx)
	return err
}

func (s *Store) List(ctx context.Context, userId string, offset, limit int64) ([]*Notification, int64, error) {
	key := listKey(userId)
	total, err := s.client.LLen(ctx, key).Result()
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []*Notification{}, 0, nil
	}
	end := offset + limit - 1
	rawList, err := s.client.LRange(ctx, key, offset, end).Result()
	if err != nil {
		return nil, 0, err
	}
	results := make([]*Notification, 0, len(rawList))
	for _, raw := range rawList {
		var n Notification
		if err := json.Unmarshal([]byte(raw), &n); err != nil {
			continue
		}
		results = append(results, &n)
	}
	return results, total, nil
}

func (s *Store) UnreadCount(ctx context.Context, userId string) (int64, error) {
	val, err := s.client.Get(ctx, unreadKey(userId)).Result()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	count, _ := strconv.ParseInt(val, 10, 64)
	if count < 0 {
		count = 0
	}
	return count, nil
}

func (s *Store) MarkAsRead(ctx context.Context, userId, notificationId string) error {
	key := listKey(userId)
	rawList, err := s.client.LRange(ctx, key, 0, maxNotifications).Result()
	if err != nil {
		return err
	}
	for i, raw := range rawList {
		var n Notification
		if err := json.Unmarshal([]byte(raw), &n); err != nil {
			continue
		}
		if n.NotificationId != notificationId {
			continue
		}
		if n.IsRead {
			return nil
		}
		n.IsRead = true
		newRaw, err := json.Marshal(n)
		if err != nil {
			return err
		}
		if err := s.client.LSet(ctx, key, int64(i), newRaw).Err(); err != nil {
			return err
		}
		_, _ = s.client.Decr(ctx, unreadKey(userId)).Result()
		return nil
	}
	return nil
}

func (s *Store) MarkAllAsRead(ctx context.Context, userId string) error {
	key := listKey(userId)
	rawList, err := s.client.LRange(ctx, key, 0, maxNotifications).Result()
	if err != nil {
		return err
	}
	for i, raw := range rawList {
		var n Notification
		if err := json.Unmarshal([]byte(raw), &n); err != nil {
			continue
		}
		if n.IsRead {
			continue
		}
		n.IsRead = true
		newRaw, err := json.Marshal(n)
		if err != nil {
			continue
		}
		_ = s.client.LSet(ctx, key, int64(i), newRaw).Err()
	}
	return s.client.Del(ctx, unreadKey(userId)).Err()
}

package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/paincake00/microserv-chi/model"
	"github.com/redis/go-redis/v9"
)

type RedisRepo struct {
	Client *redis.Client
}

// генерация уникального ключа для новой записи в redis
func orderIDKey(id uint64) string {
	return fmt.Sprintf("order:%d", id)
}

func (r *RedisRepo) Insert(ctx context.Context, order model.Order) error {
	data, err := json.Marshal(order)
	if err != nil {
		return fmt.Errorf("failed to encode order: %w", err)
	}

	key := orderIDKey(order.OrderID)

	/*
		Создаем транзакцию: операцию, которая группирует вызовы к Redis.
		Гарантирует атомарность (значит операция лиюо будет выполнена, либо нет. Промежуточного сотояния нет).
	*/
	txn := r.Client.TxPipeline()

	res := txn.SetNX(ctx, key, string(data), 0) // записать если ключ не существует
	if err = res.Err(); err != nil {
		txn.Discard() // откатить транзакцию в случае ошибки
		return fmt.Errorf("failed to insert order into Redis: %w", err)
	}

	// добавить ключ в множество orders для быстрого поиска
	if err = txn.SAdd(ctx, "orders", key).Err(); err != nil {
		txn.Discard()
		return fmt.Errorf("failed to add order key to set: %w", err)
	}

	if _, err = txn.Exec(ctx); err != nil {
		return fmt.Errorf("failed to execute transaction: %w", err)
	}

	return nil
}

var ErrorNotExist = errors.New("order does not exist")

func (r *RedisRepo) FindByID(ctx context.Context, id uint64) (model.Order, error) {
	key := orderIDKey(id)

	res, err := r.Client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return model.Order{}, ErrorNotExist
	} else if err != nil {
		return model.Order{}, fmt.Errorf("failed to get order from Redis: %w", err)
	}

	var order model.Order
	err = json.Unmarshal([]byte(res), &order)
	if err != nil {
		return model.Order{}, fmt.Errorf("failed to decode order: %w", err)
	}

	return order, nil
}

func (r *RedisRepo) DeleteByID(ctx context.Context, id uint64) error {
	key := orderIDKey(id)

	txn := r.Client.TxPipeline()

	err := txn.Del(ctx, key).Err()
	if errors.Is(err, redis.Nil) {
		txn.Discard()
		return ErrorNotExist
	} else if err != nil {
		txn.Discard()
		return fmt.Errorf("failed to delete order from Redis: %w", err)
	}

	if err = txn.SRem(ctx, "orders", key).Err(); err != nil {
		txn.Discard()
		return fmt.Errorf("failed to remove order key from set: %w", err)
	}

	if _, err = txn.Exec(ctx); err != nil {
		return fmt.Errorf("failed to execute transaction: %w", err)
	}

	return nil
}

func (r *RedisRepo) Update(ctx context.Context, order model.Order) error {
	data, err := json.Marshal(order)
	if err != nil {
		return fmt.Errorf("failed to encode order: %w", err)
	}

	key := orderIDKey(order.OrderID)

	// обновить только существущие записи
	err = r.Client.SetXX(ctx, key, string(data), 0).Err()
	if errors.Is(err, redis.Nil) {
		return ErrorNotExist
	} else if err != nil {
		return fmt.Errorf("failed to update order in Redis: %w", err)
	}
	return nil
}

type FindAllPage struct {
	Size   uint64
	Offset uint64
}

type FindResult struct {
	Orders []model.Order
	Cursor uint64
}

func (r *RedisRepo) FindAll(ctx context.Context, page FindAllPage) (FindResult, error) {
	res := r.Client.SScan(ctx, "orders", page.Offset, "*", int64(page.Size))

	keys, cursor, err := res.Result()
	if err != nil {
		return FindResult{}, fmt.Errorf("failed to scan orders: %w", err)
	}

	if len(keys) == 0 {
		return FindResult{
			Orders: []model.Order{},
		}, nil
	}

	xs, err := r.Client.MGet(ctx, keys...).Result()
	if err != nil {
		return FindResult{}, fmt.Errorf("failed to get orders from Redis: %w", err)
	}

	orders := make([]model.Order, len(xs))

	for i, x := range xs {
		x := x.(string)
		var order model.Order

		if err = json.Unmarshal([]byte(x), &order); err != nil {
			return FindResult{}, fmt.Errorf("failed to decode order: %w", err)
		}
		orders[i] = order

	}

	return FindResult{
		Orders: orders,
		Cursor: cursor,
	}, nil
}

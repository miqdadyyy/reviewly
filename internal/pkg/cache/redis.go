package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"

	"strconv"
	"time"

	"github.com/Aincrads/go-project-template/internal/pkg/config"
)

type Redis struct {
	client  *redis.Client
	prefix  string
	timeout time.Duration
	db      int
}

type Reply struct {
	result interface{}
	error  error
}

const ErrorFailedConnect = "failed to connect to redis %s. error: %s"

var ErrorNil = redis.Nil

func ConnectRedisCache(cfg config.RedisConfig) (ICache, error) {
	timeout := time.Duration(cfg.Timeout) * time.Second

	opt, err := redis.ParseURL(cfg.Connection)
	if err != nil {
		return nil, fmt.Errorf(ErrorFailedConnect, cfg.Connection, err)
	}

	opt.DialTimeout = timeout
	opt.ReadTimeout = timeout
	opt.WriteTimeout = timeout
	opt.MaxIdleConns = cfg.MaxIdle
	opt.PoolSize = cfg.MaxActive

	client := redis.NewClient(opt)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf(ErrorFailedConnect, cfg.Connection, err)
	}

	return &Redis{
		client:  client,
		prefix:  cfg.Prefix,
		timeout: timeout,
	}, nil
}

func (r *Redis) withContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, r.timeout)
}

func (r *Redis) SelectDB(db int) ICache {
	r.db = db
	return r
}

func (r *Redis) Do(ctx context.Context, command string, args ...interface{}) IReply {
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	cmdArgs := make([]interface{}, 0, len(args)+1)
	cmdArgs = append(cmdArgs, command)
	cmdArgs = append(cmdArgs, args...)

	cmd := r.client.Do(ctx, cmdArgs...)
	return &Reply{result: cmd.Val(), error: cmd.Err()}
}

func (r *Redis) Ping() error {
	ctx, cancel := r.withContext(context.Background())
	defer cancel()

	result, err := r.client.Ping(ctx).Result()
	if err != nil || result != "PONG" {
		return fmt.Errorf(ErrorFailedConnect, "redis", err)
	}
	return nil
}

func (r *Redis) Exists(ctx context.Context, key string) (bool, error) {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	count, err := r.client.Exists(ctx, r.resolveCacheKey(key)).Result()
	if err != nil {
		return false, fmt.Errorf(ErrorFailedConnect, "redis", err)
	}
	return count > 0, nil
}

func (r *Redis) TTL(ctx context.Context, key string) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	duration, err := r.client.TTL(ctx, r.resolveCacheKey(key)).Result()
	return &Reply{result: int64(duration.Seconds()), error: err}
}

func (r *Redis) Expire(ctx context.Context, key string, expire int) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.Expire(ctx, r.resolveCacheKey(key), time.Duration(expire)*time.Second).
		Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) Incr(ctx context.Context, key string) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.Incr(ctx, r.resolveCacheKey(key)).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) IncrBy(ctx context.Context, key string, incr int) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.IncrBy(ctx, r.resolveCacheKey(key), int64(incr)).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) Decr(ctx context.Context, key string) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.Decr(ctx, r.resolveCacheKey(key)).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) DecrBy(ctx context.Context, key string, decr int) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.DecrBy(ctx, r.resolveCacheKey(key), int64(decr)).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) Get(ctx context.Context, key string) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.Get(ctx, r.resolveCacheKey(key)).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) Set(ctx context.Context, key string, value interface{}) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.Set(ctx, r.resolveCacheKey(key), value, 15*time.Minute).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) SetWithExpire(
	ctx context.Context,
	key string,
	expire int,
	value interface{},
) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.Set(ctx, r.resolveCacheKey(key), value, time.Duration(expire)*time.Second).
		Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) SetNoExpire(ctx context.Context, key string, value interface{}) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.Set(ctx, r.resolveCacheKey(key), value, 0).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) Del(ctx context.Context, key string) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.Del(ctx, r.resolveCacheKey(key)).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) SetStruct(ctx context.Context, key string, value interface{}) IReply {
	defer r.SelectDB(0)
	jsonValue, err := json.Marshal(value)
	if err != nil {
		return &Reply{result: nil, error: err}
	}
	return r.Set(ctx, key, jsonValue)
}

func (r *Redis) SetStructWithExpire(
	ctx context.Context,
	key string,
	expire int,
	value interface{},
) IReply {
	defer r.SelectDB(0)
	jsonValue, err := json.Marshal(value)
	if err != nil {
		return &Reply{result: nil, error: err}
	}
	return r.SetWithExpire(ctx, key, expire, jsonValue)
}

func (r *Redis) SetStructNoExpire(ctx context.Context, key string, value interface{}) IReply {
	defer r.SelectDB(0)
	jsonValue, err := json.Marshal(value)
	if err != nil {
		return &Reply{result: nil, error: err}
	}
	return r.SetNoExpire(ctx, r.resolveCacheKey(key), jsonValue)
}

func (r *Redis) SAdd(ctx context.Context, key string, values ...string) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	members := make([]interface{}, len(values))
	for i, v := range values {
		members[i] = v
	}
	result, err := r.client.SAdd(ctx, r.resolveCacheKey(key), members...).Result()
	if err != nil {
		return &Reply{result: result, error: err}
	}
	r.Expire(ctx, key, 15*60)
	return &Reply{result: result, error: err}
}

func (r *Redis) SAddWithExpire(
	ctx context.Context,
	key string,
	expire int,
	values ...string,
) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	members := make([]interface{}, len(values))
	for i, v := range values {
		members[i] = v
	}
	result, err := r.client.SAdd(ctx, r.resolveCacheKey(key), members...).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) SAddNoExpire(ctx context.Context, key string, values ...string) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	members := make([]interface{}, len(values))
	for i, v := range values {
		members[i] = v
	}
	result, err := r.client.SAdd(ctx, r.resolveCacheKey(key), members...).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) SRem(ctx context.Context, key string, values ...string) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	members := make([]interface{}, len(values))
	for i, v := range values {
		members[i] = v
	}
	result, err := r.client.SRem(ctx, r.resolveCacheKey(key), members...).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) SIsMember(ctx context.Context, key, value string) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.SIsMember(ctx, r.resolveCacheKey(key), value).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) SMembers(ctx context.Context, key string) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.SMembers(ctx, r.resolveCacheKey(key)).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) SCard(ctx context.Context, key string) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.SCard(ctx, r.resolveCacheKey(key)).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) HSet(ctx context.Context, name string, obj interface{}) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.HSet(ctx, name, obj).Result()
	if err != nil {
		return &Reply{result: result, error: err}
	}
	r.Expire(ctx, name, 15*60)
	return &Reply{result: result, error: err}
}

func (r *Redis) HSetWithExpire(
	ctx context.Context,
	name string,
	expire int,
	obj interface{},
) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.HSet(ctx, name, obj).Result()
	if err != nil {
		return &Reply{result: result, error: err}
	}
	r.Expire(ctx, name, expire)
	return &Reply{result: result, error: err}
}

func (r *Redis) HSetNoExpire(ctx context.Context, name string, obj interface{}) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.HSet(ctx, name, obj).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) HGet(ctx context.Context, name, key string) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.HGet(ctx, name, key).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) HGetAll(ctx context.Context, name string) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.HGetAll(ctx, name).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) HDel(ctx context.Context, name, key string) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.HDel(ctx, name, key).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) ZAdd(ctx context.Context, key string, value interface{}, score int) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.ZAdd(ctx, key, redis.Z{Score: float64(score), Member: value}).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) ZRem(ctx context.Context, key string, value interface{}) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	result, err := r.client.ZRem(ctx, key, value).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) ZRange(ctx context.Context, values ...interface{}) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	if len(values) < 3 {
		return &Reply{result: nil, error: fmt.Errorf("ZRange requires at least key, start, stop")}
	}
	key := fmt.Sprintf("%v", values[0])
	start, _ := strconv.ParseInt(fmt.Sprintf("%v", values[1]), 10, 64)
	stop, _ := strconv.ParseInt(fmt.Sprintf("%v", values[2]), 10, 64)

	result, err := r.client.ZRange(ctx, key, start, stop).Result()
	return &Reply{result: result, error: err}
}

func (r *Redis) ZInterStore(ctx context.Context, values ...interface{}) IReply {
	defer r.SelectDB(0)
	ctx, cancel := r.withContext(ctx)
	defer cancel()

	cmdArgs := make([]interface{}, 0, len(values)+1)
	cmdArgs = append(cmdArgs, "ZINTERSTORE")
	cmdArgs = append(cmdArgs, values...)
	cmd := r.client.Do(ctx, cmdArgs...)
	return &Reply{result: cmd.Val(), error: cmd.Err()}
}

func (r *Redis) resolveCacheKey(key string) string {
	return r.prefix + "_" + key
}

func (rp *Reply) Unmarshal(obj interface{}) error {
	var b []byte
	switch v := rp.result.(type) {
	case string:
		b = []byte(v)
	case []byte:
		b = v
	default:
		if rp.error != nil {
			return rp.error
		}
		return fmt.Errorf("unexpected reply type %T", rp.result)
	}
	return json.Unmarshal(b, obj)
}

func (rp *Reply) Error() error {
	return rp.error
}

func (rp *Reply) String() (string, error) {
	if rp.error != nil {
		return "", rp.error
	}
	switch v := rp.result.(type) {
	case string:
		return v, nil
	default:
		return fmt.Sprintf("%v", rp.result), nil
	}
}

func (rp *Reply) Float64() (float64, error) {
	if rp.error != nil {
		return 0, rp.error
	}
	switch v := rp.result.(type) {
	case float64:
		return v, nil
	case int64:
		return float64(v), nil
	case string:
		return strconv.ParseFloat(v, 64)
	default:
		return 0, fmt.Errorf("unexpected type %T for float64", rp.result)
	}
}

func (rp *Reply) Int64() (int64, error) {
	if rp.error != nil {
		return 0, rp.error
	}
	switch v := rp.result.(type) {
	case int64:
		return v, nil
	case float64:
		return int64(v), nil
	case string:
		return strconv.ParseInt(v, 10, 64)
	default:
		return 0, fmt.Errorf("unexpected type %T for int64", rp.result)
	}
}

func (rp *Reply) Int() (int, error) {
	v, err := rp.Int64()
	return int(v), err
}

func (rp *Reply) Bool() (bool, error) {
	if rp.error != nil {
		return false, rp.error
	}
	switch v := rp.result.(type) {
	case bool:
		return v, nil
	case int64:
		return v != 0, nil
	case string:
		return strconv.ParseBool(v)
	default:
		return false, fmt.Errorf("unexpected type %T for bool", rp.result)
	}
}

func (rp *Reply) Strings() ([]string, error) {
	if rp.error != nil {
		return nil, rp.error
	}
	switch v := rp.result.(type) {
	case []string:
		return v, nil
	case []interface{}:
		result := make([]string, len(v))
		for i, item := range v {
			result[i] = fmt.Sprintf("%v", item)
		}
		return result, nil
	default:
		return nil, fmt.Errorf("unexpected type %T for strings", rp.result)
	}
}

func (rp *Reply) Bytes() ([]byte, error) {
	if rp.error != nil {
		return nil, rp.error
	}
	switch v := rp.result.(type) {
	case []byte:
		return v, nil
	case string:
		return []byte(v), nil
	default:
		return nil, fmt.Errorf("unexpected type %T for bytes", rp.result)
	}
}

func (rp *Reply) Struct(obj interface{}) error {
	if rp.error != nil {
		return rp.error
	}
	switch v := rp.result.(type) {
	case map[string]string:
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		return json.Unmarshal(b, obj)
	default:
		return fmt.Errorf("unexpected type %T for struct scan", rp.result)
	}
}

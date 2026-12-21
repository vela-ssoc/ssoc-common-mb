package model

import (
	"encoding/binary"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// ObjectIDToInt64 由 ObjectID 推导旧版协议使用的 int64 节点 ID。
// ObjectID 共 12 字节：4 字节时间戳 + 5 字节随机数 + 3 字节计数器，
// 这里取后 8 字节并清掉最高位，保证结果为正数。
//
// 迁移进来的旧节点是自增的小整数，这里生成的是 63 位大整数，两者不会冲突。
func ObjectIDToInt64(oid bson.ObjectID) int64 {
	const maxInt64 = 1<<63 - 1
	return int64(binary.BigEndian.Uint64(oid[4:]) & maxInt64)
}

// Int64ToObjectID 由旧库的自增 ID 和创建时间确定性地生成 ObjectID：
// 前 4 字节写 at 的 Unix 时间戳（at 为零值时补零），后 8 字节写旧 ID（大端）。
// 这样生成的 ObjectID 时间戳部分与真实数据一致，同时仍能与 ObjectIDToInt64 互逆。
// 迁移时不需要保留 idv1 字段，也不需要持久化 idv1 → _id 映射表。
func Int64ToObjectID(idv1 int64, at time.Time) bson.ObjectID {
	var oid bson.ObjectID
	if !at.IsZero() {
		if sec := at.Unix(); sec > 0 {
			binary.BigEndian.PutUint32(oid[:4], uint32(sec))
		}
	}
	binary.BigEndian.PutUint64(oid[4:], uint64(idv1))

	return oid
}

package model

import (
	"cmp"
	"encoding/binary"
	"strconv"
	"strings"
)

// SemVer https://semver.org/lang/zh-CN/
type SemVer struct {
	Literal string `bson:"literal" json:"literal"` // 原始版本字面值，如 "2.3.2"
	Weight  uint64 `bson:"weight"  json:"weight"`  // 压缩后的排序权重，仅用于比较
}

func (s SemVer) Compare(b SemVer) int {
	return cmp.Compare(s.Weight, b.Weight)
}

func (s SemVer) String() string {
	return s.Literal
}

// Next 返回当前版本的下一个版本。
//
// 版本号按照 MAJOR.MINOR.PATCH 的顺序递增，采用逐级进位规则：
//   - PATCH 加 1；
//   - PATCH 溢出时，MINOR 加 1，PATCH 归零；
//   - MINOR 溢出时，MAJOR 加 1，MINOR 和 PATCH 归零。
//
// 返回结果始终为正式版本，PRERELEASE 和 BUILD 元数据不予保留。
// 空版本（Literal 为空）时，返回初始版本 1.0.0。
//
// 注意：本方法依赖 SemVer 的 uint64 编码布局，不负责处理版本号溢出。
func (s SemVer) Next() SemVer {
	if s.Literal == "" || s.Weight == 0 {
		return ParseSemVer("1.0.0")
	}
	var bucket [8]byte
	binary.BigEndian.PutUint64(bucket[:], s.Weight)
	for i := 2; i >= 0; i-- {
		bucket[i]++
		if bucket[i] != 0 {
			break
		}
	}

	bucket[2]++
	// 清空 PRERELEASE，并将其填充为正式版本哨兵值。
	for i := 3; i < len(bucket); i++ {
		bucket[i] = 0xff
	}
	num := binary.BigEndian.Uint64(bucket[:])

	return DecodeSemver(num)
}

// ParseSemVer 将版本号解析并压缩为 uint64 权重，用于高效比较版本优先级。
//
// 注意：本实现不是完整的 SemVer 2.0.0 实现，仅支持满足以下约束的版本号。
// 调用者必须在调用前完成版本号合法性校验，本函数不负责校验输入。
//
// 支持的版本格式：
//
//	MAJOR.MINOR.PATCH[-PRERELEASE][+BUILD]
//
// 输入约束：
//
//   - MAJOR、MINOR、PATCH 必须是十进制非负整数，取值范围为 [0, 255]。
//   - MAJOR、MINOR、PATCH 不允许包含前导零（数字 0 本身除外）。
//   - PRERELEASE 可选，长度最多为 5 个字节。
//   - PRERELEASE 仅支持 ASCII 字符，且不得包含 0x00 和 0xff。
//   - PRERELEASE 按字节字典序比较，不支持 SemVer 标准中的点分标识符语义。
//   - BUILD 可选，不参与版本优先级比较。
//
// uint64 编码布局（大端序）：
//
//	+--------+--------+--------+-----------------------------+
//	|  1 byte|  1 byte|  1 byte|          5 bytes             |
//	+--------+--------+--------+-----------------------------+
//	| MAJOR  | MINOR  | PATCH  |          PRERELEASE          |
//	+--------+--------+--------+-----------------------------+
//
// 比较规则：
//
//   - MAJOR、MINOR、PATCH 按照数值依次比较。
//   - 存在 PRERELEASE 的版本低于对应的正式版本。
//   - PRERELEASE 按照字节字典序比较。
//   - 不存在 PRERELEASE 时，剩余 5 个字节全部填充 0xff，
//     以保证正式版本高于对应的所有预发布版本。
//   - BUILD 不影响比较结果，相同版本核心部分和 PRERELEASE
//     的不同 BUILD 元数据具有相同权重。
//
// 编码限制：
//
//   - PRERELEASE 最多保留 5 个字节，不足部分使用 0x00 填充。
//   - 编码仅保留版本优先级所需的信息，不保证能够通过 Weight
//     完整还原原始版本字符串。
//   - 超出上述约束的输入可能产生错误或不符合预期的比较结果。
func ParseSemVer(literal string) SemVer {
	sv := SemVer{Literal: literal}

	// 版本号 MAJOR.MINOR.PATCH 位按照点分十进制依次比较。
	//
	// - 号后面是 PRERELEASE，PRERELEASE 按照字典序大小比较，
	// 所有带 PRERELEASE 的版本号，都要小于主版本号，例如：
	// 0.0.1 > 0.0.1-alpha
	// 0.0.1 > 0.0.1-balabala
	//
	// + 号后面的是 BUILD，不影响版本优先级比较。例如：
	// 0.0.1 == 0.0.1+balabala 大小是一样的。
	literal, _, _ = strings.Cut(literal, "+") // 移除 BUILD 部分
	semver, prerelease, _ := strings.Cut(literal, "-")
	bucket := make([]byte, 8) // uint64
	for i, v := range strings.SplitN(semver, ".", 3) {
		n, _ := strconv.Atoi(v) // 假定是符合预期的
		bucket[i] = byte(n)
	}

	idx := 3 // PRERELEASE 剩余位置
	if prerelease == "" {
		// 无 PRERELEASE 说明是主版本号，填充 0xff 保证结果最大。
		for ; idx < len(bucket); idx++ {
			bucket[idx] = 0xff
		}
		sv.Weight = binary.BigEndian.Uint64(bucket)

		return sv
	}

	for _, b := range []byte(prerelease) {
		if idx >= len(bucket) { // 满了
			break
		}
		bucket[idx] = b
		idx++
	}
	sv.Weight = binary.BigEndian.Uint64(bucket)

	return sv
}

func DecodeSemver(num uint64) SemVer {
	sv := SemVer{Weight: num}

	var bucket [8]byte
	binary.BigEndian.PutUint64(bucket[:], num)

	major := strconv.Itoa(int(bucket[0]))
	minor := strconv.Itoa(int(bucket[1]))
	patch := strconv.Itoa(int(bucket[2]))

	// 正式版本：后三个字节全部为 0xff
	if bucket[3] == 0xff &&
		bucket[4] == 0xff &&
		bucket[5] == 0xff &&
		bucket[6] == 0xff &&
		bucket[7] == 0xff {
		sv.Literal = major + "." + minor + "." + patch
		return sv
	}

	// 预发布版本：截取到第一个 0 字节
	prerelease := bucket[3:]
	for i, b := range prerelease {
		if b == 0 {
			prerelease = prerelease[:i]
			break
		}
	}
	sv.Literal = major + "." + minor + "." + patch + "-" + string(prerelease)

	return sv
}

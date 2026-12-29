package quickjs

// AddFunc は、Goの関数をCの関数ポインタとして使える番号を返す。
// f の型は、Cの宣言をwasmに直したものと一致させる（int32、int64、float64だけを使う）。
func (m *Module) AddFunc(f any) int32 {
	m.t0 = append(m.t0, f)
	return int32(len(m.t0) - 1)
}

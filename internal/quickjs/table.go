package quickjs

// AddFunc は、Goの関数をCの関数ポインタとして使える番号を返す。
// f の型は、Cの宣言をwasmに直し（int32、int64、float64だけを使う）、先頭に *Module を足したものと一致させる。
func (m *Module) AddFunc(f any) int32 {
	m.t0 = append(m.t0, f)
	return int32(len(m.t0) - 1)
}

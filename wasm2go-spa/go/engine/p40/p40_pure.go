package p40

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p39"
	"math"
	"unsafe"
)

func Fn45(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, ao, ap, aq, ar, u, v, as, at, w, x, au, av, aw, ax, ay int64
	var az, y, aA, z, A, aB, aC, j, aD, aE, aF, aG, aH, aI, B, C int64
	var e, D, E, F, G, aJ, aK, aL, aM, aN, aO, aP, aQ, H, I, J int64
	var aR, p, K, L, N, aS, q, O, P, aT, aU, Q, aV, aW, aX, aY int64
	var R, aZ, S, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, b, bo, bp, bq, T, k, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, g, r, bC, c, U, bD, V, s, bE, bF, bG, bH, bI, bJ int32
	var bK, W, bL, X, Y, t, l, bM, bN, bO, bP, n, bQ, bR, o, Z int32
	var aa, ab, bS, bT, bU, bV, bW, bX, ac, bY, ad, ae, bZ, b0, b1, b2 int32
	var b3, b4, b5, af, b6, ag, ah, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci int32
	var ai, cj, aj, ak, al, ck, cl, f, cm, h, cn, co, am, an, cp, cq float64
	var cr, cs, i float64
	d = 0
	bn = m.G0
	b = bn - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	Fn2612(m, b+672, b+496, 96392, 1185776)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ai = float64(0)
	bp = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bp != 7 {
		i = ai
		goto b
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(cj) != 0 {
		i = ai
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ar
	Fn2612(m, b+672, b+480, 96448, 1185848)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u
	aj = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aj
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	k = T + l1
	v = u & 4294967295
h:
	if v != 72 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(aj))))
	al = base.F64_convert_i32_u(br)
q:
	if base.F64_gt(al, float64(0)) != 0 {
		goto i
	}
	i = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 688
	return
a:
	return
d:
	Fn2501(m, 42, 68104)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	Fn2612(m, b+672, b+416, 82336, 1185920)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+680))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	Fn736(m, b+672, b+400)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	Fn753(m, b+624, l1, b+384)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if by != 7 {
		goto j
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(cl) != 0 {
		goto j
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	Fn2612(m, b+672, b+304, 82336, 1185992)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = f
	j = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	aD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	Fn2612(m, b+672, b+288, 16, 1186064)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aE
	cm = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cm
	aF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	Fn2612(m, b+672, b+272, 68448, 1186136)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	B = *(*int64)(unsafe.Add(a, uint32(b)+680))
	h = *(*float64)(unsafe.Add(a, uint32(b)+672))
	g = b + 528
	r = b + 256
	bC = m.G0
	c = bC - 48
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if U == 6 {
		goto r
	}
	if U != 33 {
		goto s
	}
	bD = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = *(*float64)(unsafe.Add(a, uint32(r)))
	s = V + base.I32_trunc_sat_f64_u(cn)
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if bE == bD {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bF != 0 {
		goto u
	}
t:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
c:
	E = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	Fn1221(m, g, c)
	a = m.M
k:
	m.G0 = c + 48
	G = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(G+-1) {
		goto v
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+528))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto l
	}
	goto d
w:
	au = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	bt = Fn2606(m, b+448, b+432)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == -1 {
		goto i
	}
	i = float64(1)
	goto b
p:
	as = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = at
	Fn1690(m, b+672, b+464)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+672))
	w = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ak
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	if w != x {
		goto w
	}
	al = ak
	goto q
x:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	Fn2612(m, b+544, b+48, 112184, 1471112)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	Fn1693(m, b+672, b+32, b+16)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto h
j:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ba
	Fn154(m, b+640, l1, b+368)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if cb != 7 {
		goto y
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(cs) == 0 {
		goto z
	}
y:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bc
	Fn42(m, b+672, l1, b+352)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
z:
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cd == 0 {
		goto A
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	Fn1531(m, b+592, b+336, 96392, b+320, 1186424, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	i = float64(0)
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	co = *(*float64)(unsafe.Add(a, uint32(r)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+base.I32_trunc_sat_f64_u(co))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[1]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(bJ)>>4) & 1)
	goto k
s:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto k
u:
	bG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = *(*int64)(unsafe.Add(a, uint32(V+bG)))
	if e == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
l:
	W = b + 576
	bL = 4
	X = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[3]))))
	t = X * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if uint32(bM) <= uint32(l) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = l + Y
	bN = *(*int32)(unsafe.Add(a, _consts[6]))
	bO = 7
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(l)>>4)))) = uint8(bO)
	n = l
C:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(n)
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	o = bR + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(bL)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bQ)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	Z = n + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto D
	}
	ab = aa
E:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ab
	aL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn2612(m, b+560, b+224, 328, 1186208)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	Fn1148(m, b+672, b+208, b+192)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	H = B + -1
	if 3 < uint64(H) {
		goto e
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto G
	}
	J = I
H:
	p = J
m:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = p
	K = j + -1
	if 3 < uint64(K) {
		goto f
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto I
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto J
	}
	N = L
K:
	q = N
n:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	O = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Fn1718(m, b+608, b+176, b+160, b+144, 2, b+512)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[7]))) = cp
	Q = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = uint8(Q)
	if uint32(base.I32_wrap_i64(Q)) < 3 {
		goto g
	}
	bX = 0
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	if ac == bX {
		goto g
	}
	if uint32(l1) < uint32(ac) {
		goto L
	}
	bY = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = int32(uint32(l1) >> 5)
	ae = bY + ad&134217472 + ad&224
	aV = *(*int64)(unsafe.Add(a, uint32(ae)))
	aW = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	if aV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aW^-1) == 0 {
		goto g
	}
L:
	bZ = *(*int32)(unsafe.Add(a, _consts[11]))
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(l1)>>9)))) = uint8(b0)
g:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	Fn2612(m, b+672, b+128, 82352, 1186280)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cq
	R = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	Fn2612(m, b+672, b+112, 68136, 1186352)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cr
	S = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	Fn1682(m, b+672, b+96, b+80, b+64)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = 7
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[7]))) = 0
	b5 = 0
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	if af == b5 {
		goto o
	}
	if uint32(l1) < uint32(af) {
		goto M
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = int32(uint32(l1) >> 5)
	ah = b6 + ag&134217472 + ag&224
	a5 = *(*int64)(unsafe.Add(a, uint32(ah)))
	a6 = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if a5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(a6^-1) == 0 {
		goto o
	}
M:
	b7 = *(*int32)(unsafe.Add(a, _consts[11]))
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(l1)>>9)))) = uint8(b8)
o:
	if v != 72 {
		goto x
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn1231(m, b+672, b)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto h
v:
	if G == 0 {
		goto d
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	bK = Fn2487(m, b+240)
	a = m.M
	if bK == 0 {
		goto d
	}
	goto l
B:
	bP = Fn2503(m, Y, 7)
	a = m.M
	n = bP
	goto C
D:
	ab = Z
	goto E
e:
	p = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto m
F:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aR = Fn2603(m, h)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	p = aR
	goto m
G:
	J = 9221120237041090560
	goto H
f:
	q = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto n
I:
	if base.F64_ge(f, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aS = Fn2603(m, f)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	q = aS
	goto n
J:
	N = 9221120237041090560
	goto K
A:
	Fn2501(m, 42, 67560)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn87(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32) {
	a := m.M
	var i, v, B, C, aI, aJ, D, aK, aL, l, aM, aN, E, aO, aP, aQ int64
	var aR, F, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, G, a4 int64
	var a5, H, a6, a7, I, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, J, K, L, f, N, O, P, bq, d int64
	var br, bs, bt, bu, Q, R, g, S, T, U, bv, e, bw, bx, by, bz int64
	var bA, b, bB, w, c, bC, bD, bE, V, W, X, n, bF, Y, bG, o int32
	var Z, bH, p, bI, bJ, aa, bK, ab, ac, bL, bM, bN, bO, ad, bP, ae int32
	var af, bQ, bR, bS, bT, ag, bU, ah, ai, bV, bW, bX, aj, bY, ak, al int32
	var bZ, b0, b1, am, b2, an, ao, b3, b4, b5, ap, b6, aq, ar, b7, b8 int32
	var b9, as, ca, at, au, cb, cc, cd, ce, cf, av, aw, ax, x, q, cg int32
	var ch, ci, j, r, ay, cj, ck, cl, cm, az, aA, aB, y, s, cn, co int32
	var cp, k, t, aC, cq, cr, cs, ct int32
	var cu, aD, cv, h, aE, z, aF, u, aG, A, aH, cw, cx, cy, cz float64
	i = 0
	bA = m.G0
	b = bA - 912
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if v == i {
		goto n
	}
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = C
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aI
	Fn1531(m, b+896, b+544, 90520, b+528, 1331144, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	c = w + l1
i:
	Fn88(m, b+896, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	if bD != 1 {
		goto i
	}
	cu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if base.F64_ne(cu, float64(0)) != 0 {
		goto i
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = D
	aD = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aD
	if D == 1 {
		h = aD
		goto o
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aL
	Fn1001(m, b+896, b+512)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+896))
	h = cv
o:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
q:
	if W&6 != 0 {
		goto r
	}
	u = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = base.I32_trunc_sat_f64_u(u)
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	n = base.I32_wrap_i64(l)
	if n != 7 {
		goto s
	}
	if X == 0 {
		goto t
	}
s:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	Fn2612(m, b+880, b+336, 69792, 1331216)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+888))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if l != 1 {
		goto u
	}
	if E != 1 {
		goto b
	}
	if base.F64_eq(u, aG) != 0 {
		goto c
	}
b:
	A = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = A
	aH = *(*float64)(unsafe.Add(a, uint32(l4)))
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if F != 1 {
		goto v
	}
	p = base.B2i32(o == 1) & base.F64_eq(aH, A)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(p)
	if p == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(l1)
	bI = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2400)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(c)+2392)) = 0
	bJ = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	if aa == bJ {
		goto l
	}
	if uint32(l1) < uint32(aa) {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = int32(uint32(l1) >> 5)
	ac = bK + ab&134217472 + ab&224
	aW = *(*int64)(unsafe.Add(a, uint32(ac)))
	aX = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if aW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aX^-1) == 0 {
		goto l
	}
w:
	bL = *(*int32)(unsafe.Add(a, _consts[11]))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(l1)>>9)))) = uint8(bM)
l:
	bN = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint8(bN)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = 0
	bO = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	if ad == bO {
		goto m
	}
	if uint32(l1) < uint32(ad) {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, _consts[10]))
	ae = int32(uint32(l1) >> 5)
	af = bP + ae&134217472 + ae&224
	aY = *(*int64)(unsafe.Add(a, uint32(af)))
	aZ = *(*int64)(unsafe.Add(a, uint32(af)+16))
	if aY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aZ^-1) == 0 {
		goto m
	}
x:
	bQ = *(*int32)(unsafe.Add(a, _consts[11]))
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ+int32(uint32(l1)>>9)))) = uint8(bR)
m:
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2592)) = uint8(bS)
	*(*int64)(unsafe.Add(a, uint32(c)+2584)) = 0
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = u
	if uint32(n) < 3 {
		goto d
	}
	bT = 0
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	if ag == bT {
		goto d
	}
	if uint32(l1) < uint32(ag) {
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = int32(uint32(l1) >> 5)
	ai = bU + ah&134217472 + ah&224
	a0 = *(*int64)(unsafe.Add(a, uint32(ai)))
	a1 = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if a0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(a1^-1) == 0 {
		goto d
	}
y:
	bV = *(*int32)(unsafe.Add(a, _consts[11]))
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(l1)>>9)))) = uint8(bW)
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+1632)) = uint8(v)
	cw = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+1624)) = cw
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto e
	}
	bX = 0
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	if aj == bX {
		goto e
	}
	if uint32(l1) < uint32(aj) {
		goto z
	}
	bY = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = int32(uint32(l1) >> 5)
	al = bY + ak&134217472 + ak&224
	a2 = *(*int64)(unsafe.Add(a, uint32(al)))
	a3 = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if a2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(a3^-1) == 0 {
		goto e
	}
z:
	bZ = *(*int32)(unsafe.Add(a, _consts[11]))
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(l1)>>9)))) = uint8(b0)
e:
	cx = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = cx
	G = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto f
	}
	b1 = 0
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	if am == b1 {
		goto f
	}
	if uint32(l1) < uint32(am) {
		goto A
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[10]))
	an = int32(uint32(l1) >> 5)
	ao = b2 + an&134217472 + an&224
	a4 = *(*int64)(unsafe.Add(a, uint32(ao)))
	a5 = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	if a4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(a5^-1) == 0 {
		goto f
	}
A:
	b3 = *(*int32)(unsafe.Add(a, _consts[11]))
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(l1)>>9)))) = uint8(b4)
f:
	cy = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = cy
	H = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto g
	}
	b5 = 0
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	if ap == b5 {
		goto g
	}
	if uint32(l1) < uint32(ap) {
		goto B
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[10]))
	aq = int32(uint32(l1) >> 5)
	ar = b6 + aq&134217472 + aq&224
	a6 = *(*int64)(unsafe.Add(a, uint32(ar)))
	a7 = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	if a6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(a7^-1) == 0 {
		goto g
	}
B:
	b7 = *(*int32)(unsafe.Add(a, _consts[11]))
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(l1)>>9)))) = uint8(b8)
g:
	cz = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = cz
	I = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(I)
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto h
	}
	b9 = 0
	as = *(*int32)(unsafe.Add(a, _consts[9]))
	if as == b9 {
		goto h
	}
	if uint32(l1) < uint32(as) {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, _consts[10]))
	at = int32(uint32(l1) >> 5)
	au = ca + at&134217472 + at&224
	a8 = *(*int64)(unsafe.Add(a, uint32(au)))
	a9 = *(*int64)(unsafe.Add(a, uint32(au)+16))
	if a8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(a9^-1) == 0 {
		goto h
	}
C:
	cb = *(*int32)(unsafe.Add(a, _consts[11]))
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(l1)>>9)))) = uint8(cc)
h:
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	Fn146(m, b+896, l1, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
t:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ce == 0 {
		goto D
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
E:
	m.G0 = b + 912
	return
c:
	az = 72
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[3]))))
	y = aA * 12
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	cn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if uint32(cn) <= uint32(s) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))) = s + aB
	co = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(s)>>4)))) = uint8(az)
	k = s
G:
	t = w + k
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k + 16
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	Q = 4640431650423963648
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	Fn2574(m, k, aC, b+288)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	S = 4640431650423963648
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(k)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bv
	Fn776(m, b+864, b+272, b+256, b+240, b+224)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	bw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bx
	Fn984(m, b+608, b+208, b+192, b+176, b+160)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bz
	Fn2499(m, b+144)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	av = 72
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[3]))))
	x = aw * 12
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	cg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(cg) <= uint32(q) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = q + ax
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(q)>>4)))) = uint8(av)
	j = q
I:
	r = w + j
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j + 16
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	K = 4644460261028134912
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	Fn2574(m, j, ay, b+496)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	N = 4644460261028134912
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(j)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = P
	bq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bq
	Fn776(m, b+864, b+480, b+464, b+448, b+432)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	br = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	Fn984(m, b+752, b+416, b+400, b+384, b+368)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	Fn2499(m, b+352)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2501(m, 42, 67560)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		V = 0
		goto J
	}
	aE = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aE)), h)
	if base.F64_lt(z, float64(0)) != 0 {
		goto K
	}
	aF = z
L:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aF))
J:
	W = V
	goto q
K:
	aF = base.F64_add(z, aE)
	goto L
u:
	Y = base.I32_wrap_i64(E)
	if n&-129 != 67 {
		goto M
	}
	if Y&-129 == 67 {
		goto N
	}
M:
	if n != Y {
		goto b
	}
	if X != base.I32_trunc_sat_f64_u(aG) {
		goto b
	}
	goto c
N:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	bG = Fn2594(m, b+320, b+304)
	a = m.M
	if bG != 0 {
		goto c
	}
	goto b
v:
	Z = base.I32_wrap_i64(F)
	if Z&-129 != 67 {
		goto O
	}
	if o&127 == 67 {
		aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
		aT = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
		aU = *(*int64)(unsafe.Add(a, uint32(b)+896))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
		aV = *(*int64)(unsafe.Add(a, uint32(b)+904))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
		bH = Fn2594(m, b+128, b+112)
		a = m.M
		p = bH
		goto j
	}
O:
	if Z != o {
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = 0
		goto k
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(aH) == base.I32_trunc_sat_f64_u(A))
	goto j
D:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto E
H:
	ci = Fn2503(m, ax, av)
	a = m.M
	j = ci
	goto I
F:
	cp = Fn2503(m, aB, az)
	a = m.M
	k = cp
	goto G
}
func Fn129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, q, aR, aS, aT, G, aU, aV, aW, aX, H, I, aY, aZ, a0, r int64
	var a1, a2, J, K, a3, a4, a5, a6, p, L, a7, a8, a9, ba, bb, bc int64
	var bd, be, d, bf, s, N, bg, bh, t, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH int64
	var bI, b, bJ, O, P, Q, R, bK, S, T, U, bL, V, W, X, bM int32
	var bN, bO, Y, Z, bP, aa, ab, ac, ad, u, ae, af, v, ag, bQ, bR int32
	var ah, ai, aj, ak, e, bS, bT, bU, al, bV, bW, bX, bY, bZ, am, an int32
	var ao, b0, ap, aq, ar, as, at, au int32
	var i, av, w, aw, j, ax, x, ay, k, az, y, aA, aB, b1, f, aC float64
	var z, aD, l, aE, A, aF, aG, b2, g, b3, b4, c, aH, B, aI, b5 float64
	var aJ, b6, C, n, aK, D, aL, o, aM, E, aN, aO, F, aP, aQ float64
	h = 0
	bI = m.G0
	b = bI - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if q == 1 {
		O = l3
		goto h
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	Fn1001(m, b+368, b+304)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	O = b + 368
h:
	i = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
j:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	R = int32(uint32(Q)>>3) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(R)
	if R == 0 {
		I = q
		goto k
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	if G == 1 {
		S = b + 416
		goto l
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	Fn1001(m, b+368, b+288)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	S = b + 368
l:
	j = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
n:
	if q == 1 {
		V = l3
		goto o
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	Fn1001(m, b+352, b+272)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	V = b + 352
o:
	k = *(*float64)(unsafe.Add(a, uint32(V)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
q:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(X&32 | U)
	I = H
k:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	Fn2612(m, b+432, b+256, 90608, 1139480)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a0
	r = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	aB = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if r != 1 {
		goto r
	}
	if base.F64_eq(aB, float64(0)) != 0 {
		goto d
	}
r:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	Fn2612(m, b+368, b+240, 90632, 1139552)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l2))) = K
	if r == 1 {
		f = aB
		goto s
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	Fn1001(m, b+368, b+224)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	f = b1
s:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
u:
	if I == 1 {
		aa = l3
		goto v
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	Fn1001(m, b+352, b+208)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aa = b + 352
v:
	l = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
x:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	ad = ac & Z
	aG = base.F64_convert_i32_s(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aG
	if ad < 1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = u + l1
	b2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = base.I32_trunc_sat_f64_u(b2)
	v = u + af
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = aG
y:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	b3 = *(*float64)(unsafe.Add(a, uint32(ae)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = b3
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	L = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	Fn1682(m, b+384, b+192, b+176, b+160)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if ba == 1 {
		ah = b + 384
		goto z
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	Fn1001(m, b+368, b+144)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ah = b + 368
z:
	b4 = *(*float64)(unsafe.Add(a, uint32(ah)))
	c = base.F64_sub(float64(31), b4)
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
B:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = c
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	if ag != 72 {
		goto C
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto e
	}
	e = base.I32_trunc_sat_f64_u(c)
D:
	if 2147483646 < uint32(e) {
		goto f
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bS) <= uint32(e) {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bT) <= uint32(e) {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = *(*int64)(unsafe.Add(a, uint32(u+bU+e<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto E
	}
	t = 1
	C = base.F64_reinterpret_i64(d)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = C
c:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if bA == 1 {
		am = b + 432
		goto F
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	Fn1001(m, b+368, b+16)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	am = b + 368
F:
	n = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
H:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if bD == 1 {
		ap = b + 384
		goto I
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	Fn1001(m, b+352, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ap = b + 352
I:
	o = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
K:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(ar | ao)
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
M:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	au = at & int32(int64(int32(1)<<(uint(aj)%32))^int64(int32(-1)))
	aQ = base.F64_convert_i32_s(au)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aQ
	if 0 < au {
		g = aQ
		goto y
	}
d:
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	m.G0 = b + 448
	return
a:
	return
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		P = 0
		goto N
	}
	av = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), av)), i)
	if base.F64_lt(w, float64(0)) != 0 {
		goto O
	}
	aw = w
P:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aw))
N:
	Q = P
	goto j
O:
	aw = base.F64_add(w, av)
	goto P
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		T = 0
		goto Q
	}
	ax = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ax)), j)
	if base.F64_lt(x, float64(0)) != 0 {
		goto R
	}
	ay = x
S:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
Q:
	U = T
	goto n
R:
	ay = base.F64_add(x, ax)
	goto S
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		W = 0
		goto T
	}
	az = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), az)), k)
	if base.F64_lt(y, float64(0)) != 0 {
		goto U
	}
	aA = y
V:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aA))
T:
	X = W
	goto q
U:
	aA = base.F64_add(y, az)
	goto V
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		Y = 0
		goto W
	}
	aC = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aC)), f)
	if base.F64_lt(z, float64(0)) != 0 {
		goto X
	}
	aD = z
Y:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aD))
W:
	Z = Y
	goto u
X:
	aD = base.F64_add(z, aC)
	goto Y
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ab = 0
		goto Z
	}
	aE = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aE)), l)
	if base.F64_lt(A, float64(0)) != 0 {
		goto aa
	}
	aF = A
ab:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aF))
Z:
	ac = ab
	goto x
aa:
	aF = base.F64_add(A, aE)
	goto ab
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		ai = 0
		goto ac
	}
	aH = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), aH)), c)
	if base.F64_lt(B, float64(0)) != 0 {
		goto ad
	}
	aI = B
ae:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
ac:
	aj = ai
	goto B
ad:
	aI = base.F64_add(B, aH)
	goto ae
C:
	if ag&-129 != 67 {
		goto af
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	Fn1086(m, b+368, b+96, b+80)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bt
	goto c
e:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ag
	}
	ak = 0
ah:
	e = ak
	goto D
ag:
	ak = -1
	goto ah
f:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	Fn1683(m, b+368, b+64, b+48)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bn
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(af)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	bg = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	Fn1583(m, b+368, b+32, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	t = bh
	C = b6
	goto g
E:
	if d&4398046511104 == 0 {
		goto ai
	}
	al = b + 368
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	s = bf
	aJ = b5
aj:
	if base.I32_wrap_i64(s) != 0 {
		t = s
		C = aJ
		goto g
	}
	goto b
ai:
	s = int64(uint64(d)>>43) & 255
	aJ = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto aj
af:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	Fn1683(m, b+368, b+128, b+112)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	goto c
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		an = 0
		goto ak
	}
	aK = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aK)), n)
	if base.F64_lt(D, float64(0)) != 0 {
		goto al
	}
	aL = D
am:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
ak:
	ao = an
	goto H
al:
	aL = base.F64_add(D, aK)
	goto am
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aq = 0
		goto an
	}
	aM = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), aM)), o)
	if base.F64_lt(E, float64(0)) != 0 {
		goto ao
	}
	aN = E
ap:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
an:
	ar = aq
	goto K
ao:
	aN = base.F64_add(E, aM)
	goto ap
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		as = 0
		goto aq
	}
	aO = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aO)), g)
	if base.F64_lt(F, float64(0)) != 0 {
		goto ar
	}
	aP = F
as:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
aq:
	at = as
	goto M
ar:
	aP = base.F64_add(F, aO)
	goto as
}
func Fn131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var c, v, w, aC, aD, aE, aF, aG, x, aH, aI, y, aJ, aK, aL, z int64
	var A, aM, aN, B, aO, aP, aQ, aR, aS, C, aT, aU, aV, D, l, aW int64
	var aX, aY, aZ, a0, a1, E, F, a2, a3, G, a4, a5, a6, a7, a8, H int64
	var a9, ba, bb, bc, bd, be, bf, bg, I, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, J, bq, br, bs, bt, bu, K int64
	var bv, a, bw, bx, by, L, N, O, bz, P, Q, R, bA, bB, bC, S int32
	var T, U, bD, V, W, bE, bF, X, bG, bH, Y, bI, bJ, Z, aa, ab int32
	var bK, ac, ad, ae, bL, bM, bN, bO, bP, af, ag, ah, bQ, ai, aj, ak int32
	var bR, bS int32
	var d, al, n, am, e, an, o, ao, f, ap, p, aq, g, ar, q, as float64
	var bT, bU, h, at, r, au, av, i, aw, s, ax, bV, j, ay, t, az float64
	var k, aA, u, aB float64
	c = 0
	bv = m.G0
	a = bv - 752
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	bw = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if bw == 0 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = v
	w = 4680764485709856768
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = w
	aC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = v
	Fn1139(m, a+736, a+480, a+464, 639743193)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if aE == 1 {
		L = a + 736
		goto c
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aG
	Fn1001(m, a+592, a+448)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	L = a + 592
c:
	d = *(*float64)(unsafe.Add(b, uint32(L)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
e:
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if x == 1 {
		P = l3
		goto f
	}
	aH = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aI
	Fn1001(m, a+576, a+432)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	P = a + 576
f:
	e = *(*float64)(unsafe.Add(b, uint32(P)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
h:
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_s(R | O)
	aJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = y
	Fn1531(m, a+624, a+416, 87720, a+400, 1141496, 1)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	z = 4680960198779600896
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = A
	aM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = A
	Fn1139(m, a+624, a+384, a+368, -1053101416)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = B
	aO = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aO
	if B == 1 {
		S = a + 736
		goto i
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aQ
	Fn1001(m, a+592, a+352)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	S = a + 592
i:
	f = *(*float64)(unsafe.Add(b, uint32(S)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
k:
	aR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aS
	Fn1001(m, a+576, a+336)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+576))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
m:
	C = 1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = C
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_convert_i32_s(U & (W ^ -1))
	aT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = C
	Fn1531(m, a+624, a+320, 90568, a+304, 1141568, 1)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(b, _consts[0]))
	X = bF + l1
	D = int64(*(*uint8)(unsafe.Add(b, uint32(X)+640)))
	bT = *(*float64)(unsafe.Add(b, uint32(X)+632))
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = bT
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	aW = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aY
	Fn1682(m, a+720, a+288, a+272, a+256)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if aZ == 1 {
		Y = a + 720
		goto n
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a1
	Fn1001(m, a+624, a+240)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Y = a + 624
n:
	E = 4680962947558670336
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = F
	bU = *(*float64)(unsafe.Add(b, uint32(Y)))
	a2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = F
	Fn1139(m, a+624, a+224, a+208, -30831259)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = G
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = a4
	if G == 1 {
		Z = a + 736
		goto o
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a6
	Fn1001(m, a+592, a+192)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Z = a + 592
o:
	h = *(*float64)(unsafe.Add(b, uint32(Z)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
q:
	if x == 1 {
		ac = l3
		goto r
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a8
	Fn1001(m, a+576, a+176)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ac = a + 576
r:
	av = base.F64_sub(float64(31), bU)
	i = *(*float64)(unsafe.Add(b, uint32(ac)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
t:
	H = 1
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = H
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_s(ae | ab)
	a9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = H
	Fn1531(m, a+624, a+160, 90608, a+144, 1141640, 1)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bd
	Fn2612(m, a+624, a+128, 90632, 1141712)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = av
	be = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = be
	bV = *(*float64)(unsafe.Add(b, uint32(a)+624))
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = bV
	bf = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bg
	Fn2612(m, a+704, a+112, 90632, 1141784)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = av
	I = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = I
	bh = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bj
	Fn1683(m, a+672, a+96, a+80)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if bk == 1 {
		af = a + 672
		goto u
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bm
	Fn1001(m, a+624, a+64)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	af = a + 624
u:
	j = *(*float64)(unsafe.Add(b, uint32(af)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
w:
	bn = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if bn == 1 {
		ai = l4
		goto x
	}
	bo = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bp
	Fn1001(m, a+624, a+48)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ai = a + 624
x:
	k = *(*float64)(unsafe.Add(b, uint32(ai)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
z:
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_s(ah | ak&261930 | 1073741824)
	J = 1
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = J
	bq = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = J
	bu = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a))) = bu
	Fn1685(m, a+624, a+32, a+16, a)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(b, uint32(l0))) = K
	m.G0 = a + 752
	return
b:
	Fn2501(m, 42, 67560)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		N = 0
		goto A
	}
	al = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), al)), d)
	if base.F64_lt(n, float64(0)) != 0 {
		goto B
	}
	am = n
C:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(am))
A:
	O = N
	goto e
B:
	am = base.F64_add(n, al)
	goto C
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		Q = 0
		goto D
	}
	an = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), an)), e)
	if base.F64_lt(o, float64(0)) != 0 {
		goto E
	}
	ao = o
F:
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ao))
D:
	R = Q
	goto h
E:
	ao = base.F64_add(o, an)
	goto F
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		T = 0
		goto G
	}
	ap = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ap)), f)
	if base.F64_lt(p, float64(0)) != 0 {
		goto H
	}
	aq = p
I:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
G:
	U = T
	goto k
H:
	aq = base.F64_add(p, ap)
	goto I
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		V = 0
		goto J
	}
	ar = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ar)), g)
	if base.F64_lt(q, float64(0)) != 0 {
		goto K
	}
	as = q
L:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(as))
J:
	W = V
	goto m
K:
	as = base.F64_add(q, ar)
	goto L
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aa = 0
		goto M
	}
	at = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), at)), h)
	if base.F64_lt(r, float64(0)) != 0 {
		goto N
	}
	au = r
O:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
M:
	ab = aa
	goto q
N:
	au = base.F64_add(r, at)
	goto O
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ad = 0
		goto P
	}
	aw = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aw)), i)
	if base.F64_lt(s, float64(0)) != 0 {
		goto Q
	}
	ax = s
R:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ax))
P:
	ae = ad
	goto t
Q:
	ax = base.F64_add(s, aw)
	goto R
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ag = 0
		goto S
	}
	ay = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ay)), j)
	if base.F64_lt(t, float64(0)) != 0 {
		goto T
	}
	az = t
U:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(az))
S:
	ah = ag
	goto w
T:
	az = base.F64_add(t, ay)
	goto U
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aj = 0
		goto V
	}
	aA = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aA)), k)
	if base.F64_lt(u, float64(0)) != 0 {
		goto W
	}
	aB = u
X:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aB))
V:
	ak = aj
	goto z
W:
	aB = base.F64_add(u, aA)
	goto X
}
func Fn196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, aS, b, L, l, q, e, aT, aU, v, N, h, aV, aW, c, O int32
	var w, aX, aY, aZ, P, a0, a1, Q, R, a2, a3, S, x, y, n, T int32
	var a4, a5, U, a6, V, a7, W, X, z, a8, A, B, a9, Y, ba, bb int32
	var Z, C, D, o, aa, bc, bd, ab, be, ac, bf, ad, ae, r, af, bg int32
	var bh, bi, bj, bk, bl, bm, bn, ag, bo, E, bp, bq, br, ah, i, bs int32
	var bt, bu, bv, bw, j, bx, by, d, ai, F, bz, bA, bB, aj, bC, bD int32
	var ak, al, bE, bF, am, G, H, p, an, bG, bH, ao, bI, ap, bJ, aq int32
	var ar, as, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, at, au, I int32
	var av, aw, bV, J, bW, bX int32
	var s, bY, bZ, ax, b0, b1, ay, b2, b3, az, f, aA, aB, b4, b5, b6 int64
	var b7, b8, t, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, aC, aD, cj int64
	var ck, cl, cm, u, cn, aE, aF, co, cp, cq, cr, cs, ct, aG, g, aH int64
	var aI, cu, cv, cw, cx, cy, aJ, aK, k, aL, cz, cA, cB, cC, cD, cE int64
	var aM, aN, cF, cG, cH, aO int64
	var aP, cI, cJ, cK, aQ, aR, cL, cM, cN float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a1, a3, a4, a9, bb, bc, bj, bo, bD, bF, bG, bM, bO
	K = 0
	aS = m.G0
	b = aS - 736
	m.G0 = b
	L = -1
	l = K
	q = K
r:
	switch L + -1 {
	case 0:
		z = q
		goto h
	case 1:
		r = l
		af = q
		goto i
	case 2:
		as = q
		goto j
	default:
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	e = l & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(e)
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bZ
	Fn2612(m, b+648, b+384, 68440, 1145744)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ax
	aP = *(*float64)(unsafe.Add(a, uint32(b)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(e)
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b1
	Fn2612(m, b+632, b+368, 87888, 1145816)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ay
	cI = *(*float64)(unsafe.Add(a, uint32(b)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+696)) = cI
	v = base.I32_wrap_i64(ax)
	if v != 7 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(aP) == 0 {
		goto b
	}
s:
	N = base.I32_wrap_i64(ay)
	if N != 33 {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(e)
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	h = b + 616
	aV = 0
	aW = m.G0
	c = aW - 48
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*float64)(unsafe.Add(a, uint32(b+352)))
	w = O + base.I32_trunc_sat_f64_u(cJ)
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if aX == aV {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aY != 0 {
		goto v
	}
u:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = az
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = az
c:
	aB = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aB
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b4
	P = base.I32_wrap_i64(aB)
	if P == 33 {
		goto w
	}
	if P != 6 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665034322607079424
k:
	m.G0 = c + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(e)
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	a0 = Fn2593(m, b+336, 7560, 8)
	a = m.M
	aR = base.F64_convert_i32_s(a0)
y:
	if base.F64_eq(aR, float64(0)) != 0 {
		goto z
	}
	a1 = 0
	Q = *(*int32)(unsafe.Add(a, _consts[25]))
	R = Q + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = R
	a2 = *(*int32)(unsafe.Add(a, _consts[26]))
	if Q < a2 {
		V = R
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(e)
	a3 = 0
	S = *(*int32)(unsafe.Add(a, _consts[25]))
	x = *(*int32)(unsafe.Add(a, _consts[26]))
	if S <= x {
		T = x
		goto A
	}
	y = x
B:
	if y != 0 {
		goto C
	}
	n = 8
D:
	if n < S {
		y = n
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = n
	T = n
A:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[27]))
	U = Fn906(m, a5, T*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = U
	if U != 0 {
		goto E
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	m.G0 = b + 736
	return
b:
	goto F
a:
	bU = int32(m.ExcTag)
	cH = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bU == 0 {
		goto G
	}
	m.ExcPending = 1
H:
	return
f:
	aM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(e)
	cF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	Fn1531(m, b+664, b+192, 69792, b+176, 1151144, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
I:
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(e)
	Fn2501(m, 42, 67560)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto d
j:
	if as != 0 {
		goto J
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aK
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	aL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	bK = l & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(bK)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	Fn1682(m, b+440, b+240, b+224, b+208)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = bN + -1
	goto b
z:
	switch v {
	case 0:
		goto I
	case 1, 2, 3, 4, 5:
		goto f
	case 6:
		goto K
	default:
	}
	if v != 33 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(e)
	cs = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	j = b + 488
	bx = 0
	by = m.G0
	d = by - 48
	m.G0 = d
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*float64)(unsafe.Add(a, uint32(b+320)))
	F = ai + base.I32_trunc_sat_f64_u(cM)
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if bz == bx {
		goto L
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bA != 0 {
		goto M
	}
L:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aG
e:
	aI = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aI
	cu = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cu
	aj = base.I32_wrap_i64(aI)
	if aj == 33 {
		goto N
	}
	if aj != 6 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665034322607079424
m:
	m.G0 = d + 48
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(e)
	cx = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cy
	bC = Fn2593(m, b+304, 7560, 8)
	a = m.M
	if bC == 0 {
		goto f
	}
K:
	bD = 0
	ak = *(*int32)(unsafe.Add(a, _consts[25]))
	al = ak + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = al
	bE = *(*int32)(unsafe.Add(a, _consts[26]))
	if ak < bE {
		ap = al
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(e)
	bF = 0
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	G = *(*int32)(unsafe.Add(a, _consts[26]))
	if am <= G {
		an = G
		goto P
	}
	H = G
Q:
	if H != 0 {
		goto R
	}
	p = 8
S:
	if p < am {
		H = p
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = p
	an = p
P:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[27]))
	ao = Fn906(m, bH, an*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = ao
	if ao != 0 {
		goto T
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bp != 0 {
		goto U
	}
	bq = E & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(bq)
	Fn2501(m, 42, 67560)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
V:
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = A + -1
	ch = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ch
	ci = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ci
	E = B
	goto o
i:
	if af != 0 {
		goto W
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	bg = r & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(bg)
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn1693(m, b+584, b+112, b+96)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[25]))
	ag = bi + -1
X:
	*(*int32)(unsafe.Add(a, _consts[25])) = ag + -1
	E = r
	goto o
h:
	a8 = 0
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	B = base.B2i32(z == a8)
	if z != 0 {
		goto V
	}
	a9 = 0
	Y = A + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = Y
	ba = *(*int32)(unsafe.Add(a, _consts[26]))
	if A < ba {
		ac = Y
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(B)
	bb = 0
	Z = *(*int32)(unsafe.Add(a, _consts[25]))
	C = *(*int32)(unsafe.Add(a, _consts[26]))
	if Z <= C {
		aa = C
		goto Y
	}
	D = C
Z:
	if D != 0 {
		goto aa
	}
	o = 8
ab:
	if o < Z {
		D = o
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = o
	aa = o
Y:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[27]))
	ab = Fn906(m, bd, aa*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = ab
	if ab != 0 {
		goto ac
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if N == 6 {
		goto ad
	}
	aQ = float64(0)
ae:
	aR = aQ
	goto y
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = *(*int64)(unsafe.Add(a, uint32(O+aZ)))
	if f == 0 {
		aA = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aA
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aA
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn2482(m, c+32, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
x:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665051914793123840
	goto k
w:
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b6
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	cK = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cK))
	goto k
ad:
	aQ = float64(1)
	goto ae
l:
	a7 = *(*int32)(unsafe.Add(a, _consts[27]))
	W = a7 + V*164 + -164
	X = b + 404
	if X == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	z = 0
	goto h
E:
	a6 = *(*int32)(unsafe.Add(a, _consts[25]))
	V = a6
	goto l
C:
	n = y << 1
	goto D
af:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bf = *(*int32)(unsafe.Add(a, _consts[27]))
	ad = bf + ac*164 + -164
	ae = b + 404
	if ae == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	r = B
	af = 0
	goto i
ac:
	be = *(*int32)(unsafe.Add(a, _consts[25]))
	ac = be
	goto p
aa:
	o = D << 1
	goto ab
ag:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = bk + -1
	bl = r & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(bl)
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	cf = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cd
	cg = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cg
	Fn711(m, b+568, l1, b+160, b+144, b+128)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[25]))
	ag = bn
	goto X
U:
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aC
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aD
	ah = 1
	i = E & ah
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(i)
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	Fn1531(m, b+552, b+80, 87888, b+64, 1150928, ah)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(i)
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cm
	Fn2612(m, b+664, b+48, 87824, 1151000)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
	cn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cn
	if u == 0 {
		goto g
	}
	if u != 7 {
		goto ah
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cL) == 0 {
		goto g
	}
ah:
	if base.I32_wrap_i64(u) != 0 {
		goto ai
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(i)
	Fn2501(m, 42, 67560)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto d
g:
	if i != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(i)
	cq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b))) = cr
	Fn2499(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto d
ai:
	aE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aE
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(i)
	co = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	Fn1531(m, b+520, b+32, 87888, b+16, 1151072, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto g
M:
	bB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g = *(*int64)(unsafe.Add(a, uint32(ai+bB)))
	if g == 0 {
		aH = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aH
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aH
		goto e
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto e
	}
	if g&4398046511104 != 0 {
		Fn2482(m, d+32, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
O:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665051914793123840
	goto m
N:
	cv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cw
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	cN = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cN))
	goto m
n:
	bJ = *(*int32)(unsafe.Add(a, _consts[27]))
	aq = bJ + ap*164 + -164
	ar = b + 404
	if ar == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	as = 0
	goto j
T:
	bI = *(*int32)(unsafe.Add(a, _consts[25]))
	ap = bI
	goto n
R:
	p = H << 1
	goto S
aj:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = bP + -1
	bQ = l & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+735)) = uint8(bQ)
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	cD = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cB
	cE = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cE
	Fn711(m, b+424, l1, b+288, b+272, b+256)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
G:
	at = int32(cH)
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, uint32(at+4)))
	I = *(*int32)(unsafe.Add(a, uint32(at)))
	av = b + 404
	aw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if aw == 0 {
		goto q
	}
	if av == 0 {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(I)))
	if bV == av {
		goto ak
	}
	J = 0
al:
	if J != 0 {
		bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+735)))
		L = J
		l = bW
		q = au
		goto r
	}
	Fn20(m, I, au)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	J = aw
	goto al
}
func Fn238(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, aK, aL, L, aM, aN, aO, aP, A, N, aQ, aR, aS, O, h, P int64
	var Q, R, S, aT, aU, B, aV, aW, T, aX, U, i, V, W, X, Y int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, Z, aa, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, ab, ac, bl, bm, bn, bo, bp int64
	var bq, br, j, bs, bt, ad, ae, bu, bv, g, af, ag, ah, bw, f, bx int64
	var by, bz, bA int64
	var bB, b, bC, r, k, bD, bE, bF, bG, bH, ai, o, C, bI, c, aj int32
	var bJ, ak, D, bK, bL, bM, bN, bO, bP, bQ, al, bR, am, p, E, bS int32
	var d, an, bT, ao, F, bU, bV, bW, bX, bY, bZ, b0, ap, b1, aq, ar int32
	var G, s, b2, b3, b4, b5, t, b6, b7, u, as, at, au, b8, b9, ca int32
	var cb, cc, cd, av, ce, aw, ax, H, v, cf, cg, ch, ci, w, cj, ck int32
	var x, ay, az, aA, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, aB int32
	var aC, aD, I, y, cw, cx, cy, l, z, aE, cz, cA, cB, cC, cD int32
	var q, J, cE, cF, cG, aF, aG, K, aH, cH, cI, cJ, aI, aJ, cK, cL float64
	var n float64
	_, _ = bD, bE
	e = 0
	bB = m.G0
	b = bB - 912
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aL
	Fn2612(m, b+768, b+560, 87784, 1217168)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+768))
	L = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if L != 1 {
		goto n
	}
	if base.F64_eq(q, float64(31)) != 0 {
		goto b
	}
	if base.F64_eq(q, float64(13)) != 0 {
		goto b
	}
	if base.F64_eq(q, float64(19)) != 0 {
		goto b
	}
	if base.F64_eq(q, float64(22)) != 0 {
		goto h
	}
i:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	Fn2612(m, b+896, b+544, 87784, 1217744)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = 72
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[3]))))
	I = aC * 12
	y = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	cw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	if uint32(cw) <= uint32(y) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4]))) = y + aD
	cx = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(y)>>4)))) = uint8(aB)
	l = y
p:
	z = cv + l
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l + 16
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	ad = 4646360217120931840
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ad
	Fn2574(m, l, aE, b+528)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bv
	Fn2575(m, l, 1, b+512)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 2
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	af = 4646360217120931840
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ah
	bw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bw
	Fn776(m, b+880, b+496, b+480, b+464, b+448)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = by
	Fn984(m, b+624, b+432, b+416, b+400, b+384)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	Fn2499(m, b+368)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	Fn2501(m, 42, 68104)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2501(m, 42, 68104)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2501(m, 42, 67560)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2501(m, 42, 67560)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 912
	return
j:
	av = b + 816
	ce = 4
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[3]))))
	H = aw * 12
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	cf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	if uint32(cf) <= uint32(v) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4]))) = v + ax
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	ch = 7
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(v)>>4)))) = uint8(ch)
	w = v
t:
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_convert_i32_u(w)
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	x = ck + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(ce)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(cj)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	ay = w + 16
	az = 2147483647
	if uint32(ay) < uint32(az) {
		goto u
	}
	aA = az
v:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aA
	bf = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	Fn2612(m, b+800, b+288, 328, 1217600)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bk
	Fn1148(m, b+768, b+272, b+256)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = -2251799813685248
	ab = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	bl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	Fn1718(m, b+784, b+240, b+224, b+208, 0, b+720)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if co == 0 {
		goto q
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	Fn1531(m, b+768, b+192, 98408, b+176, 1217672, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	cL = *(*float64)(unsafe.Add(a, uint32(b)+768))
	n = cL
	j = br
	goto c
w:
	if S == 0 {
		goto f
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	cd = Fn2487(m, b+304)
	a = m.M
	if cd == 0 {
		goto f
	}
	goto j
b:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	Fn2612(m, b+896, b+160, 87856, 1217240)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+896))
	B = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(B) != 7 {
		n = K
		j = B
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 2
	al = base.I32_trunc_sat_f64_u(K)
	if al != 0 {
		goto x
	}
	aH = float64(1)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aH
	if al != 0 {
		n = K
		j = B
		goto c
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aW
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	am = bR + l1
	cH = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cH
	T = int64(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	aX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	p = b + 752
	E = b + 144
	bS = m.G0
	d = bS - 48
	m.G0 = d
	an = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if an == 6 {
		goto z
	}
	if an != 33 {
		goto A
	}
	bT = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = *(*float64)(unsafe.Add(a, uint32(E)))
	F = ao + base.I32_trunc_sat_f64_u(cI)
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if bU == bT {
		goto B
	}
	bV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bV != 0 {
		goto C
	}
B:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = U
d:
	W = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(d))) = X
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = W
	Fn1221(m, p, d)
	a = m.M
k:
	m.G0 = d + 48
	Y = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(Y+-1) {
		goto D
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto l
	}
	goto g
h:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	Fn2612(m, b+896, b+352, 87856, 1217456)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	Fn2612(m, b+880, b+336, 98408, 1217528)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+880))
	A = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if base.I32_wrap_i64(A) != 7 {
		n = J
		j = A
		goto c
	}
	if base.I32_trunc_sat_f64_u(J) != 0 {
		n = J
		j = A
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bH + l1
	N = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[31]))))
	cE = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cE
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	aS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	o = b + 728
	C = b + 320
	bI = m.G0
	c = bI - 48
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aj == 6 {
		goto E
	}
	if aj != 33 {
		goto F
	}
	bJ = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	cF = *(*float64)(unsafe.Add(a, uint32(C)))
	D = ak + base.I32_trunc_sat_f64_u(cF)
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if bK == bJ {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if bL != 0 {
		goto H
	}
G:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = O
e:
	Q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	Fn1221(m, o, c)
	a = m.M
m:
	m.G0 = c + 48
	S = *(*int64)(unsafe.Add(a, uint32(b)+736))
	if 1 < uint64(S+-1) {
		goto w
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+728))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto j
	}
	goto f
n:
	r = base.I32_trunc_sat_f64_u(q)
	k = base.I32_wrap_i64(L)
	bD = base.B2i32(k != 1)
	if k != 1 {
		goto I
	}
	if r == 31 {
		goto b
	}
I:
	if k != 1 {
		goto J
	}
	if r == 13 {
		goto b
	}
J:
	bE = base.B2i32(k != 1)
	if k != 1 {
		goto K
	}
	if r == 19 {
		goto b
	}
K:
	if k != 1 {
		goto i
	}
	if r != 22 {
		goto i
	}
	goto h
E:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = *(*float64)(unsafe.Add(a, uint32(C)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+base.I32_trunc_sat_f64_u(cG))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[1]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(bP)>>4) & 1)
	goto m
F:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto m
H:
	bM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h = *(*int64)(unsafe.Add(a, uint32(ak+bM)))
	if h == 0 {
		P = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = P
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
		goto e
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto e
	}
	if h&4398046511104 != 0 {
		Fn2482(m, c+32, h)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
x:
	aH = float64(0)
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*float64)(unsafe.Add(a, uint32(E)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+base.I32_trunc_sat_f64_u(cJ))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[1]))))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(int32(uint32(bZ)>>4) & 1)
	goto k
A:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto k
C:
	bW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = *(*int64)(unsafe.Add(a, uint32(ao+bW)))
	if i == 0 {
		V = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = V
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = V
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		Fn2482(m, d+32, i)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
l:
	ap = b + 848
	b1 = 4
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[3]))))
	G = aq * 12
	s = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	if uint32(b2) <= uint32(s) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4]))) = s + ar
	b3 = *(*int32)(unsafe.Add(a, _consts[6]))
	b4 = 7
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(s)>>4)))) = uint8(b4)
	t = s
M:
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_convert_i32_u(t)
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	u = b7 + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(b1)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(b6)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	as = t + 16
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto N
	}
	au = at
O:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = au
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	Fn2612(m, b+832, b+112, 328, 1217312)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	Fn1148(m, b+768, b+96, b+80)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = -2251799813685248
	Z = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn1718(m, b+816, b+64, b+48, b+32, 0, b+744)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if cb == 0 {
		goto r
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	Fn1531(m, b+800, b+16, 87856, b, 1217384, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+800))
	n = cK
	j = bc
	goto c
D:
	if Y == 0 {
		goto g
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	b0 = Fn2487(m, b+128)
	a = m.M
	if b0 == 0 {
		goto g
	}
	goto l
L:
	b5 = Fn2503(m, ar, 7)
	a = m.M
	t = b5
	goto M
N:
	au = as
	goto O
s:
	ci = Fn2503(m, ax, 7)
	a = m.M
	w = ci
	goto t
u:
	aA = ay
	goto v
o:
	cy = Fn2503(m, aD, aB)
	a = m.M
	l = cy
	goto p
}
func Fn320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, O, ax, ay, P, i, Q, R, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, S, j, T, U, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, x, aX, aY, aZ, a0, a1, a2, a3, V, a4, a5, a6 int64
	var a7, y, a8, a9, ba, bb, bc, q, W, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, g, X, bq, br, bs, bt, bu, Y, Z, bv int64
	var bw, h, aa, ab, ac, bx, e, by, bz, bA, bB int64
	var bC, b, z, k, bD, bE, c, ad, A, bF, bG, bH, ae, bI, bJ, af int32
	var l, bK, bL, d, ag, B, bM, bN, bO, ah, bP, bQ, bR, C, D, E int32
	var bS, bT, n, r, ai, bU, bV, bW, s, aj, bX, bY, bZ, F, G, H int32
	var ak, al, am, an, I, t, b0, b1, b2, p, u, ao, b3, b4, ap, aq int32
	var ar, J, v, b5, b6, b7, o, w, as, b8, b9, ca, cb, cc int32
	var cd, ce, cf, K, cg, ch, at, au, ci, L, av, N, aw, cj, ck float64
	f = 0
	bC = m.G0
	b = bC - 896
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	O = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if O != 7 {
		goto m
	}
	cd = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cd) == 0 {
		goto b
	}
m:
	z = base.I32_wrap_i64(O)
	if z != 33 {
		goto n
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ay
	k = b + 784
	bD = 0
	bE = m.G0
	c = bE - 48
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	ce = *(*float64)(unsafe.Add(a, uint32(b+544)))
	A = ad + base.I32_trunc_sat_f64_u(ce)
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if bF == bD {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bG != 0 {
		goto p
	}
o:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
e:
	R = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = az
	ae = base.I32_wrap_i64(R)
	if ae == 33 {
		goto q
	}
	if ae != 6 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665034322607079424
g:
	m.G0 = c + 48
	aC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	bI = Fn2593(m, b+528, 7576, 6)
	a = m.M
	K = base.F64_convert_i32_s(bI)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = K
	if base.F64_eq(K, float64(0)) != 0 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	Fn2612(m, b+864, b+512, 31232, 1134224)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if af != 33 {
		goto t
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	l = b + 768
	bK = 0
	bL = m.G0
	d = bL - 48
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*float64)(unsafe.Add(a, uint32(b+496)))
	B = ag + base.I32_trunc_sat_f64_u(cg)
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if bM == bK {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bN != 0 {
		goto v
	}
u:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = S
f:
	U = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U
	aI = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aI
	ah = base.I32_wrap_i64(U)
	if ah == 33 {
		goto w
	}
	if ah != 6 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665034322607079424
h:
	m.G0 = d + 48
	aL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aM
	bP = Fn2593(m, b+480, 7560, 8)
	a = m.M
	au = base.F64_convert_i32_s(bP)
y:
	if base.F64_eq(au, float64(0)) != 0 {
		goto z
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	Fn317(m, b+832, l1, b+288)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bR == 0 {
		goto A
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	C = b + 272
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D < 6 {
		goto i
	}
	if D&2147483519 == 67 {
		goto i
	}
	ci = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ci) != 0) != 0 {
		E = C
		goto B
	}
i:
	E = b + 256
B:
	aT = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
c:
	m.G0 = b + 896
	return
b:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	al = 72
	am = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[3]))))
	I = am * 12
	t = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	if uint32(b0) <= uint32(t) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4]))) = t + an
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(t)>>4)))) = uint8(al)
	p = t
D:
	u = ak + p
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p + 16
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	Fn2575(m, p, ao, b+240)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(p)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	Fn1066(m, b+880, b+224, b+208, b+192, b+176)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bu
	ap = 72
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[3]))))
	J = aq * 12
	v = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	b5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	if uint32(b5) <= uint32(v) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4]))) = v + ar
	b6 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(b6+int32(uint32(v)>>4)))) = uint8(ap)
	o = v
F:
	w = ak + o
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = o + 16
	as = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	Y = 4646412993679065088
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Fn2574(m, o, as, b+160)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	Fn2575(m, o, 1, b+144)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 2
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	aa = 4646412993679065088
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(o)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	bx = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	Fn776(m, b+848, b+128, b+112, b+96, b+80)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	by = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	Fn984(m, b+608, b+64, b+48, b+32, b+16)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	Fn2499(m, b)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = base.F64_convert_i32_u(base.B2i32(2 < uint32(z&-5)) & base.B2i32(z&-129 != 67))
	goto s
p:
	bH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = *(*int64)(unsafe.Add(a, uint32(ad+bH)))
	if i == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = Q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		Fn2482(m, c+32, i)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
r:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665051914793123840
	goto g
q:
	aA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aB
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	cf = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cf))
	goto g
a:
	return
t:
	if af == 6 {
		goto G
	}
	at = float64(0)
H:
	au = at
	goto y
v:
	bO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = *(*int64)(unsafe.Add(a, uint32(ag+bO)))
	if j == 0 {
		T = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = T
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = T
		goto f
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
		goto f
	}
	if j&4398046511104 != 0 {
		Fn2482(m, d+32, j)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
x:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665051914793123840
	goto h
w:
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aK
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	ch = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ch))
	goto h
G:
	at = float64(1)
	goto H
d:
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a7
	Fn2612(m, b+880, b+416, 68240, 1134728)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = y
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	N = *(*float64)(unsafe.Add(a, uint32(n)+264))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(n)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = base.I64_extend_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = N
	aw = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if y != 1 {
		goto I
	}
	if s != 1 {
		goto b
	}
	if base.F64_ne(aw, N) != 0 {
		goto b
	}
j:
	cj = *(*float64)(unsafe.Add(a, uint32(n)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cj
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = q
	W = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	bd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bf
	Fn1682(m, b+800, b+368, b+352, b+336)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bZ == 0 {
		goto J
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	F = b + 320
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if G < 6 {
		goto k
	}
	if G&2147483519 == 67 {
		goto k
	}
	ck = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.B2i32(G != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ck) != 0) != 0 {
		H = F
		goto K
	}
k:
	H = b + 304
K:
	bk = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto c
A:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto c
z:
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	Fn2612(m, b+880, b+464, 68240, 1134656)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = x
	aX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aX
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	n = bT + l1
	L = *(*float64)(unsafe.Add(a, uint32(n)+2968))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2976)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = base.I64_extend_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = L
	av = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if x != 1 {
		goto L
	}
	if r != 1 {
		goto d
	}
	if base.F64_ne(av, L) != 0 {
		goto d
	}
l:
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bV == 0 {
		goto M
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto c
L:
	ai = base.I32_wrap_i64(x)
	if ai&-129 != 67 {
		goto N
	}
	if r&127 == 67 {
		goto O
	}
N:
	if ai != r {
		goto d
	}
	if base.I32_trunc_sat_f64_u(av) == base.I32_trunc_sat_f64_u(L) {
		goto l
	}
	goto d
O:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a1
	bU = Fn2594(m, b+448, b+432)
	a = m.M
	if bU == 0 {
		goto d
	}
	goto l
M:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto c
I:
	aj = base.I32_wrap_i64(y)
	if aj&-129 != 67 {
		goto P
	}
	if s&127 == 67 {
		goto Q
	}
P:
	if aj != s {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aw) == base.I32_trunc_sat_f64_u(N) {
		goto j
	}
	goto b
Q:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	bX = Fn2594(m, b+400, b+384)
	a = m.M
	if bX == 0 {
		goto b
	}
	goto j
J:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto c
C:
	b2 = Fn2503(m, an, al)
	a = m.M
	p = b2
	goto D
E:
	b7 = Fn2503(m, ar, ap)
	a = m.M
	o = b7
	goto F
}
func Fn367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var at, b, au, c, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, r, s, aI, t, u, v, aJ, aK, aL, aM, w, x, y, aN, z int32
	var A, B, aO, aP, aQ, aR, aS, C, D, E, aT, F, G, H, aU, aV int32
	var aW, I, aX, aY, aZ, a0, J, a1, a2, a3, a4, a5, a6, K, a7, a8 int64
	var a9, ba, L, bb, bc, bd, be, bf, bg, N, bh, bi, bj, bk, O, bl int64
	var bm, bn, bo, bp, bq, P, br, bs, bt, bu, Q, bv, bw, bx, by, bz int64
	var R, bA, bB, j, bC, bD, S, T, bE, bF, bG, bH, bI, bJ, bK, U int64
	var bL, bM, bN, bO, bP, V, W, X, bQ, bR, bS, bT, bU, bV, bW, Y int64
	var bX, bY, bZ, Z int64
	var b0, b1, aa, b2, b3, ab, b4, b5, ac, b6, b7, ad, ae, b8, d, af float64
	var k, ag, e, ah, l, ai, aj, f, ak, n, al, g, am, o, an, ao float64
	var h, ap, p, aq, i, ar, q, as float64
	at = m.G0
	b = at - 656
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	c = au + l1
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1712)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aW
	b0 = *(*float64)(unsafe.Add(a, uint32(c)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b0
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	b1 = *(*float64)(unsafe.Add(a, uint32(c)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b1
	if I != 1 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aY
c:
	aa = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1680)) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(c)+1672)) = base.F64_add(aa, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aa
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	Fn1685(m, b+592, b+464, b+448, b+432)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1712)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	b2 = *(*float64)(unsafe.Add(a, uint32(c)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b2
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	b3 = *(*float64)(unsafe.Add(a, uint32(c)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b3
	if K != 1 {
		goto d
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a8
e:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+592))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1680)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(c)+1672)) = base.F64_add(ab, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ab
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	bb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	Fn1685(m, b+592, b+400, b+384, b+368)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1712)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bg
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b4
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = N
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b5
	if N != 1 {
		goto f
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bi
g:
	ac = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1680)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(c)+1672)) = base.F64_add(ac, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ac
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	bl = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	Fn1685(m, b+592, b+336, b+320, b+304)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1712)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bq
	b6 = *(*float64)(unsafe.Add(a, uint32(c)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b6
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b7
	if P != 1 {
		goto h
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bs
i:
	ad = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1680)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(c)+1672)) = base.F64_add(ad, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ad
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	Fn1685(m, b+592, b+272, b+256, b+240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1696)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	ae = *(*float64)(unsafe.Add(a, uint32(c)+1688))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ae
	if R == 1 {
		d = ae
		goto j
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	Fn1001(m, b+592, b+224)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	d = b8
j:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
l:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if j == 1 {
		t = l5
		goto m
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	Fn1001(m, b+576, b+208)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	t = b + 576
m:
	e = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
o:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	aj = base.F64_convert_i32_s(v | s)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aj
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1696)) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(c)+1688)) = aj
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aK == 0 {
		goto p
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	T = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	Fn1139(m, b+640, b+192, b+176, -1595575382)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if bG == 1 {
		w = b + 640
		goto q
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bI
	Fn1001(m, b+576, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	w = b + 576
q:
	f = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
s:
	if j == 1 {
		z = l5
		goto t
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	Fn1001(m, b+528, b+144)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	z = b + 528
t:
	g = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
v:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_s(B | y)
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn1531(m, b+592, b+128, 88040, b+112, 1137104, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	Fn2612(m, b+592, b+96, 87824, 1137176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+592))
	V = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(l2))) = ao
	switch base.I32_wrap_i64(V) {
	case 0:
		goto w
	default:
	case 7:
		goto x
	}
y:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	X = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = X
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn1139(m, b+624, b+80, b+64, -1595575382)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bS == 1 {
		C = b + 624
		goto z
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bU
	Fn1001(m, b+576, b+48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	C = b + 576
z:
	h = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
B:
	if j == 1 {
		F = l5
		goto C
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	Fn1001(m, b+528, b+32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	F = b + 528
C:
	i = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
E:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(H | E)
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn1531(m, b+592, b+16, 88040, b, 1137248, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
F:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 656
	return
b:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	Fn989(m, b+608, b+480)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto c
	}
a:
	return
d:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
	Fn989(m, b+592, b+416)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto e
f:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	Fn989(m, b+592, b+352)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto g
h:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bu
	Fn989(m, b+592, b+288)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto i
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		r = 0
		goto G
	}
	af = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), af)), d)
	if base.F64_lt(k, float64(0)) != 0 {
		goto H
	}
	ag = k
I:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
G:
	s = r
	goto l
H:
	ag = base.F64_add(k, af)
	goto I
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		u = 0
		goto J
	}
	ah = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ah)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto K
	}
	ai = l
L:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ai))
J:
	v = u
	goto o
K:
	ai = base.F64_add(l, ah)
	goto L
p:
	Fn2501(m, 42, 67560)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		x = 0
		goto M
	}
	ak = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ak)), f)
	if base.F64_lt(n, float64(0)) != 0 {
		goto N
	}
	al = n
O:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(al))
M:
	y = x
	goto s
N:
	al = base.F64_add(n, ak)
	goto O
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		A = 0
		goto P
	}
	am = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), am)), g)
	if base.F64_lt(o, float64(0)) != 0 {
		goto Q
	}
	an = o
R:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
P:
	B = A
	goto v
Q:
	an = base.F64_add(o, am)
	goto R
x:
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto F
	}
	goto y
w:
	Fn2501(m, 42, 67560)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		D = 0
		goto S
	}
	ap = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ap)), h)
	if base.F64_lt(p, float64(0)) != 0 {
		goto T
	}
	aq = p
U:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
S:
	E = D
	goto B
T:
	aq = base.F64_add(p, ap)
	goto U
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		G = 0
		goto V
	}
	ar = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ar)), i)
	if base.F64_lt(q, float64(0)) != 0 {
		goto W
	}
	as = q
X:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(as))
V:
	H = G
	goto E
W:
	as = base.F64_add(q, ar)
	goto X
}
func Fn373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var e, A, B, aF, aG, k, aH, aI, C, aJ, aK, i, aL, aM, aN, aO int64
	var aP, aQ, q, aR, aS, aT, D, aU, aV, E, F, r, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, G, a5, a6, a7, a8, H, a9, ba, I, J, s int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, t, bm, bn, bo, K int64
	var bp, bq, L, N, br, bs, bt, bu, bv, bw, bx, O, P, f, by, Q int64
	var bz, b, bA, R, S, u, l, bB, bC, bD, bE, c, bF, n, T, U int32
	var bG, V, bH, W, X, bI, d, bJ, Y, bK, Z, aa, bL, bM, bN, ab int32
	var bO, ac, ad, bP, bQ, bR, ae, bS, af, ag, bT, bU, bV, ah, bW, ai int32
	var aj, bX, bY, bZ, ak, al, b0, am, an, ao, b1, ap, j, b2, b3, b4 int32
	var b5, aq, b6, b7, b8, b9, ca, ar, cb, cc, cd, ce, cf, cg, ch, as int32
	var ci, at, cj, au, av, ck, cl, cm, o, cn, co, cp, cq, cr int32
	var cs, v, ct, aw, cu, g, ax, w, ay, cv, h, az, x, aA, y, z float64
	var aB, cw, aC, aD, cx, aE, p, cy float64
	_, _ = b1, b2
	e = 0
	bz = m.G0
	b = bz - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	R = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	u = R * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(bB) <= uint32(l) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = l + S
	bC = *(*int32)(unsafe.Add(a, _consts[6]))
	bD = 37
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(l)>>4)))) = uint8(bD)
	c = l
q:
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bF+c))) = l1
	n = c + 32
	T = 0
r:
	U = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	V = bG + n
	*(*uint8)(unsafe.Add(a, uint32(V+-16))) = uint8(U)
	A = 0
	*(*int64)(unsafe.Add(a, uint32(V+-24))) = A
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	W = bH + n
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(W+-8))) = A
	X = T + 2
	if 4 != X {
		n = n + 32
		T = X
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bI+c)+4)) = 4
	d = bA + c
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cs
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto f
	}
	bJ = 0
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	if Y == bJ {
		goto f
	}
	if uint32(c) < uint32(Y) {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = int32(uint32(c) >> 5)
	aa = bK + Z&134217472 + Z&224
	aF = *(*int64)(unsafe.Add(a, uint32(aa)))
	aG = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if aF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aG^-1) == 0 {
		goto f
	}
s:
	bL = *(*int32)(unsafe.Add(a, _consts[11]))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(c)>>9)))) = uint8(bM)
f:
	v = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = v
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto g
	}
	bN = 0
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	if ab == bN {
		goto g
	}
	if uint32(c) < uint32(ab) {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, _consts[10]))
	ac = int32(uint32(c) >> 5)
	ad = bO + ac&134217472 + ac&224
	aH = *(*int64)(unsafe.Add(a, uint32(ad)))
	aI = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if aH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aI^-1) == 0 {
		goto g
	}
t:
	bP = *(*int32)(unsafe.Add(a, _consts[11]))
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bP+int32(uint32(c)>>9)))) = uint8(bQ)
g:
	ct = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ct
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto h
	}
	bR = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	if ae == bR {
		goto h
	}
	if uint32(c) < uint32(ae) {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, _consts[10]))
	af = int32(uint32(c) >> 5)
	ag = bS + af&134217472 + af&224
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)))
	aK = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aK^-1) == 0 {
		goto h
	}
u:
	bT = *(*int32)(unsafe.Add(a, _consts[11]))
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(c)>>9)))) = uint8(bU)
h:
	i = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	aw = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aw
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto i
	}
	bV = 0
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	if ah == bV {
		goto i
	}
	if uint32(c) < uint32(ah) {
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = int32(uint32(c) >> 5)
	aj = bW + ai&134217472 + ai&224
	aL = *(*int64)(unsafe.Add(a, uint32(aj)))
	aM = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	if aL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aM^-1) == 0 {
		goto i
	}
v:
	bX = *(*int32)(unsafe.Add(a, _consts[11]))
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(c)>>9)))) = uint8(bY)
i:
	if k == 1 {
		g = v
		goto w
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	Fn1001(m, b+368, b+320)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = cu
w:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
y:
	if al&1 != 0 {
		goto c
	}
	if k == 1 {
		h = v
		goto z
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	Fn1001(m, b+368, b+304)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+368))
	h = cv
z:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
B:
	if an&2 != 0 {
		goto c
	}
	ao = base.I32_trunc_sat_f64_u(aw)
	b1 = base.B2i32(i&4294967295 != 7)
	if i&4294967295 != 7 {
		goto C
	}
	if ao == 0 {
		goto c
	}
C:
	if i&4294967295 != 7 {
		goto D
	}
	if ao == 0 {
		goto d
	}
D:
	y = *(*float64)(unsafe.Add(a, uint32(l6)))
	ap = base.I32_trunc_sat_f64_u(y)
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	j = base.I32_wrap_i64(q)
	b2 = base.B2i32(j&-129 == 67)
m:
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	Fn2612(m, b+416, b+288, 87784, 1159568)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	D = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	if D != 1 {
		goto j
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_ne(z, float64(3))&base.F64_ne(z, float64(4)) != 0 {
		goto j
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	Fn2612(m, b+368, b+272, 87856, 1159640)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	Fn2612(m, b+384, b+256, 72688, 1159712)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	aB = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if r != 1 {
		goto E
	}
	if q != 1 {
		goto e
	}
	if base.F64_eq(aB, y) != 0 {
		goto c
	}
e:
	if base.F64_ne(z, float64(4)) != 0 {
		goto k
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	Fn2612(m, b+368, b+208, 4488, 1159784)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
F:
	G = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	if base.I32_wrap_i64(G) != 7 {
		goto G
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(cw) == 0 {
		goto k
	}
G:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	Fn2612(m, b+368, b+192, 87784, 1159856)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a8
	H = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	if H != 1 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ne(aC, float64(3))&base.F64_ne(aC, float64(4)) != 0 {
		goto b
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	Fn2612(m, b+368, b+176, 87856, 1159928)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	Fn2612(m, b+368, b+160, 72688, 1160000)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	bb = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	aD = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if s != 1 {
		goto H
	}
	if q != 1 {
		goto b
	}
	if base.F64_ne(aD, y) != 0 {
		goto b
	}
d:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 448
	return
p:
	bE = Fn2503(m, S, 37)
	a = m.M
	c = bE
	goto q
a:
	return
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		ak = 0
		goto I
	}
	ax = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ax)), g)
	if base.F64_lt(w, float64(0)) != 0 {
		goto J
	}
	ay = w
K:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
I:
	al = ak
	goto y
J:
	ay = base.F64_add(w, ax)
	goto K
c:
	cn = *(*int32)(unsafe.Add(a, _consts[33]))
	co = Fn2579(m, cn+694, c)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(co)
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	by = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	Fn22(m, b+368, cq, b+32, b+16, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto d
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		am = 0
		goto L
	}
	az = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), az)), h)
	if base.F64_lt(x, float64(0)) != 0 {
		goto M
	}
	aA = x
N:
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aA))
L:
	an = am
	goto B
M:
	aA = base.F64_add(x, az)
	goto N
l:
	bx = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bx
	O = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = O
	if base.I32_wrap_i64(O) != 7 {
		goto m
	}
	cy = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cy) != 0 {
		goto m
	}
	goto d
j:
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	Fn2612(m, b+368, b+48, 4488, 1160288)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	o = b + 416
	goto l
E:
	aq = base.I32_wrap_i64(r)
	if aq&-129 != 67 {
		goto O
	}
	if j&-129 == 67 {
		goto P
	}
O:
	if aq != j {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aB) != ap {
		goto e
	}
	goto c
P:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	b6 = Fn2594(m, b+240, b+224)
	a = m.M
	if b6 != 0 {
		goto c
	}
	goto e
k:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if cd != 7 {
		goto Q
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(cx) == 0 {
		goto j
	}
Q:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	Fn361(m, b+432, ce, b+96)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+432))
	t = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	if t != 7 {
		goto R
	}
	if base.I32_trunc_sat_f64_u(aE) == 0 {
		goto d
	}
R:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	Fn2612(m, b+368, b+80, 87784, 1160144)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bo
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	if K != 1 {
		goto S
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ne(p, float64(5))&base.F64_ne(p, float64(6))&base.F64_ne(p, float64(26))&base.F64_ne(p, float64(27)) == 0 {
		goto n
	}
S:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	Fn2612(m, b+368, b+64, 91752, 1160216)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	goto k
b:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	Fn2612(m, b+368, b+112, 4488, 1160072)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bj
	goto F
H:
	ar = base.I32_wrap_i64(s)
	if ar&-129 != 67 {
		goto T
	}
	if j&-129 == 67 {
		goto U
	}
T:
	if ar != j {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aD) != ap {
		goto b
	}
	goto d
U:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	cb = Fn2594(m, b+144, b+128)
	a = m.M
	if cb != 0 {
		goto d
	}
	goto b
n:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aE
	as = b + 432
	if uint32(base.I32_wrap_i64(t)) < 3 {
		o = as
		goto l
	}
	ci = 0
	at = *(*int32)(unsafe.Add(a, _consts[9]))
	if at == ci {
		goto o
	}
	if uint32(c) < uint32(at) {
		goto V
	}
	cj = *(*int32)(unsafe.Add(a, _consts[10]))
	au = int32(uint32(c) >> 5)
	av = cj + au&134217472 + au&224
	br = *(*int64)(unsafe.Add(a, uint32(av)))
	bs = *(*int64)(unsafe.Add(a, uint32(av)+16))
	if br&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bs^-1) == 0 {
		goto o
	}
V:
	ck = *(*int32)(unsafe.Add(a, _consts[11]))
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(c)>>9)))) = uint8(cl)
o:
	o = as
	goto l
	goto n
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, o, Q, R, v, w, S, T, U, V, W, X, x, Y, Z, aa int64
	var ab, ac, ad, f, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, y, z, au, A, av, aw, ax, ay, az, g, aA, p int64
	var B, aB, aC, q, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, k, aT, aU, aV, aW, aX, aY, C, aZ, a0 int64
	var a1, b, r, j, l, D, E, a2, a3, a4, a5, n, a6, a7, a8, a9 int32
	var ba, F, h, G, s, bb, bc, bd, H, be, bf, bg, bh, I, i, bi int32
	var bj, bk, J, bl, bm, bn, bo, bp, bq int32
	var br, c, K, L, bs, bt, bu, bv, bw, N, bx, t, u, O, P, e float64
	_ = a6
	d = 0
	a1 = m.G0
	b = a1 - 592
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	br = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = base.I32_trunc_sat_f64_u(br)
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if o != 7 {
		goto i
	}
	if r != 0 {
		goto i
	}
	e = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 592
	return
i:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	l = j + r
	D = j + l1
	E = base.I32_wrap_i64(o)
	c = float64(0)
p:
	if o != 72 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	L = base.F64_convert_i32_u(a2)
r:
	if base.F64_lt(c, L) == 0 {
		e = float64(1)
		goto b
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a6 = base.B2i32(n != 72)
	if n != 72 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(bs))))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(a7)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = c
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	Y = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if Y != x {
		goto v
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_lt(c, bt) != 0 {
		goto j
	}
	e = float64(1)
	goto b
w:
	S = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	a4 = Fn2606(m, b+368, b+352)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == -1 {
		goto s
	}
	e = float64(1)
	goto b
q:
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	Fn1690(m, b+576, b+384)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+576))
	v = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = K
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	if v != w {
		goto w
	}
	L = K
	goto r
a:
	return
t:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Fn1690(m, b+544, b+336)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto u
j:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = c
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(D)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ad
	bu = *(*float64)(unsafe.Add(a, uint32(D)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bu
	if n != 72 {
		goto x
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto k
	}
	h = base.I32_trunc_sat_f64_u(c)
y:
	if 2147483646 < uint32(h) {
		goto l
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto l
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = base.I32_trunc_sat_f64_u(bv)
	s = j + G
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bb) <= uint32(h) {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(bc) <= uint32(h) {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+bd+h<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
e:
	z = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	if base.I32_wrap_i64(z) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(G)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	Fn1583(m, b+496, b+192, h)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
A:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ax
f:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = c
	if E != 72 {
		goto B
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	i = base.I32_trunc_sat_f64_u(c)
C:
	if 2147483646 < uint32(i) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bi) <= uint32(i) {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(bj) <= uint32(i) {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+bk+i<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto D
	}
	t = base.F64_reinterpret_i64(g)
	q = 1
o:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = t
g:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	aT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	Fn1689(m, b+416, b+64, b+48, b+32, b+16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(C+-1) {
		goto E
	}
	u = float64(0)
	O = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(O, u)|base.F64_lt(O, u) == 1 {
		goto h
	}
	e = u
	goto b
v:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	a9 = Fn2606(m, b+320, b+304)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == -1 {
		goto j
	}
	e = float64(1)
	goto b
d:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	goto e
x:
	if n&-129 != 67 {
		goto F
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	Fn1086(m, b+576, b+256, b+240)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = an
	goto f
k:
	if base.F64_gt(c, float64(0)) != 0 {
		goto G
	}
	F = 0
H:
	h = F
	goto y
G:
	F = -1
	goto H
l:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn1683(m, b+512, b+224, b+208)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto f
z:
	if f&4398046511104 != 0 {
		H = b + 576
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
F:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	Fn1683(m, b+576, b+288, b+272)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = at
	goto f
B:
	if E&-129 != 67 {
		goto I
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	Fn1086(m, b+576, b+144, b+128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	goto g
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto J
	}
	I = 0
K:
	i = I
	goto C
J:
	I = -1
	goto K
n:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn1683(m, b+464, b+112, b+96)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto g
c:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(r)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	aB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	Fn1583(m, b+576, b+80, i)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+576))
	t = bx
	q = aC
	goto o
D:
	if g&4398046511104 == 0 {
		goto L
	}
	J = b + 576
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bw = *(*float64)(unsafe.Add(a, uint32(b)+576))
	N = bw
	p = aA
M:
	if base.I32_wrap_i64(p) != 0 {
		t = N
		q = p
		goto o
	}
	goto c
L:
	N = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	p = int64(uint64(g)>>43) & 255
	goto M
I:
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	Fn1683(m, b+576, b+176, b+160)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	goto g
h:
	c = base.F64_add(c, float64(1))
	goto p
E:
	P = float64(0)
	if C == 0 {
		e = P
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	bq = Fn2487(m, b)
	a = m.M
	if bq == 0 {
		e = P
		goto b
	}
	goto h
	goto h
}
func Fn635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, F, G, aw, ax, ay, az, aA, H, aB, aC, aD, aE, aF, aG, aH int64
	var I, aI, aJ, aK, aL, aM, J, aN, y, K, j, L, aO, aP, aQ, aR int64
	var aS, N, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var z, O, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, P, bh, bi, bj int64
	var bk, bl, bm, bn, Q, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var R int64
	var bz, b, bA, bB, bC, S, T, U, bD, V, bE, W, X, A, k, bF int32
	var bG, bH, bI, l, bJ, bK, n, Y, Z, aa, d, f, bL, ab, bM, bN int32
	var bO, o, bP, ac, bQ, ad, ae, B, p, bR, bS, bT, bU, q, bV, bW int32
	var r, af, ag, ah, e, bX, ai, bY, bZ, b0, b1, aj, ak, C, s, b2 int32
	var b3, b4, b5, g, b6, al, t, am, b7, b8, b9, ca, an, ao, ap, D int32
	var u, cb, cc, cd, ce, h, cf, aq, v, ar, cg, ch, ci, cj, ck, cl int32
	var cm, w, cn, x, as, co, cp, cq, cr, cs, ct, cu, cv int32
	var i, at, E, au, cw, cx, cy, cz, cA, cB, cC, av, cD float64
	c = 0
	bz = m.G0
	b = bz - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bA == 0 {
		goto e
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	G = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = G
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	Fn1139(m, b+656, b+464, b+448, -1554927784)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if ay == 1 {
		S = b + 656
		goto f
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	Fn1001(m, b+672, b+432)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	S = b + 672
f:
	i = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
h:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_s(U | 16384)
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	Fn1531(m, b+688, b+416, 32800, b+400, 1264256, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aF
	cw = *(*float64)(unsafe.Add(a, uint32(l3)))
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	V = b + 640
	bE = 2
	W = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[3]))))
	A = W * 12
	k = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	bF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(bF) <= uint32(k) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = k + X
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	bH = 7
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(k)>>4)))) = uint8(bH)
	l = k
j:
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_convert_i32_u(l)
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	n = bK + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(bE)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bJ)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	Y = l + 16
	Z = 2147483647
	if uint32(Y) < uint32(Z) {
		goto k
	}
	aa = Z
l:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aa
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+640))
	f = d + base.I32_trunc_sat_f64_u(cx)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cw
	cy = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cy
	aH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aH)
	bL = 2
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bL)
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if ab != 0 {
		goto m
	}
	bM = Fn2581(m, 100056)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(bM)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	aI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aK
	Fn1456(m, b+688, b+384, 1064096, b+368)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
n:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aM
	o = d + l1
	J = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2736)))
	cz = *(*float64)(unsafe.Add(a, uint32(o)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	aN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	Fn2612(m, b+688, b+352, 87960, 1264328)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	K = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = K
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l3))) = K
	if base.I32_wrap_i64(y) != 7 {
		goto c
	}
	cA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cA) != 0 {
		goto c
	}
	ac = b + 496
	bQ = 4
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[3]))))
	B = ad * 12
	p = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	bR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	if uint32(bR) <= uint32(p) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4]))) = p + ae
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	bT = 7
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(p)>>4)))) = uint8(bT)
	q = p
p:
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_convert_i32_u(q)
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	r = bW + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bQ)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bV)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	af = q + 16
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto q
	}
	ah = ag
r:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ah
	cB = *(*float64)(unsafe.Add(a, uint32(b)+496))
	e = d + base.I32_trunc_sat_f64_u(cB)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 117901063
	j = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = j
	bX = 4
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bX)
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if ai != 0 {
		goto s
	}
	bY = Fn2581(m, 89040)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(bY)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	Fn1456(m, b+672, b+96, 1058840, b+80)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
t:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l1)
	N = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = N
	cC = *(*float64)(unsafe.Add(a, uint32(o)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cC
	if N == 0 {
		goto u
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn1531(m, b+624, b+64, 87960, b+48, 1264400, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aY
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[3]))))
	C = aj * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	if uint32(b2) <= uint32(s) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4]))) = s + ak
	b3 = *(*int32)(unsafe.Add(a, _consts[6]))
	b4 = 72
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(s)>>4)))) = uint8(b4)
	g = s
w:
	b6 = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	t = al + g
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 4
	am = g + 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	base.MemoryFill(m, al+am, int32(0), int32(32))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	Fn2575(m, g, 0, b+32)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+g))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(g)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if b8 == 0 {
		goto x
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn1531(m, b+688, b+16, 89008, b, 1264472, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
b:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 704
	return
y:
	Fn2501(m, 42, 67560)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2501(m, 42, 67560)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2501(m, 42, 67560)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 67560)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		T = 0
		goto z
	}
	at = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), at)), i)
	if base.F64_lt(E, float64(0)) != 0 {
		goto A
	}
	au = E
B:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
z:
	U = T
	goto h
A:
	au = base.F64_add(E, at)
	goto B
i:
	bI = Fn2503(m, X, 7)
	a = m.M
	l = bI
	goto j
k:
	aa = Y
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ab)
	goto n
c:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	Fn2612(m, b+688, b+336, 89008, 1264544)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	O = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = O
	*(*int64)(unsafe.Add(a, uint32(l4))) = O
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = z
	av = *(*float64)(unsafe.Add(a, uint32(l4)))
	an = base.I32_wrap_i64(z)
	if an == 72 {
		goto C
	}
	if an != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(av) != 0 {
		goto d
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a8
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[3]))))
	D = ao * 12
	u = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	cb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	if uint32(cb) <= uint32(u) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4]))) = u + ap
	cc = *(*int32)(unsafe.Add(a, _consts[6]))
	cd = 72
	*(*uint8)(unsafe.Add(a, uint32(cc+int32(uint32(u)>>4)))) = uint8(cd)
	h = u
E:
	cf = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	v = aq + h
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	ar = h + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	base.MemoryFill(m, aq+ar, int32(0), int32(32))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ba
	Fn2575(m, h, 0, b+208)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+h))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(h)
	ch = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if ch == 0 {
		goto y
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	Fn1531(m, b+592, b+192, 89008, b+176, 1264616, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto b
o:
	bU = Fn2503(m, ae, 7)
	a = m.M
	q = bU
	goto p
q:
	ah = af
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ai)
	goto t
v:
	b5 = Fn2503(m, ak, 72)
	a = m.M
	g = b5
	goto w
d:
	br = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	Fn2612(m, b+560, b+160, 68512, 1475576)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	Fn1682(m, b+624, b+144, b+128, b+112)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
C:
	cj = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(av))+12))
	if cj == 0 {
		goto F
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	Fn2612(m, b+688, b+320, 68512, 1264688)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cD
	P = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	bh = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	Fn1682(m, b+608, b+304, b+288, b+272)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
D:
	ce = Fn2503(m, ap, 72)
	a = m.M
	h = ce
	goto E
F:
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	w = Fn2481(m, cm, 72)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	x = d + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + 16
	as = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	Fn2575(m, w, as, b+256)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(w)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	Fn1136(m, b+608, b+240, b+224)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, x, y, ac, ad, z, ae, af, ag, ah, ai, aj, ak, al, A, B int64
	var C, D, am, o, E, F, G, an, p, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, H, I, J, K, ay, q, L, N, O, az, r, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, P, Q, R, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5 int64
	var a6, b, a7, s, d, a8, a9, S, ba, bb, bc, bd, be, T, bf, bg int32
	var bh, bi, bj, bk, g, bl, e, U, bm, bn, bo, bp, bq, br, bs, V int32
	var W, t, l, bt, bu, bv, bw, f, X, bx, n, Y, Z, by, bz, u int32
	var v, w, bA int32
	var bB, aa, ab, h, i, j, k, bC, bD float64
	c = 0
	a6 = m.G0
	b = a6 - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	Fn636(m, b+688, l1, b+368)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(l1)
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	d = s + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3200)))
	bB = *(*float64)(unsafe.Add(a, uint32(d)+3192))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = y
	if y != 6 {
		goto k
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	Fn1507(m, b+544, b+272)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(z+-1) {
		goto l
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto d
	}
e:
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aG
	bC = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bC
	aH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	Fn2612(m, b+592, b+160, 88816, 1264112)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	g = Fn2481(m, bk, 72)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = s + g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g + 16
	U = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	Fn2575(m, g, U, b+144)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	Fn2575(m, g, 1, b+128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = -2234207627640831
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+440)) = base.F64_convert_i32_u(g)
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Q
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	aN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	Fn1138(m, b+624, b+112, b+96, b+80)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
m:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aR
n:
	Fn631(m, b+672, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bq == 0 {
		goto o
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	Fn1531(m, b+656, b+64, 87936, b+48, 1264184, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 2
	V = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[3]))))
	t = V * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if uint32(bt) <= uint32(l) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = l + W
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	bv = 72
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(l)>>4)))) = uint8(bv)
	f = l
q:
	X = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	n = bx + f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	Y = s + f
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = -2234207627640832
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn2575(m, f, Z, b+32)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(f)
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz == 0 {
		goto r
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	u = b + 16
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto f
	}
	if v&2147483519 == 67 {
		goto f
	}
	bD = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bD) != 0) != 0 {
		w = u
		goto s
	}
f:
	w = b
s:
	a2 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
t:
	m.G0 = b + 704
	return
a:
	return
k:
	au = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	Fn2612(m, b+576, b+352, 69336, 1475432)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	Fn2612(m, b+528, b+336, 88816, 1475504)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = -2190227162529792
	I = *(*int64)(unsafe.Add(a, uint32(b)+536))
	k = *(*float64)(unsafe.Add(a, uint32(b)+528))
	switch T + -1 {
	case 0:
		goto u
	default:
	case 3:
		goto v
	}
w:
	q = base.I64_extend_i32_u(T)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
g:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	L = I + -1
	if 3 < uint64(L) {
		goto b
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto x
	}
	N = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(N) {
		goto y
	}
	O = N
z:
	r = O
h:
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	aA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	Fn1718(m, b+640, b+320, b+304, b+288, 5, b+384)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto n
d:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	Fn2612(m, b+608, b+240, 69336, 1263968)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aj
	h = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	Fn2612(m, b+528, b+224, 88816, 1264040)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = -2190227162529792
	B = *(*int64)(unsafe.Add(a, uint32(b)+536))
	i = *(*float64)(unsafe.Add(a, uint32(b)+528))
	switch S + -1 {
	case 0:
		goto A
	default:
	case 3:
		goto B
	}
C:
	o = base.I64_extend_i32_u(S)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
i:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	E = B + -1
	if 3 < uint64(E) {
		goto c
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto D
	}
	F = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(F) {
		goto E
	}
	G = F
F:
	p = G
j:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	ao = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	Fn1718(m, b+624, b+208, b+192, b+176, 5, b+472)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto m
l:
	if z == 0 {
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	a8 = Fn2487(m, b+256)
	a = m.M
	if a8 == 0 {
		goto e
	}
	goto d
B:
	if base.F64_ge(h, float64(0)) == 0 {
		goto G
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto C
	}
G:
	am = Fn2603(m, h)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	o = am
	goto i
A:
	C = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(C) {
		goto H
	}
	D = C
I:
	o = D
	goto i
H:
	D = 9221120237041090560
	goto I
c:
	p = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto j
D:
	if base.F64_ge(i, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto c
	}
J:
	an = Fn2603(m, i)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	p = an
	goto j
E:
	G = 9221120237041090560
	goto F
v:
	if base.F64_ge(j, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto w
	}
K:
	ay = Fn2603(m, j)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	q = ay
	goto g
u:
	J = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(J) {
		goto L
	}
	K = J
M:
	q = K
	goto g
L:
	K = 9221120237041090560
	goto M
b:
	r = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto h
x:
	if base.F64_ge(k, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
N:
	az = Fn2603(m, k)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	r = az
	goto h
y:
	O = 9221120237041090560
	goto z
o:
	Fn2501(m, 42, 67560)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bw = Fn2503(m, W, 72)
	a = m.M
	f = bw
	goto q
r:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto t
}
func Fn782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var f, Y, Z, x, g, d, aa, ab, ac, ad, y, z, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, e, aA, aB, aC, aD, aE, aF, aG, aH, A, aI, aJ, k, B int64
	var aK, aL, aM, C, D, E, F, aN, aO, aP, aQ, G, aR, aS, H, I int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, J, K, a1, a2, a3, a4, l, L int64
	var N, a5, a6, a7, a8, a9, ba, bb, bc, c, bd, be, h, O, P, bf int64
	var bg, bh, bi int64
	var bj, b, bk, bl, Q, R, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, S, bB, bC, bD, n, o, p, bE, bF, bG, q int32
	var r, s, T, bH, bI, bJ, bK, t, u, v, bL int32
	var bM, bN, bO, U, i, bP, bQ, bR, bS, bT, V, W, w, X, bU, bV float64
	var bW, j, bX float64
	_ = bw
	f = 0
	bj = m.G0
	b = bj - 768
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	bk = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if bk != 7 {
		goto o
	}
	bM = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(bM) == 0 {
		goto p
	}
o:
	bl = *(*int32)(unsafe.Add(a, _consts[33]))
	Y = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	bN = *(*float64)(unsafe.Add(a, uint32(l7)))
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	bO = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*float64)(unsafe.Add(a, uint32(l6)))
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	Q = base.I32_wrap_i64(x)
	g = Y
	i = bN
	d = 0
g:
	if g != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_ne(i, U) != 0 {
		goto c
	}
h:
	if Z == 0 {
		goto r
	}
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = y
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = z
	ae = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae
	Fn1531(m, b+752, b+512, 103704, b+496, 1295432, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c = d
b:
	bd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	Fn2612(m, b+752, b+32, 87808, 1296008)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+752))
	h = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l7))) = j
	if base.I32_wrap_i64(h) != 7 {
		g = h
		i = j
		d = c
		goto g
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		g = h
		i = j
		d = c
		goto g
	}
p:
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bK == 0 {
		goto s
	}
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	t = b + 16
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto i
	}
	if u&2147483519 == 67 {
		goto i
	}
	bX = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bX) != 0) != 0 {
		v = t
		goto t
	}
i:
	v = b
t:
	bh = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
d:
	m.G0 = b + 768
	return
u:
	Fn2501(m, 42, 67560)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	Fn2612(m, b+752, b+480, 87784, 1295504)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if ai != 1 {
		goto v
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_eq(bP, float64(5)) != 0 {
		goto e
	}
v:
	aj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	Fn2612(m, b+752, b+464, 87784, 1295576)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if al != 1 {
		goto w
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_eq(bQ, float64(27)) != 0 {
		goto e
	}
w:
	am = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	Fn2612(m, b+752, b+448, 87784, 1295648)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if ao != 1 {
		goto x
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_eq(bR, float64(6)) != 0 {
		goto e
	}
x:
	ap = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	Fn2612(m, b+752, b+240, 87784, 1295792)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if ar != 1 {
		goto j
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_ne(bS, float64(22)) != 0 {
		goto j
	}
	as = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	Fn2612(m, b+736, b+224, 87936, 1295864)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if bu != 7 {
		c = d
		goto b
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(bT) != 0 {
		c = d
		goto b
	}
j:
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	Fn2612(m, b+720, b+208, 87840, 1295936)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if d == 6 {
		goto y
	}
	bw = Fn2579(m, bl+140, l2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
y:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	Fn782(m, b+624, b+192, l2, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(A+-1) {
		goto z
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+624))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto k
	}
	c = 6
	goto b
q:
	R = base.I32_wrap_i64(g)
	if R&-129 != 67 {
		goto A
	}
	if Q&-129 == 67 {
		goto B
	}
A:
	if R != Q {
		goto c
	}
	if base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(U) {
		goto h
	}
	goto c
B:
	aa = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ad
	bm = Fn2594(m, b+544, b+528)
	a = m.M
	if bm == 0 {
		goto c
	}
	goto h
r:
	Fn2501(m, 42, 67560)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	T = base.I32_wrap_i64(l)
	if T == 72 {
		goto C
	}
	if T == 0 {
		goto u
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = N
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	a7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	Fn1126(m, b+752, b+288, b+272, b+256)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c = d
	goto b
l:
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG == 0 {
		goto D
	}
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	q = b + 336
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto m
	}
	if r&2147483519 == 67 {
		goto m
	}
	bW = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bW) != 0) != 0 {
		s = q
		goto E
	}
m:
	s = b + 320
E:
	a3 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto d
F:
	Fn2501(m, 42, 67560)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bV = *(*float64)(unsafe.Add(a, uint32(l5)))
	aX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	Fn2578(m, base.I32_trunc_sat_f64_u(bV), 1, b+400)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a0
	goto l
k:
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD == 0 {
		goto H
	}
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	n = b + 64
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto n
	}
	if o&2147483519 == 67 {
		goto n
	}
	bU = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bU) != 0) != 0 {
		p = n
		goto I
	}
n:
	p = b + 48
I:
	aV = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto d
z:
	G = 6
	if A == 0 {
		c = G
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	bC = Fn2487(m, b+80)
	a = m.M
	if bC == 0 {
		c = G
		goto b
	}
	goto k
e:
	aI = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aJ
	Fn2612(m, b+752, b+432, 103704, 1295720)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+752))
	k = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = w
	if 1 < uint64(k+-1) {
		goto J
	}
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	X = float64(0)
	if base.F64_gt(w, X)|base.F64_lt(w, X) != 1 {
		l = B
		goto f
	}
	D = B
K:
	S = base.I32_wrap_i64(D)
	if S == 72 {
		goto G
	}
	if S == 0 {
		goto F
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = F
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	aP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	Fn1126(m, b+736, b+384, b+368, b+352)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto l
J:
	if k == 0 {
		aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		l = aK
		goto f
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	bA = Fn2487(m, b+416)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bA == 0 {
		l = C
		goto f
	}
	D = C
	goto K
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
C:
	a9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	Fn2578(m, base.I32_trunc_sat_f64_u(bO), 0, b+304)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bc
	c = d
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
}
func Fn797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var u, W, b, d, g, X, h, o, Y, v, w, x, Z, aa, ab, ac int32
	var ad, ae, af, y, i, ag, j, p, ah, z, A, B, ai, aj, C, ak int32
	var al, am, an, D, q, ao, r, k, ap, f, E, aq, ar, as, at, au int32
	var F, av, aw int32
	var c, ax, ay, az, aA, s, G, H, aB, aC, aD, aE, aF, aG, aH, aI int64
	var I, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, J, K, aU, aV int64
	var L, N, aW, aX, aY, aZ, O, P, a0, e, Q, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, t, R, l, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, S, T, bp, bq, br, bs, bt, bu, bv, bw int64
	var n, bx, by, bz, bA, U int64
	var bB, bC, bD, bE, bF, bG, bH, bI, V float64
	_ = al
	u = 0
	c = 0
	W = m.G0
	b = W - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(l3)))
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ax == 7 {
		goto e
	}
	g = u
f:
	if g == 0 {
		h = u
		goto g
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = X
g:
	if h == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[38])))
	if int32(uint32(o)>>16) != h {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	v = d + Y
	w = o & 65535
	x = w << 3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ay
	bC = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bC
h:
	s = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	G = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	H = s & 4294967295
	if H != 7 {
		goto i
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.I32_trunc_sat_f64_u(bD) == 0 {
		goto b
	}
i:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	Fn793(m, b+704, b, b+528, b+512, b+496, b+480)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = I
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aJ
	if I != 1 {
		goto j
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_eq(bE, float64(-1)) != 0 {
		goto b
	}
j:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	Fn1683(m, b+768, b+464, b+448)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aP
	Fn2612(m, b+784, b+432, 91808, 1286360)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l6))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	Fn2612(m, b+704, b+416, 103256, 1286432)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = J
	aU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	Fn2612(m, b+704, b+400, 91904, 1286504)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	Fn794(m, b+768, b+384)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = 0
	bF = *(*float64)(unsafe.Add(a, uint32(l3)))
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aW == 7 {
		goto k
	}
	i = y
l:
	if i == 0 {
		j = y
		goto m
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = ag
m:
	if j == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[39])))
	if int32(uint32(p)>>16) != j {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	z = d + ah
	A = p & 65535
	B = A << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aX
	bG = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bG
n:
	O = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O
	Fn2612(m, b+736, b+352, 87840, 1286648)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = d + l1
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a0
	bH = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bH
	ak = *(*int32)(unsafe.Add(a, _consts[33]))
	al = Fn2579(m, ak+136, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	Fn778(m, b+640, b+336, l1, b+320, b+304, b+288, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if H != 72 {
		goto o
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	q = Fn2481(m, D, 72)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = d + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	k = Fn2481(m, D, 72)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = d + k
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k + 16
	E = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	Fn2575(m, k, E, b+112)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = t
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(q)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(k)
	bf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bk = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn1234(m, b+640, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bm
p:
	au = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if au == 7 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4607182418800017408
r:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	bx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn1693(m, b+640, b+16, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto s
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
t:
	m.G0 = b + 816
	return
e:
	g = base.I32_trunc_sat_f64_u(bB)
	goto f
c:
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	Fn1525(m, b+704, b+544, 91784, 1286288)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto h
	}
a:
	return
k:
	i = base.I32_trunc_sat_f64_u(bF)
	goto l
d:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aZ
	Fn1525(m, b+704, b+368, 98544, 1286576)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto n
o:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	Fn2612(m, b+720, b+192, 112200, 1477520)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	T = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	bp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	Fn1689(m, b+640, b+176, b+160, b+144, b+128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bw
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	bI = *(*float64)(unsafe.Add(a, uint32(b)+752))
	F = base.I32_trunc_sat_f64_u(bI)
	if F != 0 {
		goto u
	}
	V = float64(0)
v:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = V
	if F == 0 {
		goto b
	}
	goto r
u:
	V = float64(1)
	goto v
s:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto t
}
func Fn819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, t, u, Z, aa, v, ab, ac, ad, ae, w, af, ag, x, y, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, f, at, au, av, aw int64
	var ax, z, n, ay, A, az, aA, B, C, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, h, D, a5, a6, a7, a8, a9, o, ba int64
	var bb, bc, bd, be, bf, bg, E int64
	var bh, b, p, F, G, q, i, bi, bj, bk, bl, d, bm, j, H, I int32
	var bn, J, bo, K, L, bp, k, bq, N, br, O, P, bs, bt, bu, Q int32
	var bv, R, S, bw, bx, by, r, s, l, bz, bA, bB, bC, bD, bE, T int32
	var g, bF, bG, bH, U, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, V int32
	var bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, W, e, X, b2, b3, Y, b4, b5, b6, b7, b8 float64
	c = 0
	bh = m.G0
	b = bh - 640
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[3]))))
	q = F * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	if uint32(bi) <= uint32(i) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))) = i + G
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	bk = 37
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(i)>>4)))) = uint8(bk)
	d = i
p:
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bm+d))) = l1
	j = d + 32
	H = 0
q:
	I = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	J = bn + j
	*(*uint8)(unsafe.Add(a, uint32(J+-16))) = uint8(I)
	t = 0
	*(*int64)(unsafe.Add(a, uint32(J+-24))) = t
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	K = bo + j
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(K+-8))) = t
	L = H + 2
	if 2 != L {
		j = j + 32
		H = L
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bp+d)+4)) = 2
	k = p + d
	b0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = b0
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto e
	}
	bq = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	if N == bq {
		goto e
	}
	if uint32(d) < uint32(N) {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, _consts[10]))
	O = int32(uint32(d) >> 5)
	P = br + O&134217472 + O&224
	Z = *(*int64)(unsafe.Add(a, uint32(P)))
	aa = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if Z&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aa^-1) == 0 {
		goto e
	}
r:
	bs = *(*int32)(unsafe.Add(a, _consts[11]))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(d)>>9)))) = uint8(bt)
e:
	b1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = b1
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto f
	}
	bu = 0
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	if Q == bu {
		goto f
	}
	if uint32(d) < uint32(Q) {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, _consts[10]))
	R = int32(uint32(d) >> 5)
	S = bv + R&134217472 + R&224
	ab = *(*int64)(unsafe.Add(a, uint32(S)))
	ac = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if ab&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ac^-1) == 0 {
		goto f
	}
s:
	bw = *(*int32)(unsafe.Add(a, _consts[11]))
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(bw+int32(uint32(d)>>9)))) = uint8(bx)
f:
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	Fn2612(m, b+624, b+448, 91784, 1152152)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	W = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = W
	r = base.I32_trunc_sat_f64_u(W)
	s = base.I32_wrap_i64(w)
	if s != 7 {
		goto t
	}
	if r == 0 {
		goto g
	}
t:
	l = p + r
	e = float64(0)
u:
	if s == 72 {
		goto v
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ag
	Fn1690(m, b+624, b+432)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+624))
	x = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = X
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	if x != y {
		goto w
	}
	if base.F64_lt(e, X) != 0 {
		goto j
	}
g:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	Fn2612(m, b+624, b+112, 72672, 1152872)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if a1 != 1 {
		goto x
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_eq(b6, float64(3)) != 0 {
		goto b
	}
x:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	Fn2612(m, b+560, b+96, 91928, 1152944)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a4
	h = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	if base.I32_wrap_i64(h) != 7 {
		goto y
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	V = base.I32_trunc_sat_f64_u(b7)
	if V == 0 {
		goto k
	}
	if h != 7 {
		goto c
	}
	if V != 0 {
		goto c
	}
z:
	Fn2501(m, 42, 68376)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bl = Fn2503(m, G, 37)
	a = m.M
	d = bl
	goto p
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = Y
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	Fn2612(m, b+624, b+272, 82144, 1152224)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b4
	aG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	Fn2612(m, b+624, b+256, 68448, 1152296)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aI
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = b5
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	Fn2612(m, b+512, b+240, 91808, 1152368)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn2612(m, b+496, b+224, 91904, 1152800)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	Fn794(m, b+480, b+208)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	Fn2439(m, b+624, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto u
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	ay = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ay
	if base.I32_wrap_i64(n) != 0 {
		B = n
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(r)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	Fn1583(m, b+544, b+288, g)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	B = aA
A:
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	C = B
	Y = b3
	goto l
h:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	goto d
i:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+632))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	C = ax
	Y = b2
	goto l
v:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(e, base.F64_convert_i32_u(bE)) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = e
	if base.F64_gt(e, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(e)
B:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bF) <= uint32(g) {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(bG) <= uint32(g) {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(p+bH+g<<3)))
	if f == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = e
	if s&-129 != 67 {
		goto D
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	Fn1086(m, b+624, b+352, b+336)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto i
w:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak
	bA = Fn2606(m, b+416, b+400)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != -1 {
		goto g
	}
	goto j
D:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	Fn1683(m, b+624, b+384, b+368)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto i
m:
	if base.F64_gt(e, float64(0)) != 0 {
		goto E
	}
	T = 0
F:
	g = T
	goto B
E:
	T = -1
	goto F
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	Fn1683(m, b+624, b+320, b+304)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto i
C:
	if f&4398046511104 != 0 {
		U = b + 624
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 640
	return
k:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	Fn2612(m, b+624, b+48, 92112, 1153520)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ba
	if o == 0 {
		goto b
	}
	if o != 7 {
		goto G
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		goto b
	}
G:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	Fn2612(m, b+528, b+32, 92112, 1153592)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn1701(m, b+624, b+16, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
c:
	bS = *(*int32)(unsafe.Add(a, _consts[33]))
	bT = Fn2579(m, bS+771, d)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(bT)
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	Fn1700(m, b+624, b+80, b+64)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto k
y:
	if h == 0 {
		goto z
	}
	goto c
	goto c
}
func Fn862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, R, S, g, T, U, V, W, X, Y, h, Z, aa, ab, ac, ad int64
	var ae, af, k, ag, ah, l, n, o, p, ai, aj, q, ak, r, al, am int64
	var s, t, an, ao, u, v, ap, aq, w, x, ar, as, y, z, at, au int64
	var A, c, av, aw, ax, ay, az, aA, B, aB, aC, C, aD, aE, D, E int64
	var aF, aG, aH, aI, aJ, aK, i, j, aL, aM, aN, aO, aP, aQ, F int64
	var aR, b, aS, aT, aU, aV, aW, aX, aY, aZ, G, a0, a1, a2, f, d int32
	var a3, a4, a5, H, a6, a7, a8, a9, I, ba, bb, bc, J, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var K, L, bq, N, O, P, Q, br float64
	_ = bf
	e = 0
	aR = m.G0
	b = aR - 768
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	R = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	Fn2612(m, b+736, b+496, 93304, 1342304)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	T = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = T
	if 1 < uint64(g+-1) {
		goto k
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+736))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto g
	}
d:
	h = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	Z = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Z
	if 1 < uint64(h+-1) {
		goto l
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+736))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto h
	}
e:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[33]))
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aX
c:
	k = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(k+-1) {
		goto m
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+752))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto i
	}
j:
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp == 0 {
		goto n
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
o:
	m.G0 = b + 768
	return
a:
	return
g:
	W = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	Fn2612(m, b+720, b+464, 72672, 1342376)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	Y = *(*int64)(unsafe.Add(a, uint32(b)+728))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.B2i32(Y == 1) & base.F64_eq(bq, float64(10)))
	goto d
k:
	if g == 0 {
		goto d
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = V
	aT = Fn2487(m, b+480)
	a = m.M
	if aT == 0 {
		goto d
	}
	goto g
h:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	Fn2612(m, b+704, b+432, 97008, 1342448)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = af
	goto e
l:
	if h == 0 {
		goto e
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ab
	aV = Fn2487(m, b+448)
	a = m.M
	if aV == 0 {
		goto e
	}
	goto h
i:
	l = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	Fn2612(m, b+656, b+400, 97008, 1342520)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	ai = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	Fn2612(m, b+656, b+384, 94288, 1342592)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = q
	ak = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ak
	f = base.I32_wrap_i64(q)
	if f|128 != 195 {
		goto b
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+736))
	d = aZ + base.I32_trunc_sat_f64_u(br)
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch a3 + -4 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
b:
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	Fn2612(m, b+656, b+48, 91768, 1342736)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn1682(m, b+656, b+32, b+16, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto c
m:
	if k == 0 {
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ah
	a0 = Fn2487(m, b+416)
	a = m.M
	if a0 == 0 {
		goto j
	}
	goto i
s:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	aB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	C = 4681417595616755712
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	bj = Fn2594(m, b+304, b+288)
	a = m.M
	if bj == 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	Fn2612(m, b+656, b+272, 88160, 1342664)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	Fn1699(m, b+512, b+256)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	bm = Fn2593(m, b+240, 88200, 10)
	a = m.M
	if bm != 0 {
		goto c
	}
	goto b
f:
	if G&1 != 0 {
		goto t
	}
	bf = Fn2579(m, aY+772, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	av = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	ax = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	Fn862(m, b+656, b+128, l2, b+112, b+96, b+80)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	Fn848(m, b+656, l2, b+64)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	G = 1
	goto c
u:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	at = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	A = 4682157017186435072
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	be = Fn2594(m, b+224, b+208)
	a = m.M
	if be == 0 {
		goto b
	}
	goto f
q:
	if f != 195 {
		goto v
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = bb
w:
	if J != 83 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	ar = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	y = 4681416496105127936
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	bd = Fn2594(m, b+368, b+352)
	a = m.M
	if bd != 0 {
		goto c
	}
	goto b
r:
	if f != 195 {
		goto x
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = a8
y:
	if I != 83 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	w = 4681415396593500160
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	ba = Fn2594(m, b+336, b+320)
	a = m.M
	if ba != 0 {
		goto c
	}
	goto b
p:
	if f != 195 {
		goto z
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = a4
A:
	switch H&65535 + -66 {
	case 0:
		goto u
	default:
		goto b
	case 6:
		goto B
	case 10:
		goto s
	}
z:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = a5
	goto A
B:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	al = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	s = 4681402202453966848
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	a6 = Fn2594(m, b+192, b+176)
	a = m.M
	if a6 != 0 {
		goto f
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	an = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	u = 4682156467430621184
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	a7 = Fn2594(m, b+160, b+144)
	a = m.M
	if a7 != 0 {
		goto f
	}
	goto b
x:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = a9
	goto y
v:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = bc
	goto w
n:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto o
}
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, o, Z, a2, a3, aa, p, ab, ac, a4, a5, a6, a7, d, a8, a9 int64
	var ba, bb, bc, ad, bd, be, bf, bg, bh, bi, f, ae, bj, bk, bl, F int64
	var bm, bn, af, bo, bp, bq, br, bs, bt, bu, ag, ah, ai, bv, bw, aj int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, ak, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, S, G, bQ, al, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, H, b0, b1, am, b2, b3, b4, b5, b6, b7, b8, an, q, b9, ca int64
	var cb, cc, cd, ce, ao, cf, cg, ch, ci, cj, ck, cl, ap, cm, cn, co int64
	var cp, cq, aq int64
	var cr, b, ar, r, cs, ct, c, as, T, cu, cv, cw, at, cx, au, U int32
	var cy, av, cz, aw, cA, ax, cB, cC, ay, cD, az, cE, I, cF, J, aA int32
	var cG, cH, aB, V, aC, cI, y, s, cJ, g, aD, aE, cK, K, cL, aF int32
	var z, t, cM, h, aG, aH, cN, L, aI, A, u, cO, i, aJ, aK, cP int32
	var N, cQ, B, v, cR, j, aL, aM, cS, O, aN, cT, C, w, cU, k int32
	var aO, aP, cV, P, Q, cW, e, cX, aQ, cY, D, x, cZ, l, aR, aS int32
	var c0, R, c1, c2, c3, c4, aT, W, c5, c6, aU, c7, aV, aW int32
	var c8, c9, da, n, db, dc, dd, de, df, aX, aY, X, dg, dh, di, dj float64
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, Y, dx, dy float64
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, aZ, a0, a1, dL float64
	E = 0
	cr = m.G0
	b = cr - 720
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	o = 195
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ar = base.I32_wrap_i64(Z)
	switch ar {
	case 0:
		goto r
	case 1:
		n = float64(2784)
		d = o
		goto a
	case 2:
		goto s
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 33:
		goto w
	case 67:
		goto l
	default:
	}
	if ar == 195 {
		goto l
	}
t:
	n = float64(7576)
	d = o
a:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a8
	cx = Fn2593(m, b+496, 240, 6)
	a = m.M
	if cx == 0 {
		goto x
	}
	db = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = 4
	U = base.I32_trunc_sat_f64_u(db) << (uint(au) % 32)
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = cy + base.I32_trunc_sat_f64_u(dc)
	cz = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[42]))) = cz
	if Z&4294967295 == 195 {
		goto y
	}
	aw = 5
z:
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[43]))) = aw
	*(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[44]))) = base.F64_convert_i32_u(av + 4)
b:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	m.G0 = b + 720
	return
l:
	n = float64(240)
	d = o
	goto a
w:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a3
	r = b + 704
	cs = 0
	ct = m.G0
	c = ct - 48
	m.G0 = c
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	c8 = *(*float64)(unsafe.Add(a, uint32(b+512)))
	T = as + base.I32_trunc_sat_f64_u(c8)
	cu = *(*int32)(unsafe.Add(a, uint32(T)))
	if cu == cs {
		goto A
	}
	cv = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if cv != 0 {
		goto B
	}
A:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aa
d:
	ac = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a4
	at = base.I32_wrap_i64(ac)
	if at == 33 {
		goto C
	}
	if at != 6 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665034322607079424
m:
	m.G0 = c + 48
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	da = *(*float64)(unsafe.Add(a, uint32(b)+704))
	n = da
	d = a7
	goto a
u:
	n = float64(64296)
	d = o
	goto a
v:
	n = float64(64280)
	d = o
	goto a
r:
	n = float64(2584)
	d = o
	goto a
s:
	n = float64(64264)
	d = o
	goto a
B:
	cw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	p = *(*int64)(unsafe.Add(a, uint32(as+cw)))
	if p == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ab
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab
		goto d
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
		goto d
	}
	if p&4398046511104 != 0 {
		Fn2482(m, c+32, p)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
D:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665051914793123840
	goto m
C:
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a6
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	c9 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(c9))
	goto m
x:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	cA = Fn2593(m, b+480, 2784, 6)
	a = m.M
	if cA == 0 {
		goto E
	}
	dd = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = base.I32_trunc_sat_f64_u(dd) << 4
	*(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[43]))) = 3
	de = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(ax)+uint32(_consts[44]))) = de
	goto b
y:
	aw = au
	goto z
E:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bc
	cB = Fn2593(m, b+464, 64264, 7)
	a = m.M
	if cB == 0 {
		goto F
	}
	df = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ad+-1) {
		goto G
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) != 1 {
		goto e
	}
	X = float64(1)
n:
	ay = base.I32_trunc_sat_f64_u(df) << 4
	*(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[43]))) = 2
	*(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[44]))) = X
	goto b
F:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	cD = Fn2593(m, b+432, 64312, 6)
	a = m.M
	if cD == 0 {
		goto H
	}
	dg = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	I = Fn2481(m, cE, 72)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	J = az + I
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I + 16
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = aA
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	Fn2575(m, I, aA, b+416)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(I)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	Fn1066(m, b+656, b+400, b+384, b+368, b+352)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto c
	}
	aB = 4
	V = base.I32_trunc_sat_f64_u(dg) << (uint(aB) % 32)
	dh = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aC = az + base.I32_trunc_sat_f64_u(dh)
	cI = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[42]))) = cI
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[43]))) = 11
	*(*float64)(unsafe.Add(a, uint32(V)+uint32(_consts[44]))) = base.F64_convert_i32_u(aC + aB)
	goto b
e:
	X = float64(0)
	goto n
G:
	if ad == 0 {
		goto e
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = be
	cC = Fn2487(m, b+448)
	a = m.M
	if cC == 0 {
		goto e
	}
	X = float64(1)
	goto n
H:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = F
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	y = b + 336
	s = b + 320
	cJ = m.G0
	g = cJ - 32
	m.G0 = g
	af = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if af != 1 {
		goto I
	}
	bo = *(*int64)(unsafe.Add(a, uint32(s)+8))
	di = *(*float64)(unsafe.Add(a, uint32(y)))
	dj = *(*float64)(unsafe.Add(a, uint32(s)))
	K = base.B2i32(bo == 1) & base.F64_eq(di, dj)
f:
	m.G0 = g + 32
	if K != 0 {
		goto J
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bu
	cL = Fn2593(m, b+304, 64296, 6)
	a = m.M
	if cL == 0 {
		goto K
	}
J:
	dm = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = base.I32_trunc_sat_f64_u(dm) << 4
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[43]))) = ag
	*(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[44]))) = ag
	goto b
c:
	return
K:
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	z = b + 288
	t = b + 272
	cM = m.G0
	h = cM - 32
	m.G0 = h
	aj = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if aj != 1 {
		goto L
	}
	bx = *(*int64)(unsafe.Add(a, uint32(t)+8))
	dn = *(*float64)(unsafe.Add(a, uint32(z)))
	do = *(*float64)(unsafe.Add(a, uint32(t)))
	L = base.B2i32(bx == 1) & base.F64_eq(dn, do)
g:
	m.G0 = h + 32
	if L == 0 {
		goto M
	}
	dr = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = base.I32_trunc_sat_f64_u(dr) << 4
	*(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[44]))) = 0
	goto b
I:
	aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aE = base.I32_wrap_i64(af)
	if aE&-129 != 67 {
		goto N
	}
	if aD&-129 == 67 {
		bp = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = bp
		bq = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = bq
		br = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(g))) = br
		bs = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = bs
		cK = Fn2594(m, g+16, g)
		a = m.M
		K = cK
		goto f
	}
N:
	if aE != aD {
		K = 0
		goto f
	}
	dk = *(*float64)(unsafe.Add(a, uint32(y)))
	dl = *(*float64)(unsafe.Add(a, uint32(s)))
	K = base.B2i32(base.I32_trunc_sat_f64_u(dk) == base.I32_trunc_sat_f64_u(dl))
	goto f
M:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	A = b + 256
	u = b + 240
	cO = m.G0
	i = cO - 32
	m.G0 = i
	ak = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if ak != 1 {
		goto O
	}
	bG = *(*int64)(unsafe.Add(a, uint32(u)+8))
	ds = *(*float64)(unsafe.Add(a, uint32(A)))
	dt = *(*float64)(unsafe.Add(a, uint32(u)))
	N = base.B2i32(bG == 1) & base.F64_eq(ds, dt)
h:
	m.G0 = i + 32
	if N == 0 {
		goto P
	}
	Y = float64(0)
	S = 1
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = S
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	B = b + 192
	v = b + 176
	cR = m.G0
	j = cR - 32
	m.G0 = j
	al = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if al != 1 {
		goto R
	}
	bR = *(*int64)(unsafe.Add(a, uint32(v)+8))
	dx = *(*float64)(unsafe.Add(a, uint32(B)))
	dy = *(*float64)(unsafe.Add(a, uint32(v)))
	O = base.B2i32(bR == 1) & base.F64_eq(dx, dy)
i:
	m.G0 = j + 32
	if O != 0 {
		goto S
	}
	dB = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = base.I32_trunc_sat_f64_u(dB) << 4
	*(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[43]))) = 6
	*(*float64)(unsafe.Add(a, uint32(aN)+uint32(_consts[44]))) = Y
	goto b
L:
	aG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aH = base.I32_wrap_i64(aj)
	if aH&-129 != 67 {
		goto T
	}
	if aG&-129 == 67 {
		by = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = by
		bz = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = bz
		bA = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(h))) = bA
		bB = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = bB
		cN = Fn2594(m, h+16, h)
		a = m.M
		L = cN
		goto g
	}
T:
	if aH != aG {
		L = 0
		goto g
	}
	dp = *(*float64)(unsafe.Add(a, uint32(z)))
	dq = *(*float64)(unsafe.Add(a, uint32(t)))
	L = base.B2i32(base.I32_trunc_sat_f64_u(dp) == base.I32_trunc_sat_f64_u(dq))
	goto g
P:
	bL = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	bM = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bO
	Fn1680(m, b+656, b+224, b+208)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto c
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	dw = *(*float64)(unsafe.Add(a, uint32(b)+656))
	Y = dw
	S = bP
	goto Q
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aK = base.I32_wrap_i64(ak)
	if aK&-129 != 67 {
		goto U
	}
	if aJ&-129 == 67 {
		bH = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = bH
		bI = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = bI
		bJ = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(i))) = bJ
		bK = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = bK
		cP = Fn2594(m, i+16, i)
		a = m.M
		N = cP
		goto h
	}
U:
	if aK != aJ {
		N = 0
		goto h
	}
	du = *(*float64)(unsafe.Add(a, uint32(A)))
	dv = *(*float64)(unsafe.Add(a, uint32(u)))
	N = base.B2i32(base.I32_trunc_sat_f64_u(du) == base.I32_trunc_sat_f64_u(dv))
	goto h
S:
	bW = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bZ
	Fn1680(m, b+672, b+160, b+144)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto c
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	C = b + 128
	w = b + 112
	cU = m.G0
	k = cU - 32
	m.G0 = k
	am = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if am != 1 {
		goto V
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	dC = *(*float64)(unsafe.Add(a, uint32(C)))
	dD = *(*float64)(unsafe.Add(a, uint32(w)))
	P = base.B2i32(b2 == 1) & base.F64_eq(dC, dD)
j:
	m.G0 = k + 32
	if P != 0 {
		goto W
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	Q = b + 528
	an = 0
	cW = m.G0
	e = cW - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(Q))) = an
	cX = *(*int32)(unsafe.Add(a, _consts[51]))
	dG = *(*float64)(unsafe.Add(a, uint32(b+96)))
	aQ = base.I32_trunc_sat_f64_u(dG)
	if uint32(cX) <= uint32(aQ) {
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, _consts[52]))
	q = *(*int64)(unsafe.Add(a, uint32(cY+aQ<<3)))
	if q == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(q) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = q
p:
	b9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = ca
o:
	m.G0 = e + 16
	cb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	D = b + 80
	x = b + 64
	cZ = m.G0
	l = cZ - 32
	m.G0 = l
	ao = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if ao != 1 {
		goto Y
	}
	cf = *(*int64)(unsafe.Add(a, uint32(x)+8))
	dH = *(*float64)(unsafe.Add(a, uint32(D)))
	dI = *(*float64)(unsafe.Add(a, uint32(x)))
	R = base.B2i32(cf == 1) & base.F64_eq(dH, dI)
k:
	m.G0 = l + 32
	if R != 0 {
		goto Z
	}
W:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
	c1 = Fn2631(m, b+48)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto c
	}
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ap
	aZ = base.F64_convert_i32_u(c1)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aZ
	cm = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	Fn1687(m, b+656, b+32, b+16, b)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto c
	}
	a1 = aZ
aa:
	dL = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = base.I32_trunc_sat_f64_u(dL) << 4
	*(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[43]))) = 8
	*(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[44]))) = a1
	goto b
R:
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aM = base.I32_wrap_i64(al)
	if aM&-129 != 67 {
		goto ab
	}
	if aL&-129 == 67 {
		bS = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = bS
		bT = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = bT
		bU = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(j))) = bU
		bV = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = bV
		cS = Fn2594(m, j+16, j)
		a = m.M
		O = cS
		goto i
	}
ab:
	if aM != aL {
		O = 0
		goto i
	}
	dz = *(*float64)(unsafe.Add(a, uint32(B)))
	dA = *(*float64)(unsafe.Add(a, uint32(v)))
	O = base.B2i32(base.I32_trunc_sat_f64_u(dz) == base.I32_trunc_sat_f64_u(dA))
	goto i
Z:
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	c4 = *(*int32)(unsafe.Add(a, _consts[53]))
	aT = c4 + base.I32_trunc_sat_f64_u(a0)<<2
	W = *(*int32)(unsafe.Add(a, uint32(aT)))
	if W < 1 {
		goto q
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[54]))
	if W == c5 {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[55]))
	aU = c6 + W<<2
	c7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = c7 + aV
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV
q:
	a1 = a0
	goto aa
V:
	aO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aP = base.I32_wrap_i64(am)
	if aP&-129 != 67 {
		goto ac
	}
	if aO&-129 == 67 {
		b3 = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = b3
		b4 = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = b4
		b5 = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(k))) = b5
		b6 = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = b6
		cV = Fn2594(m, k+16, k)
		a = m.M
		P = cV
		goto j
	}
ac:
	if aP != aO {
		P = 0
		goto j
	}
	dE = *(*float64)(unsafe.Add(a, uint32(C)))
	dF = *(*float64)(unsafe.Add(a, uint32(w)))
	P = base.B2i32(base.I32_trunc_sat_f64_u(dE) == base.I32_trunc_sat_f64_u(dF))
	goto j
X:
	if q&4398046511104 != 0 {
		Fn2482(m, e, q)
		a = m.M
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto p
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aS = base.I32_wrap_i64(ao)
	if aS&-129 != 67 {
		goto ad
	}
	if aR&-129 == 67 {
		cg = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = cg
		ch = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = ch
		ci = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(l))) = ci
		cj = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = cj
		c0 = Fn2594(m, l+16, l)
		a = m.M
		R = c0
		goto k
	}
ad:
	if aS != aR {
		R = 0
		goto k
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(D)))
	dK = *(*float64)(unsafe.Add(a, uint32(x)))
	R = base.B2i32(base.I32_trunc_sat_f64_u(dJ) == base.I32_trunc_sat_f64_u(dK))
	goto k
}
func Fn928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, i, X, Y, Z, aa, j, ab, ac, k, l, ad, ae, af, ag, c int64
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, n, o, az, aA, aB, aC, aD, aE, aF, aG, p, q, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, r, aX int64
	var aY, s, t, aZ, a0, u, a1, a2, d, v, w, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, x, y, bb, bc, z, A int64
	var bd, b, e, be, bf, B, C, bg, bh, bi, bj, bk, bl, bm, bn, D int32
	var bo, bp, E, F, bq, br, bs, bt, G, H, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, I, bF, J, bG, bH int32
	var K, L, N, O, bI, P, Q, f, g, R, S, T, U, V, W, bJ float64
	var bK float64
	_, _, _ = bi, bj, bD
	h = 0
	bd = m.G0
	b = bd - 752
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e = base.I32_wrap_i64(i)
	if e == 5 {
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aa
	Fn921(m, b+736, b+592, b+576)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(j+-1) {
		goto n
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+736))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto f
	}
h:
	P = *(*float64)(unsafe.Add(a, uint32(l5)))
	n = *(*int64)(unsafe.Add(a, _consts[46]))
	Q = *(*float64)(unsafe.Add(a, _consts[45]))
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if o != 1 {
		goto o
	}
	if n != 1 {
		goto c
	}
	if base.F64_ne(P, Q) != 0 {
		goto c
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
	g = float64(0)
j:
	R = *(*float64)(unsafe.Add(a, uint32(l5)))
	p = *(*int64)(unsafe.Add(a, _consts[46]))
	S = *(*float64)(unsafe.Add(a, _consts[45]))
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if q != 1 {
		goto p
	}
	if p != 1 {
		goto b
	}
	if base.F64_ne(R, S) != 0 {
		goto b
	}
k:
	if e != 1 {
		goto q
	}
	aL = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	Fn1121(m, b+736, b+416, b+400)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aQ
r:
	r = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(r+-1) {
		goto s
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+672))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto b
	}
l:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = s
	t = 4679056394396106752
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	Fn1684(m, b+640, b+368, b+352)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(u+-1) {
		goto t
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+640))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto b
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	v = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	w = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	Fn2439(m, b+736, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 752
	return
f:
	N = *(*float64)(unsafe.Add(a, uint32(l5)))
	k = *(*int64)(unsafe.Add(a, _consts[46]))
	O = *(*float64)(unsafe.Add(a, _consts[45]))
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if l != 1 {
		goto u
	}
	if k != 1 {
		goto d
	}
	if base.F64_ne(N, O) != 0 {
		goto d
	}
m:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	bi = 8
	ah = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	bj = 0
	ai = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn2439(m, b+736, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		goto e
	}
a:
	return
n:
	if j == 0 {
		goto h
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	bf = Fn2487(m, b+560)
	a = m.M
	if bf == 0 {
		goto h
	}
	goto f
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	Fn1685(m, b+736, b+64, b+48, b+32)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if e&-129 != 67 {
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn1121(m, b+736, b+16, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[62]))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+736))
	D = bn + base.I32_trunc_sat_f64_u(bI)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bp = bo | 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bp)
	goto e
u:
	B = base.I32_wrap_i64(k)
	C = base.I32_wrap_i64(l)
	if C&-129 != 67 {
		goto v
	}
	if B&-129 == 67 {
		goto w
	}
v:
	if C != B {
		goto d
	}
	if base.I32_trunc_sat_f64_u(N) == base.I32_trunc_sat_f64_u(O) {
		goto m
	}
	goto d
w:
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	bg = 0
	af = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	bh = Fn2594(m, b+176, b+160)
	a = m.M
	if bh == bg {
		goto d
	}
	goto m
b:
	bJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ba
	Fn914(m, b+688, b+320)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = 0
	*(*int64)(unsafe.Add(a, _consts[43])) = 6
	*(*float64)(unsafe.Add(a, _consts[44])) = g
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	I = bE + base.I32_trunc_sat_f64_u(bJ)
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, _consts[63])) = bF
	if i&4294967295 == 195 {
		goto x
	}
	J = 5
y:
	*(*int32)(unsafe.Add(a, _consts[64])) = J
	*(*float64)(unsafe.Add(a, _consts[65])) = base.F64_convert_i32_u(I + 4)
	x = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = y
	bb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = x
	Fn915(m, b+720, b+304, b+288)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, _consts[66]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(bK), int32(3))
	a = m.M
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	Fn916(m, b+704, b+272)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto e
c:
	aD = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	Fn1680(m, b+672, b+512, b+496)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+672))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bt != 0 {
		g = f
		goto j
	}
	if base.I32_trunc_sat_f64_u(f) == 0 {
		goto g
	}
	g = f
	goto j
o:
	E = base.I32_wrap_i64(n)
	F = base.I32_wrap_i64(o)
	if F&-129 != 67 {
		goto z
	}
	if E&-129 == 67 {
		goto A
	}
z:
	if F != E {
		goto c
	}
	if base.I32_trunc_sat_f64_u(P) == base.I32_trunc_sat_f64_u(Q) {
		goto i
	}
	goto c
A:
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	bq = 0
	aB = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	br = Fn2594(m, b+544, b+528)
	a = m.M
	if br == bq {
		goto c
	}
	goto i
p:
	G = base.I32_wrap_i64(p)
	H = base.I32_wrap_i64(q)
	if H&-129 != 67 {
		goto B
	}
	if G&-129 == 67 {
		goto C
	}
B:
	if H != G {
		goto b
	}
	if base.I32_trunc_sat_f64_u(R) == base.I32_trunc_sat_f64_u(S) {
		goto k
	}
	goto b
C:
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	bu = 0
	aJ = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	bv = Fn2594(m, b+480, b+464)
	a = m.M
	if bv == bu {
		goto b
	}
	goto k
q:
	aR = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	Fn1121(m, b+736, b+448, b+432)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aW
	goto r
s:
	if r == 0 {
		goto l
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aY
	by = Fn2487(m, b+384)
	a = m.M
	if by != 0 {
		goto b
	}
	goto l
t:
	if u == 0 {
		goto g
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a2
	bA = Fn2487(m, b+336)
	a = m.M
	if bA != 0 {
		goto b
	}
	goto g
x:
	J = 4
	goto y
}
func Fn1225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, B, u, f, ah, ai, aj, ak, C, D, al, am, E, F, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, G, aA, aB, aC, aD int64
	var v, aE, g, aF, aG, aH, aI, H, aJ, aK, aL, I, aM, aN, aO, J int64
	var aP, aQ, aR, aS, K, aT, aU, L, aV, aW, aX, aY int64
	var aZ, b, a0, w, a1, a2, a3, a4, N, O, a5, a6, a7, P, a8, a9 int32
	var Q, x, j, R, p, ba, S, T, r, bb, bc, bd, U, k, be, bf int32
	var bg, V, bh, bi, bj, W, bk, X, bl int32
	var bm, q, l, bn, bo, n, y, Y, Z, z, s, t, aa, o, ab, h float64
	var bp, ac, ad, bq, A, c, br, ae, af, ag, e, i float64
	_ = ba
	d = 0
	aZ = m.G0
	b = aZ - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 != 0 {
		goto p
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l3))) = B
p:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto i
	}
	if u != 7 {
		goto q
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto i
	}
q:
	w = base.I32_wrap_i64(u)
	if uint32(w+-1) < 2 {
		goto j
	}
	if w == 195 {
		goto j
	}
	if w != 67 {
		goto r
	}
j:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	Fn1365(m, b+384, b+352, b+336, b+320)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
s:
	C = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	Fn1122(m, b+496, b+304)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	q = float64(-1)
	l = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(l, float64(0)) != 0 {
		i = q
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 != 1 {
		goto t
	}
	bn = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = bn
u:
	y = float64(0)
	if base.F64_gt(n, y)|base.F64_lt(n, y) != 1 {
		s = y
		goto k
	}
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		z = n
		goto v
	}
	Y = float64(0)
	Z = base.F64_trunc(n)
	if base.F64_eq(Z, Y) != 0 {
		s = Y
		goto k
	}
	z = Z
v:
	if base.F64_eq(z, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		i = q
		goto d
	}
	s = z
k:
	if base.F64_eq(s, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto w
	}
	t = s
x:
	if base.F64_lt(t, float64(0)) == 0 {
		o = t
		goto l
	}
	aa = base.F64_add(l, t)
	if base.F64_lt(aa, float64(0)) == 0 {
		o = aa
		goto l
	}
	o = float64(0)
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if N == 72 {
		goto y
	}
	if base.F64_lt(o, l) == 0 {
		i = q
		goto d
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	O = base.I32_wrap_i64(E)
	h = o
z:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = h
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	Fn1123(m, b+496, b+272, b+256)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(bp, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = h
	if base.B2i32(N|128 == 195) == 0 {
		goto A
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	Fn1086(m, b+400, b+240, b+224)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
B:
	ac = *(*float64)(unsafe.Add(a, uint32(b)+400))
	G = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if G != 1 {
		goto C
	}
	if E != 1 {
		goto e
	}
	if base.F64_ne(ac, ab) != 0 {
		goto e
	}
	e = h
c:
	i = e
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 512
	return
y:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 72
	bq = *(*float64)(unsafe.Add(a, uint32(b)+464))
	Q = base.I32_trunc_sat_f64_u(bq)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(Q)
	if base.F64_lt(o, l) == 0 {
		i = q
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	j = x + Q
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = base.I32_trunc_sat_f64_u(A)
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = base.I32_wrap_i64(v)
	ba = base.B2i32(p&-129 == 67)
	c = o
D:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto m
	}
	r = base.I32_trunc_sat_f64_s(c)
E:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bb) <= uint32(r) {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bc) <= uint32(r) {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int64)(unsafe.Add(a, uint32(x+bd+r<<3)))
	if aE == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto n
	}
	k = base.I32_trunc_sat_f64_u(c)
F:
	if 2147483646 < uint32(k) {
		goto o
	}
	if base.F64_ne(c, base.F64_convert_i32_u(k)) != 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(be) <= uint32(k) {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bf) <= uint32(k) {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = *(*int64)(unsafe.Add(a, uint32(x+bg+k<<3)))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
h:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
H:
	af = *(*float64)(unsafe.Add(a, uint32(b)+416))
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if L != 1 {
		goto I
	}
	if v != 1 {
		goto a
	}
	if base.F64_ne(af, A) != 0 {
		goto a
	}
	e = c
	goto c
i:
	Fn2501(m, 42, 5200)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	goto s
b:
	return
t:
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	Fn989(m, b+496, b+288)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+496))
	n = bo
	goto u
w:
	t = float64(0)
	goto x
e:
	ad = base.F64_add(h, float64(1))
	if base.F64_lt(ad, l) != 0 {
		h = ad
		goto z
	}
	i = q
	goto d
A:
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	Fn1121(m, b+496, b+208, b+192)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	goto B
C:
	P = base.I32_wrap_i64(G)
	if P&-129 != 67 {
		goto J
	}
	if O&-129 == 67 {
		goto K
	}
J:
	if P != O {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ac) != base.I32_trunc_sat_f64_u(ab) {
		goto e
	}
	e = h
	goto c
K:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	a8 = Fn2594(m, b+176, b+160)
	a = m.M
	if a8 != 0 {
		e = h
		goto c
	}
	goto e
L:
	i = float64(-1)
	goto d
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto M
	}
	S = 2147483647
N:
	if base.F64_ne(c, c) != 0 {
		goto O
	}
	T = S
P:
	r = T
	goto E
M:
	S = -2147483648
	goto N
O:
	T = 0
	goto P
a:
	ag = base.F64_add(c, float64(1))
	if base.F64_lt(ag, l) != 0 {
		c = ag
		goto D
	}
	goto L
g:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	goto h
f:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	Fn1123(m, b+496, b+80, b+64)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(br, float64(0)) != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = c
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	Fn1121(m, b+368, b+48, b+32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+368))
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if J != 1 {
		goto Q
	}
	if v != 1 {
		goto a
	}
	if base.F64_ne(ae, A) != 0 {
		goto a
	}
	e = c
	goto c
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto R
	}
	U = 0
S:
	k = U
	goto F
R:
	U = -1
	goto S
o:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	Fn1121(m, b+416, b+144, b+128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	goto H
G:
	if g&4398046511104 != 0 {
		V = b + 496
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
Q:
	W = base.I32_wrap_i64(J)
	if W&-129 != 67 {
		goto T
	}
	if p&-129 == 67 {
		goto U
	}
T:
	if W != p {
		goto a
	}
	if base.I32_trunc_sat_f64_u(ae) != R {
		goto a
	}
	e = c
	goto c
U:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	bk = Fn2594(m, b+16, b)
	a = m.M
	if bk != 0 {
		e = c
		goto c
	}
	goto a
I:
	X = base.I32_wrap_i64(L)
	if X&-129 != 67 {
		goto V
	}
	if p&-129 == 67 {
		goto W
	}
V:
	if X != p {
		goto a
	}
	if base.I32_trunc_sat_f64_u(af) != R {
		goto a
	}
	e = c
	goto c
W:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	bl = Fn2594(m, b+112, b+96)
	a = m.M
	if bl != 0 {
		e = c
		goto c
	}
	goto a
	goto a
}
func Fn1273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a9, b, ba, X, bb, bc, bd, be, Y, bf, bg, i, Z, aa, bh, c int32
	var ab, ac, ad, bi, bj, s, d, n, E, F, j, ae, t, af, bk, bl int32
	var ag, ah, o, G, bm, ai, bn, aj, H, I, u, ak, al, am, v, J int32
	var w, bo, an, p, ao, ap, bp, aq, ar, bq, as, K, br, bs, at, L int32
	var au, av, q, aw, bt, bu, N, O, P, bv, ax, bw, k, bx, ay, by int32
	var bz, bA, x, Q, bB, bC, az, aA, aB, aC, aD, y, bD, R, S, bE int32
	var aE, aF, bF, z, aG, bG, aH, aI, bH, aJ, aK, T, U, bI, r, aL int32
	var aM, aN, aO, aP, bJ, bK, aQ, aR, bL, aS, aT, aU, bM, bN, aV, bO int32
	var bP, bQ, bR, bS, aW, aX int32
	var bT, bU, aY, bV, bW, bX, bY, bZ, b0, b1, V, aZ, b2, f, a0, A int64
	var b3, b4, b5, b6, a1, b7, b8, a2, b9, ca, a3, cb, cc, a4, cd, ce int64
	var cf, cg, ch, a5, a6, B int64
	var ci, cj, a7, C, ck, a8, g, cl, h, l, cm, W, D, e float64
	a9 = m.G0
	b = a9 - 256
	m.G0 = b
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	X = base.I32_wrap_i64(aY)
	if X == 7 {
		goto f
	}
	if X != 33 {
		goto q
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bX
	Fn1131(m, b+224, b+176)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+224))
	V = bY
	a7 = ci
r:
	if base.I32_wrap_i64(V) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = a7
s:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b2
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.I32_trunc_sat_f64_u(C)
	Z = 2147483647
	if uint32(i) < uint32(Z) {
		goto t
	}
	aa = Z
u:
	bh = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a0 = f & 4294967295
	ck = *(*float64)(unsafe.Add(a, uint32(b)+208))
	A = aZ
	a8 = ck
	ab = bh
v:
	g = float64(0)
	if A == 0 {
		e = g
		goto c
	}
	ac = base.I32_trunc_sat_f64_u(a8)
	if A != 7 {
		goto w
	}
	if ac == 0 {
		e = g
		goto c
	}
w:
	ad = base.I32_wrap_i64(A)
	if ad == 7 {
		goto x
	}
	if ad == 33 {
		e = g
		goto c
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	Fn1129(m, b+192, b+144)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
y:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bj != 7 {
		e = g
		goto c
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+192))
	s = base.I32_trunc_sat_f64_u(cl)
	if s == 0 {
		goto a
	}
	d = c + s
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if n != 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = E * 20
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = F + j
	if a0 != 5 {
		goto A
	}
	if F < 1 {
		goto a
	}
	t = j
B:
	af = c + t
	bk = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if bk != aa {
		goto C
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(af+18))))
	if bl&255 == 5 {
		k = t
		goto d
	}
C:
	ag = t + 20
	if ag < ae {
		t = ag
		goto B
	}
a:
	aV = c + s
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+5)))
	if a5 == 0 {
		goto D
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	B = a5
	D = base.F64_convert_i32_s(bO)
E:
	aW = base.I32_trunc_sat_f64_u(D)
	if base.B2i32(B != 7)|base.B2i32(aW != 0) != 1 {
		goto F
	}
	if aW == ac {
		e = g
		goto c
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = D
	aX = ab + 1
	if aX != 10000 {
		A = B
		a8 = D
		ab = aX
		goto v
	}
	e = g
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 256
	return
g:
	Fn1412(m, b+240, ba)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	goto s
f:
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Y = be + base.I32_trunc_sat_f64_u(cj)
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+5)))
	bf = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	V = b1
	a7 = base.F64_convert_i32_s(bf)
	goto r
q:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	Fn1129(m, b+240, b+160)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bd != 7 {
		goto g
	}
	goto f
b:
	return
t:
	aa = i
	goto u
x:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b6
	goto y
h:
	aM = aL & 65535
	if aM != 0 {
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = r * 20
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+aN+aO+16))))
	if aP&1 == 0 {
		aR = aP
		goto i
	}
	aS = aO + 8
	aT = aN
H:
	aU = *(*int32)(unsafe.Add(a, uint32(c+aS+aT)+4))
	if aU == 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(aU)
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	cd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	Fn1682(m, b+240, b+32, b+16, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	e = float64(1)
	goto c
e:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	r = U + -1
	aL = bI
	goto h
k:
	if T == 0 {
		goto a
	}
	U = T
	goto e
l:
	if base.F64_lt(l, float64(0)) != 0 {
		goto I
	}
	aJ = 2147483647
J:
	if base.F64_ne(l, l) != 0 {
		goto K
	}
	aK = aJ
L:
	T = aK
	goto k
z:
	if a0 != 5 {
		goto M
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if ay == 0 {
		goto a
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[67]))
	bA = *(*int32)(unsafe.Add(a, uint32(c+bz+n*24)+8))
	x = c + 17 + bA
	Q = by
N:
	bB = *(*int32)(unsafe.Add(a, uint32(x+-5)))
	if bB != i {
		goto O
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bC&255 == 5 {
		r = Q
		aL = n
		goto h
	}
O:
	az = Q + 1
	if ay != az {
		x = x + 12
		Q = az
		goto N
	}
	goto a
d:
	if k == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-bx), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto l
	}
	T = base.I32_trunc_sat_f64_s(l)
	goto k
A:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ah&8 != 0 {
		goto P
	}
	if F < 1 {
		goto a
	}
	o = j
Q:
	G = c + o
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if bm != l3 {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if ai == i {
		k = o
		goto d
	}
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(G+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b8
	bn = Fn2594(m, b+64, b+48)
	a = m.M
	if bn != 0 {
		k = o
		goto d
	}
R:
	aj = o + 20
	if aj < ae {
		o = aj
		goto Q
	}
	goto a
P:
	if ah&32 == 0 {
		goto S
	}
	H = c + j
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+19)))
	u = I & 31
	ak = int32(1) << (uint(I) % 32)
	if ak < 16 {
		v = 0
		goto m
	}
	if 15 < uint32(u) {
		goto T
	}
	h = base.F64_convert_i32_u(int32(5) << (uint(u) % 32))
U:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto n
	}
	v = base.I32_trunc_sat_f64_s(h)
m:
	J = int32(int64(H) + int64(int32(20)<<(uint(I)%32)))
	if v == 0 {
		goto V
	}
	base.MemoryFill(m, J, int32(0), v)
V:
	if E < 1 {
		goto W
	}
	w = 0
X:
	bo = *(*int32)(unsafe.Add(a, uint32(H+w*20)))
	an = bo
Y:
	p = an & int32(int64(int32(2)<<(uint(u)%32))+int64(int32(-1)))
	if ak < 32769 {
		goto Z
	}
	ao = 2
	ap = J + int32(uint32(p)>>(uint(ao)%32))*20 + p<<(uint(ao)%32)&12
	bp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bp != 0 {
		goto o
	}
	aq = w + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	K = aq
aa:
	if K != E {
		w = K
		goto X
	}
W:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bs = br & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bs)
S:
	at = c + j
	L = int32(*(*uint8)(unsafe.Add(a, uint32(at)+19)))
	au = int32(int64(at) + int64(int32(20)<<(uint(L)%32)))
	av = l3
ab:
	q = av & int32(int64(int32(2)<<(uint(L)%32))+int64(int32(-1)))
	if int32(1)<<(uint(L)%32) < 32769 {
		goto ac
	}
	aw = 2
	bt = *(*int32)(unsafe.Add(a, uint32(au+int32(uint32(q)>>(uint(aw)%32))*20+q<<(uint(aw)%32)&12)))
	N = bt
ad:
	if N == 0 {
		goto a
	}
	O = j + -20 + N*20
	P = c + O
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if bv != l3 {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ax == i {
		k = O
		goto d
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(P)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(ax)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	bw = Fn2594(m, b+96, b+80)
	a = m.M
	if bw != 0 {
		k = O
		goto d
	}
ae:
	av = q + 1
	goto ab
n:
	if base.F64_lt(h, float64(0)) != 0 {
		goto af
	}
	al = 2147483647
ag:
	if base.F64_ne(h, h) != 0 {
		goto ah
	}
	am = al
ai:
	v = am
	goto m
T:
	h = base.F64_convert_i32_s(int32(10) << (uint(u) % 32))
	goto U
af:
	al = -2147483648
	goto ag
ah:
	am = 0
	goto ai
aj:
	as = w + 1
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(as)
	K = as
	goto aa
o:
	an = p + 1
	goto Y
Z:
	ar = J + p>>3*20 + p<<1&14
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if bq == 0 {
		goto aj
	}
	goto o
ac:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(au+q>>3*20+q<<1&14))))
	N = bu
	goto ad
M:
	if n == 1 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[67]))
	aB = n * 24
	aC = aA + aB
	aD = c + aC
	y = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+6)))
	if 11 < uint32(y) {
		goto ak
	}
	if y == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	R = c + bD + 8
	S = 0
al:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if bE == l3 {
		goto am
	}
	aE = S + 1
	if y != aE {
		R = R + 12
		S = aE
		goto al
	}
	goto a
p:
	bG = *(*int32)(unsafe.Add(a, uint32(c+aG+aB)+8))
	aH = c + bG + z*12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == i {
		U = z
		goto e
	}
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(aH+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(aI)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	cb = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	bH = Fn2594(m, b+128, b+112)
	a = m.M
	if bH == 0 {
		goto a
	}
	U = z
	goto e
am:
	z = S + 1
	aG = aA
	goto p
ak:
	aF = Fn1585(m, aC, y, l3)
	a = m.M
	if aF == 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[67]))
	z = aF
	aG = bF
	goto p
I:
	aJ = -2147483648
	goto J
K:
	aK = 0
	goto L
j:
	cm = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_eq(cm, float64(0)) != 0 {
		e = float64(1)
		goto c
	}
	Fn2501(m, 42, 3320)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = r<<3 + r&-8 + 8
	aT = bL
	goto H
i:
	if aR&8 != 0 {
		e = g
		goto c
	}
	goto j
G:
	bJ = *(*int32)(unsafe.Add(a, _consts[67]))
	bK = *(*int32)(unsafe.Add(a, uint32(c+bJ+aM*24)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+bK+r*12+16))))
	if aQ&1 != 0 {
		goto an
	}
	aR = aQ
	goto i
D:
	bP = Fn1328(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP == s {
		W = float64(0)
		goto ao
	}
	bR = Fn1328(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	W = base.F64_convert_i32_u(bR)
ao:
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = W
	B = a6
	D = W
	goto E
}
func Fn1327(m *base.Module) int32 {
	b := m.M
	var ai, a, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA int32
	var c, d, e, f, g, h, i, aB, aC, j, k, l, n, aD, aE, o int64
	var p, q, r, aF, aG, s, t, u, v, aH, aI, w, x, y, z, aJ int64
	var aK, A, B, C, D, aL, aM, E, F, G, H, aN, aO, I, J, K int64
	var L, aP, aQ, N, O, P, Q, aR, aS, R, S, T, U, aT, aU, V int64
	var W, X, Y, aV, aW, Z, aa, ab, ac, aX, aY, ad, ae, af, ag, aZ int64
	var a0, ah, a1, a2, a3, a4, a5 int64
	ai = m.G0
	a = ai - 1184
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	aj = *(*int32)(unsafe.Add(b, _consts[68]))
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[68])) = 1
	d = 4678151496326447104
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = e
	Fn1129(m, a+1168, a+672)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = f
	g = 4676184470024355840
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = g
	h = 4678306527465963520
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = i
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aC
	Fn1516(m, a+1104, a+656, a+640, a+624, 10)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = 4676286724605739008
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = k
	l = 4678303228931080192
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = n
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aE
	Fn1516(m, a+1104, a+608, a+592, a+576, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = 4676288923628994560
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = p
	q = 4678295532349685760
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = q
	r = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = r
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aG
	Fn1516(m, a+1104, a+560, a+544, a+528, 10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = 4676291122652250112
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = t
	u = 4678304328442707968
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = v
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aI
	Fn1516(m, a+1104, a+512, a+496, a+480, 10)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = 4675433503582584832
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = x
	y = 4678307626977591296
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = z
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aK
	Fn1516(m, a+1104, a+464, a+448, a+432, 10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = 4675426906512818176
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = B
	C = 4678305427954335744
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = D
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aM
	Fn1516(m, a+1104, a+416, a+400, a+384, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = 4675418110419795968
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = F
	G = 4678299930396196864
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = H
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aO
	Fn1516(m, a+1104, a+368, a+352, a+336, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = 4676292222163877888
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = J
	K = 4678301029907824640
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = L
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aQ
	Fn1516(m, a+1104, a+320, a+304, a+288, 10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	N = 4675407115303518208
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = O
	P = 4678298830884569088
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = Q
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aS
	Fn1516(m, a+1104, a+272, a+256, a+240, 10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	R = 4676295520698761216
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = S
	T = 4678297731372941312
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = U
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aU
	Fn1516(m, a+1104, a+224, a+208, a+192, 10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	V = 4676298819233644544
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = W
	X = 4678296631861313536
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Y
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aW
	Fn1516(m, a+1104, a+176, a+160, a+144, 10)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Z = 4675441200163979264
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aa
	ab = 4678302129419452416
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ac
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aY
	Fn1516(m, a+1104, a+128, a+112, a+96, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ad = 4675455493815140352
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ae
	af = 4678321920628752384
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ag
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a0
	Fn1516(m, a+1104, a+80, a+64, a+48, 10)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = 4644477853214179328
	ay = Fn1328(m)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = base.F64_convert_i32_u(ay)
	ah = 7
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ah
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a))) = a5
	Fn1516(m, a+1104, a+32, a+16, a, 0)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = a + 1184
	return 57616
a:
	return 0
}
func Fn1335(m *base.Module) int32 {
	b := m.M
	var ao, a, e, ap, aq, c, ar, d, f, g, h, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, i int32
	var j, k, l, n, o, aH, p, q, r, s, aI, aJ, t, u, v, w int64
	var aK, aL, x, y, z, A, aM, aN, B, C, D, E, aO, aP, F, G int64
	var H, I, aQ, aR, J, K, L, N, aS, aT, O, P, Q, R, aU, aV int64
	var S, T, U, V, aW, aX, W, X, Y, Z, aY, aZ, aa, ab, ac, ad int64
	var a0, a1, ae, af, ag, ah, a2, a3, ai, aj, ak, al, a4, a5, am, an int64
	var a6, a7, a8, a9 int64
	ao = m.G0
	a = ao - 1136
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[69]))
	if e != 0 {
		i = e
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, _consts[0]))
	aq = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	c = Fn2481(m, aq, 7)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = ap + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474977759232
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[69])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(c)
	j = 4663626947723526144
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = j
	k = 4678839790605434880
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = o
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = k
	Fn1312(m, a+1072, a+656, a+640, a+624, 10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	p = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = q
	r = 4678847487186829312
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = s
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aJ
	Fn1312(m, a+1072, a+608, a+592, a+576, 10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = 4675406015791890432
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = u
	v = 4678843089140318208
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = w
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aL
	Fn1312(m, a+1072, a+560, a+544, a+528, 10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	x = 4675407115303518208
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = y
	z = 4678837591582179328
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = z
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = A
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aN
	Fn1312(m, a+1072, a+512, a+496, a+480, 10)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	B = 4675414811884912640
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = C
	D = 4678838691093807104
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = E
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aP
	Fn1312(m, a+1072, a+464, a+448, a+432, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = 4675418110419795968
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = F
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = G
	H = 4678840890117062656
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = H
	I = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = I
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aR
	Fn1312(m, a+1072, a+416, a+400, a+384, 10)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	J = 4675426906512818176
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = K
	L = 4678844188651945984
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = L
	N = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = N
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aT
	Fn1312(m, a+1072, a+368, a+352, a+336, 10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	O = 4675433503582584832
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = P
	Q = 4678846387675201536
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = R
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aV
	Fn1312(m, a+1072, a+320, a+304, a+288, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	S = 4675441200163979264
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = T
	U = 4678841989628690432
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = U
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = V
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aX
	Fn1312(m, a+1072, a+272, a+256, a+240, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	W = 4675455493815140352
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = X
	Y = 4678848586698457088
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Y
	Z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Z
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aZ
	Fn1312(m, a+1072, a+224, a+208, a+192, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aa = 4675458792350023680
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ab
	ac = 4678845288163573760
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ad
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a1
	Fn1312(m, a+1072, a+176, a+160, a+144, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ae = 4665016730421035008
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = af
	ag = 4678835392558923776
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ag
	ah = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ah
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a3
	Fn1312(m, a+1072, a+128, a+112, a+96, 10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ai = 4664867196839657472
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aj
	ak = 4678836492070551552
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ak
	al = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = al
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a5
	Fn1312(m, a+1072, a+80, a+64, a+48, 10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	am = 4675470886977929216
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = an
	*(*int64)(unsafe.Add(b, uint32(a))) = am
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = an
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a7
	a8 = *(*int64)(unsafe.Add(b, _consts[71]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a8
	a9 = *(*int64)(unsafe.Add(b, _consts[72]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a9
	Fn1312(m, a+1072, a+32, a+16, a, 2)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(b, _consts[69]))
	i = aG
b:
	m.G0 = a + 1136
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, C, D, aw, ax, E, ay, az, F, G, aA, aB, aC, aD, aE, aF int64
	var H, I, aG, aH, r, J, aI, K, L, aJ, aK, aL, aM, aN, g, aO int64
	var aP, h, N, O, aQ, aR, aS, P, i, Q, aT, aU, aV, aW, R, aX int64
	var aY, aZ, a0, n, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, S int64
	var bc, bd, T, U, be, bf, bg, bh, bi, bj int64
	var bk, b, V, W, s, o, bl, bm, bn, bo, j, bp, X, p, Y, bq int32
	var e, br, Z, aa, ab, ac, k, q, bs, ad, ae, bt, af, ag, bu, bv int32
	var bw, ah, bx, by, t, bz, bA, bB, u, bC, bD, ai, bE, bF, bG, bH int32
	var v, aj, bI, bJ, ak, bK, bL, w, x, y, f, al, bM, bN, am, bO int32
	var bP, bQ, bR, an, bS, bT, bU, c, ao, z, bV, bW, bX, bY, bZ, l int32
	var b0, b1, b2, b3, b4, b5, b6, A, ap, b7 int32
	var B, aq, b8, b9, ca, ar, cb, cc, as, at, cd, au, av, ce, cf float64
	_, _ = bT, bY
	d = 0
	bk = m.G0
	b = bk - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if C == d {
		goto p
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[3]))))
	s = V * 12
	o = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(bl) <= uint32(o) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = o + W
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	bn = 72
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(o)>>4)))) = uint8(bn)
	j = o
r:
	bp = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	p = X + j
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	Y = j + 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	base.MemoryFill(m, X+Y, int32(0), int32(32))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	e = Fn2481(m, bq, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if -1 < j {
		ab = j
		goto s
	}
	B = base.F64_convert_i32_u(j)
	if base.F64_lt(B, float64(0)) != 0 {
		goto t
	}
	Z = 2147483647
u:
	if base.F64_ne(B, B) != 0 {
		goto v
	}
	aa = Z
w:
	ab = aa
s:
	ac = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	q = k + e
	D = 0
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 11
	aq = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aq
	if e == ac {
		goto b
	}
	bs = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	if ad == bs {
		goto b
	}
	ae = int32(uint32(e) >> 4)
	if uint32(e) < uint32(ad) {
		goto x
	}
	bt = *(*int32)(unsafe.Add(a, _consts[10]))
	af = int32(uint32(e) >> 5)
	ag = bt + af&134217472 + af&224
	aw = *(*int64)(unsafe.Add(a, uint32(ag)))
	ax = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(ae))%64))&(ax^-1) == 0 {
		goto y
	}
x:
	bu = *(*int32)(unsafe.Add(a, _consts[11]))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(e)>>9)))) = uint8(bv)
y:
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bw+ae))))
	if ah == 11 {
		goto b
	}
	if ah == 246 {
		goto b
	}
	bx = 11
	by = *(*int32)(unsafe.Add(a, _consts[74]))
	t = int32(uint32(e) >> 13)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+t))))
	switch bz + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
b:
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if E == 0 {
		goto d
	}
	if E != 7 {
		goto B
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		goto d
	}
B:
	if C != 6 {
		goto C
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b9) == 57664 {
		goto e
	}
C:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	F = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	Fn1139(m, b+496, b+336, b+320, 132808088)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if v&-129 == 67 {
		goto e
	}
	if v < 6 {
		goto e
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aj = 0
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ca) != aj) == aj {
		goto e
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	Fn1148(m, b+464, b+304, b+288)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
e:
	H = 4674863956559396864
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	aG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	Fn1121(m, b+496, b+272, b+256)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if base.I32_wrap_i64(r) != 6 {
		goto D
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+496))
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	ak = 0
	L = J & 4294967295
	if L == 72 {
		w = ak
		goto E
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	Fn1512(m, b+432, b+240)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn2582(m, b+224)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+432))
	w = base.I32_trunc_sat_f64_u(cb)
E:
	x = k + w
	cc = *(*float64)(unsafe.Add(a, uint32(l0)))
	y = k + base.I32_trunc_sat_f64_u(cc)
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	f = ak
n:
	if L != 72 {
		goto F
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al <= f {
		goto g
	}
	if uint32(al) <= uint32(f) {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bM) <= uint32(f) {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = *(*int64)(unsafe.Add(a, uint32(k+bN+f<<3)))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
i:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	l = f + 1
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a0
	if base.I32_trunc_sat_f64_u(ar) != 63000 {
		goto H
	}
	if aN != 11 {
		goto I
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	Fn987(m, b+480, b+112, b+96, b+80)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	f = l
	goto n
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	*(*float64)(unsafe.Add(a, uint32(l0))) = aq
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(S+-1) {
		goto J
	}
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto k
	}
c:
	m.G0 = b + 512
	return
p:
	Fn2501(m, 42, 33656)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bo = Fn2503(m, W, 72)
	a = m.M
	j = bo
	goto r
a:
	return
t:
	Z = -2147483648
	goto u
v:
	aa = 0
	goto w
o:
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(e)>>4)))) = uint8(bx)
	goto b
A:
	if e&8191 != 0 {
		goto b
	}
	goto o
z:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[75]))
	u = bB + t*12
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if bC&8 == bA {
		ai = t
		goto K
	}
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ai = bD
K:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	bF = base.I32_rem_u_s(e-ai<<13, bE)
	if bF == 0 {
		goto o
	}
	goto b
D:
	Fn2501(m, 42, 33704)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2501(m, 42, 33744)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = R
	goto i
g:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if aS != 0 {
		goto L
	}
	if w == 0 {
		goto d
	}
L:
	bT = 0
	bU = m.G0
	c = bU - 16
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = *(*float64)(unsafe.Add(a, _consts[76]))
	z = ao + base.I32_trunc_sat_f64_u(cd)
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bV) < 5 {
		goto M
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 4 < uint32(bW) {
		goto N
	}
M:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(c))) = P
f:
	bY = 0
	aT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[77])) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[76])) = aU
	m.G0 = c + 16
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	Fn983(m, b+496, b+176)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto d
F:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	Fn1088(m, b+400, b+208)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bP) < 3 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bQ) <= 2 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = *(*int64)(unsafe.Add(a, uint32(k+bR)+16))
	if h == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(h) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
m:
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(O+-1) {
		goto P
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+352))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		l = f
		goto j
	}
	goto g
G:
	if g&4398046511104 != 0 {
		am = b + 496
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
l:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	goto m
O:
	if h&4398046511104 != 0 {
		an = b + 352
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto m
P:
	if O == 0 {
		l = f
		goto j
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	bS = Fn2487(m, b+192)
	a = m.M
	if bS == 0 {
		l = f
		goto j
	}
	goto g
N:
	bX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = *(*int64)(unsafe.Add(a, uint32(ao+bX)+32))
	if i == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
		*(*int64)(unsafe.Add(a, uint32(c))) = Q
		goto f
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = i
		goto f
	}
	if i&4398046511104 != 0 {
		Fn2482(m, c, i)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
H:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	Fn1682(m, b+496, b+160, b+144, b+128)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	f = l
	goto n
k:
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ce) == 57664 {
		goto c
	}
	T = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn1139(m, b+496, b+48, b+32, 132808088)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if A&-129 == 67 {
		goto c
	}
	if A < 6 {
		goto c
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ap = 0
	if base.B2i32(A != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cf) != ap) == ap {
		goto c
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn1148(m, b+464, b+16, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto c
J:
	if S == 0 {
		goto c
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	b5 = Fn2487(m, b+64)
	a = m.M
	if b5 == 0 {
		goto c
	}
	goto k
	goto k
}
func Fn1502(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, x, y, ap, aq, z, A, ar, as, B, at, au, av, aw, ax, ay int64
	var az, C, D, aA, aB, E, F, aC, aD, k, aE, aF, aG, G, H, aH int64
	var aI, I, J, aJ, aK, l, aL, aM, aN, K, L, aO, aP, N, O, aQ int64
	var aR, P, Q, aS, aT, R, S, aU, aV, n, aW, aX, aY, T, aZ, a0 int64
	var a1, a2, a3, a4, a5, U int64
	var a6, b, a7, a8, a9, ba, bb, bc, i, o, bd, be, bf, bg, bh, bi int32
	var bj, V, W, X, bk, Y, Z, aa, p, bl, bm, bn, q, r, bo, ab int32
	var e, j, s, t, u, ac, ad, bp, bq, v, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE int32
	var ae, af, bF, ag, d, c, bG, ah, ai, bH, aj, ak, f, g, bI, al float64
	var am, an, h, bJ, ao, bK float64
	w = 0
	a6 = m.G0
	b = a6 - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = w
	x = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	Fn1090(m, b+672, b+464, b+448)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ae = float64(0)
	af = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(af, ae) != 0 {
		c = ae
		goto m
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	A = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	Fn1139(m, b+656, b+432, b+416, 344506837)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	B = int64(*(*uint32)(unsafe.Add(a, uint32(b)+664)))
	if B != 1 {
		goto n
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = at
	bF = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = bF
g:
	if base.F64_gt(d, float64(4.294967295e+09)) != 0 {
		goto e
	}
	if base.F64_lt(d, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(base.F64_trunc(d), d) != 0 {
		goto e
	}
	c = d
m:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	bb = Fn1503(m, b+368)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	D = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = D
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(bb+i)+16)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	Fn1090(m, b+672, b+352, b+336)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(bG, float64(0)) != 0 {
		goto b
	}
	E = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	Fn1139(m, b+672, b+320, b+304, 378559351)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	aE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aE
	if 1 < uint64(k+-1) {
		goto o
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto b
	}
p:
	Fn2501(m, 42, 6464)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	Fn2501(m, 42, 6464)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if base.F64_ne(h, float64(0)) != 0 {
		goto q
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	bA = Fn1503(m, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = o & 7
	*(*uint8)(unsafe.Add(a, uint32(i+bA)+16)) = uint8(bC)
q:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 688
	return
r:
	Fn2501(m, 42, 6464)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2501(m, 42, 6464)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2501(m, 42, 6464)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 45, 3064)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	au = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	Fn989(m, b+672, b+400)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if B != 7 {
		d = ag
		goto g
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	Fn989(m, b+672, b+384)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = ag
	goto g
b:
	G = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	Fn1090(m, b+672, b+272, b+256)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(bH, float64(0)) != 0 {
		goto d
	}
	I = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	Fn1139(m, b+672, b+240, b+224, -2091850227)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	aL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aL
	if 1 < uint64(l+-1) {
		goto u
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto d
	}
	goto h
o:
	if k == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	bf = Fn2487(m, b+288)
	a = m.M
	if bf != 0 {
		goto p
	}
	goto b
d:
	K = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	Fn1090(m, b+672, b+192, b+176)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto i
	}
	X = base.I32_trunc_sat_f64_s(f)
v:
	N = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Fn1090(m, b+528, b+160, b+144)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aa = base.I32_trunc_sat_f64_s(g)
w:
	if aa|X != 0 {
		goto t
	}
	p = int32(uint32(o)>>3) & 1
	P = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn1090(m, b+672, b+128, b+112)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_ne(bI, float64(0)) != 0 {
		goto x
	}
	h = base.F64_convert_i32_u(p)
f:
	if base.F64_eq(af, float64(0)) != 0 {
		goto c
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(bJ)
	bo = *(*int32)(unsafe.Add(a, uint32(i+r)))
	ao = base.F64_convert_i32_u(bo)
	if base.F64_eq(c, ao) != 0 {
		goto c
	}
	if p == 0 {
		goto r
	}
	if base.F64_gt(c, ao) == 0 {
		goto y
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto k
	}
	e = base.I32_trunc_sat_f64_u(c)
z:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	s = j + r
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(t) <= uint32(e) {
		v = j
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(u) <= uint32(e) {
		v = j
		goto l
	}
	if uint32(t) < uint32(u) {
		goto A
	}
	ac = u
B:
	ad = (ac - e) << 3
	if ad == 0 {
		goto C
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	base.MemoryFill(m, j+bp+e<<3, int32(0), ad)
C:
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	v = bq
l:
	*(*int32)(unsafe.Add(a, uint32(v+r))) = e
	goto c
u:
	if l == 0 {
		goto d
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	bi = Fn2487(m, b+208)
	a = m.M
	if bi != 0 {
		goto h
	}
	goto d
i:
	if base.F64_lt(f, float64(0)) != 0 {
		goto D
	}
	V = 2147483647
E:
	if base.F64_ne(f, f) != 0 {
		goto F
	}
	W = V
G:
	X = W
	goto v
D:
	V = -2147483648
	goto E
F:
	W = 0
	goto G
j:
	if base.F64_lt(g, float64(0)) != 0 {
		goto H
	}
	Y = 2147483647
I:
	if base.F64_ne(g, g) != 0 {
		goto J
	}
	Z = Y
K:
	aa = Z
	goto w
H:
	Y = -2147483648
	goto I
J:
	Z = 0
	goto K
x:
	R = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn1139(m, b+672, b+96, b+80, 1217607948)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	aW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aW
	if 1 < uint64(n+-1) {
		goto L
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+656))
	am = float64(0)
	q = base.F64_gt(al, am) | base.F64_lt(al, am)
M:
	an = base.F64_convert_i32_s(q)
	if p != 0 {
		h = an
		goto f
	}
	if q&1 != 0 {
		goto s
	}
	h = an
	goto f
L:
	if base.B2i32(n == 0) != 0 {
		h = float64(0)
		goto f
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	bn = Fn2487(m, b+64)
	a = m.M
	q = bn
	goto M
y:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = c
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn1157(m, b+672, b+48, b+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(bK, c) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto N
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	bs = Fn1503(m, b+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = o & 7
	*(*uint8)(unsafe.Add(a, uint32(i+bs)+16)) = uint8(bu)
N:
	Fn2501(m, 42, 6504)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if base.F64_gt(c, float64(0)) != 0 {
		goto O
	}
	ab = 0
P:
	e = ab
	goto z
O:
	ab = -1
	goto P
A:
	ac = t
	goto B
}
func Fn1522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bH, b, bI, bJ, bK, c, v, K, an, i, L, ao, ap, aq, ar, as int32
	var N, O, n, at, au, av, aw, P, w, o, ax, ay, az, Q, R, aA int32
	var aB, aC, aD, aE, S, x, aF, aG, bL, aH, y, T, bM, aI, U, aJ int32
	var aK, p, aL, aM, g, d, e, z, bN, V, q, aN, aO, aP, aQ, A int32
	var aR, bO, bP, aS, aT, r, W, bQ, aU, bR, aV, aW, bS, aX, B, bT int32
	var X, Y, C, aY, aZ, bU, D, Z, E, bV, a0, s, a1, a2, bW, a3 int32
	var a4, bX, a5, aa, bY, bZ, a6, ab, a7, a8, t, a9, b0, b1, ac, ad int32
	var ae, b2, ba, b3, j, b4, bb, b5, b6, b7, F, af, b8, b9, bc, bd int32
	var be, bf, bg, G, ca, ag, ah, cb, bh, bi, cc, H, bj, cd, bk, bl int32
	var ce, bm, bn, ai, cf, cg, I, J, bo, ch, ci, cj, ck, cl, cm, cn int32
	var co, k, bp, bq, cp, br, bs, bt, cq, bu, bv, cr, bw, bx, cs, ct int32
	var cu, by, cv, cw, aj, cx, cy, cz, ak, cA, cB, bz, cC, cD, cE int32
	var cF, cG, cH, cI, h, bA, bB, cJ, cK, cL, cM, bC, bD, cN, cO, bE int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, al, cX, cY, bF int64
	var f, am, cZ, u, l, bG float64
	_ = cl
	bH = m.G0
	b = bH - 224
	m.G0 = b
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bI == 7 {
		goto p
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	Fn1129(m, b+208, b+160)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto f
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cI
p:
	bK = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = base.I32_wrap_i64(h)
	if v == 5 {
		g = bK
		goto g
	}
	K = base.I32_trunc_sat_f64_u(f)
	an = 2147483647
	if uint32(K) < uint32(an) {
		goto q
	}
	i = an
r:
	L = *(*int32)(unsafe.Add(a, uint32(c+K)))
	if v != 67 {
		goto s
	}
	ao = 1
	ap = L << (uint(ao) % 32)
	if ao <= ap {
		goto t
	}
	p = 374761393
e:
	aL = (int32(uint32(p)>>15) ^ p) * -2048144777
	aM = (int32(uint32(aL)>>13) ^ aL) * -1028477379
	g = int32(uint32(aM)>>16) ^ aM
g:
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(am)
	if d == 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = c + d
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if z != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = am
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	V = bN * 20
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = V + q
	if v != 5 {
		goto v
	}
	if V < 1 {
		goto a
	}
	aO = base.I32_trunc_sat_f64_u(f)
	aP = 2147483647
	if uint32(aO) < uint32(aP) {
		goto w
	}
	aQ = aP
x:
	A = q
y:
	aR = c + A
	bO = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if bO != aQ {
		goto z
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aR+18))))
	if bP&255 == 5 {
		j = A
		goto c
	}
z:
	aS = A + 20
	if aS < aN {
		A = aS
		goto y
	}
a:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	cf = Fn1514(m, b+16, b, g, 14)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto f
	}
	k = cf
h:
	bp = c + d
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bG = *(*float64)(unsafe.Add(a, uint32(l3)))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(bp)+6)))
	if cp != 0 {
		goto A
	}
	br = c + bq + k*20
	*(*uint8)(unsafe.Add(a, uint32(br)+17)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(br)+8)) = bG
B:
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	cq = 0
	bu = *(*int32)(unsafe.Add(a, _consts[9]))
	if bu == cq {
		goto b
	}
	bv = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bu) {
		goto C
	}
	cr = *(*int32)(unsafe.Add(a, _consts[10]))
	bw = int32(uint32(d) >> 5)
	bx = cr + bw&134217472 + bw&224
	cX = *(*int64)(unsafe.Add(a, uint32(bx)))
	cY = *(*int64)(unsafe.Add(a, uint32(bx)+16))
	if cX&(int64(1)<<(uint(base.I64_extend_i32_u(bv))%64))&(cY^-1) == 0 {
		goto D
	}
C:
	cs = *(*int32)(unsafe.Add(a, _consts[11]))
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(cs+int32(uint32(d)>>9)))) = uint8(ct)
D:
	cu = *(*int32)(unsafe.Add(a, _consts[6]))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cu+bv))))
	if by == 7 {
		goto b
	}
	if by == 246 {
		goto b
	}
	cv = 7
	cw = *(*int32)(unsafe.Add(a, _consts[74]))
	aj = int32(uint32(d) >> 13)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw+aj))))
	switch cx + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
b:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	m.G0 = b + 224
	return
f:
	return
q:
	i = K
	goto r
s:
	S = L + i
	if L < 4 {
		y = i
		T = 374761393
		goto G
	}
	x = i
	aF = 374761393
H:
	aG = x + 4
	bL = *(*int32)(unsafe.Add(a, uint32(c+4+x)))
	aH = base.I32_rotl(bL*-1028477379+aF, int32(17)) * 668265263
	if x+8 <= S {
		x = aG
		aF = aH
		goto H
	}
	y = aG
	T = aH
G:
	if S == y {
		U = T
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+y)+4))
	aI = -1
	U = base.I32_rotl(bM&int32(int64(aI<<(uint((S-y)<<3)%32))^int64(aI))*-1028477379+T, int32(17)) * 668265263
I:
	aJ = (int32(uint32(U)>>15) ^ U) * -2048144777
	aK = (int32(uint32(aJ)>>13) ^ aJ) * -1028477379
	g = int32(uint32(aK)>>16) ^ aK
	goto g
t:
	aq = ap + i
	ar = 0
	as = ar
	N = ar
	O = 374761393
	n = i + 2
J:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+n+2))))
	au = int32(int64(at&255<<(uint(N)%32)) | int64(as))
	av = N + 8
	if av != 32 {
		P = au
		w = av
		o = O
		goto K
	}
	aw = 0
	P = aw
	w = aw
	o = base.I32_rotl(au*-1028477379+O, int32(17)) * 668265263
K:
	ax = int32(uint32(at) >> 8)
	if ax == 0 {
		Q = P
		R = w
		goto L
	}
	ay = int32(int64(ax<<(uint(w)%32)) | int64(P))
	az = w + 8
	if az == 32 {
		goto M
	}
	Q = ay
	R = az
L:
	if aq <= n {
		goto N
	}
	aC = Q
	aD = R
	aE = o
O:
	as = aC
	N = aD
	O = aE
	n = n + 2
	goto J
N:
	if R == 0 {
		p = o
		goto e
	}
	p = base.I32_rotl(Q*-1028477379+o, int32(17)) * 668265263
	goto e
M:
	aA = base.I32_rotl(ay*-1028477379+o, int32(17)) * 668265263
	aB = 0
	if n < aq {
		aC = aB
		aD = aB
		aE = aA
		goto O
	}
	p = aA
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = am
	J = I + -1
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if bo == 0 {
		goto P
	}
	ch = *(*int32)(unsafe.Add(a, _consts[67]))
	ci = *(*int32)(unsafe.Add(a, uint32(c+ch+bo*24)+8))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c+ci+J*12+16))))
	if cj == 14 {
		k = J
		goto h
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cW
	Fn1504(m, b+208, b+32)
	a = m.M
P:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ck&16 == 0 {
		goto Q
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = cm + 1
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	co = 14
	*(*uint8)(unsafe.Add(a, uint32(c+cn+J*20)+16)) = uint8(co)
	k = J
	goto h
R:
	I = af + 1
	goto d
i:
	if ai != 0 {
		I = ai
		goto d
	}
	goto a
j:
	if base.F64_lt(l, float64(0)) != 0 {
		goto S
	}
	bm = 2147483647
T:
	if base.F64_ne(l, l) != 0 {
		goto U
	}
	bn = bm
V:
	ai = bn
	goto i
u:
	if v != 5 {
		goto W
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bb == 0 {
		goto a
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[67]))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+b6+z*24)+8))
	F = b7 + c + 17
	af = b5
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(F+-5)))
	if b8 != base.I32_trunc_sat_f64_u(f) {
		goto Y
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if b9&255 == 5 {
		goto R
	}
Y:
	bc = af + 1
	if bb != bc {
		F = F + 12
		af = bc
		goto X
	}
	goto a
c:
	if j == 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-b4), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ai = base.I32_trunc_sat_f64_s(l)
	goto i
v:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aT&8 != 0 {
		goto Z
	}
	if V < 1 {
		goto a
	}
	r = q
aa:
	W = c + r
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if bQ != g {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if aU == base.I32_trunc_sat_f64_u(f) {
		j = r
		goto c
	}
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(W+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(aU)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	bR = Fn2594(m, b+64, b+48)
	a = m.M
	if bR != 0 {
		j = r
		goto c
	}
ab:
	aV = r + 20
	if aV < aN {
		r = aV
		goto aa
	}
	goto a
w:
	aQ = aO
	goto x
Z:
	if aT&32 == 0 {
		goto ac
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	aW = b + 208
	bS = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = *(*float64)(unsafe.Add(a, uint32(b+112)))
	B = aX + base.I32_trunc_sat_f64_u(cZ)
	bT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	X = aX + bT
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+19)))
	C = Y & 31
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	aZ = int32(1) << (uint(Y) % 32)
	if aZ < 16 {
		D = bS
		goto k
	}
	if 15 < uint32(C) {
		goto ad
	}
	u = base.F64_convert_i32_u(int32(5) << (uint(C) % 32))
ae:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto l
	}
	D = base.I32_trunc_sat_f64_s(u)
k:
	Z = int32(int64(X) + int64(int32(20)<<(uint(Y)%32)))
	if D == 0 {
		goto af
	}
	base.MemoryFill(m, Z, int32(0), D)
af:
	if aY < 1 {
		goto ag
	}
	E = 0
ah:
	bV = *(*int32)(unsafe.Add(a, uint32(X+E*20)))
	a0 = bV
ai:
	s = a0 & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if aZ < 32769 {
		goto aj
	}
	a1 = 2
	a2 = Z + int32(uint32(s)>>(uint(a1)%32))*20 + s<<(uint(a1)%32)&12
	bW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if bW != 0 {
		goto m
	}
	a3 = E + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	aa = a3
ak:
	if aa != aY {
		E = aa
		goto ah
	}
ag:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = bC
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = bC
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	bZ = bY & 223
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(bZ)
ac:
	a6 = c + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+19)))
	a7 = int32(int64(a6) + int64(int32(20)<<(uint(ab)%32)))
	a8 = g
al:
	t = a8 & int32(int64(int32(2)<<(uint(ab)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ab)%32) < 32769 {
		goto am
	}
	a9 = 2
	b0 = *(*int32)(unsafe.Add(a, uint32(a7+int32(uint32(t)>>(uint(a9)%32))*20+t<<(uint(a9)%32)&12)))
	ac = b0
an:
	if ac == 0 {
		goto a
	}
	ad = q + -20 + ac*20
	ae = c + ad
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b2 != g {
		goto ao
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ba == base.I32_trunc_sat_f64_u(f) {
		j = ad
		goto c
	}
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(ba)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	cN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	b3 = Fn2594(m, b+96, b+80)
	a = m.M
	if b3 != 0 {
		j = ad
		goto c
	}
ao:
	a8 = t + 1
	goto al
l:
	bU = Fn2490(m, u)
	a = m.M
	D = bU
	goto k
ad:
	u = base.F64_convert_i32_s(int32(10) << (uint(C) % 32))
	goto ae
ap:
	a5 = E + 1
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(a5)
	aa = a5
	goto ak
m:
	a0 = s + 1
	goto ai
aj:
	a4 = Z + s>>3*20 + s<<1&14
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if bX == 0 {
		goto ap
	}
	goto m
am:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(a7+t>>3*20+t<<1&14))))
	ac = b1
	goto an
W:
	if z == 1 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[67]))
	be = z * 24
	bf = bd + be
	bg = c + bf
	G = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+6)))
	if 11 < uint32(G) {
		goto aq
	}
	if G == 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	ag = c + ca + 8
	ah = 0
ar:
	cb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cb == g {
		goto as
	}
	bh = ah + 1
	if G != bh {
		ag = ag + 12
		ah = bh
		goto ar
	}
	goto a
n:
	cd = *(*int32)(unsafe.Add(a, uint32(c+bj+be)+8))
	bk = c + cd + H*12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == base.I32_trunc_sat_f64_u(f) {
		I = H
		goto d
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(bk+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(bl)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	cP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cQ
	ce = Fn2594(m, b+144, b+128)
	a = m.M
	if ce == 0 {
		goto a
	}
	I = H
	goto d
as:
	H = ah + 1
	bj = bd
	goto n
aq:
	bi = Fn1585(m, bf, G, g)
	a = m.M
	if bi == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[67]))
	H = bi
	bj = cc
	goto n
S:
	bm = -2147483648
	goto T
U:
	bn = 0
	goto V
A:
	bs = c + bq
	bt = k << 3
	*(*float64)(unsafe.Add(a, uint32(bs+bt+k&-8+8))) = bG
	*(*uint8)(unsafe.Add(a, uint32(bs+k+bt&-64))) = uint8(al)
	goto B
o:
	cE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(d)>>4)))) = uint8(cv)
	goto b
F:
	if d&8191 != 0 {
		goto b
	}
	goto o
E:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[75]))
	ak = cz + aj*12
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	if cA&8 == cy {
		bz = aj
		goto at
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	bz = cB
at:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	cD = base.I32_rem_u_s(d-bz<<13, cC)
	if cD == 0 {
		goto o
	}
	goto b
	goto b
}
func Fn1594(m *base.Module, l0 int32) int32 {
	a := m.M
	var bQ, fl, b, d, aA, bR, W, bS, aB, fm, aC, A, fn, bT, bU, aD int32
	var aE, fo, aF, bV, aG, bW, aH, bX, aI, bY, X, aJ, aK, bZ, aL, b0 int32
	var aM, b1, aN, aO, b2, b3, e, b4, fp, c, b5, b6, b7, b8, fq, aP int32
	var aQ, b9, aR, ca, cb, cc, aS, aT, cd, ce, cf, cg, fr, fs, ch, aU int32
	var ft, ci, f, fu, cj, Y, aV, o, fv, fw, fx, fy, fz, fA, fB, B int32
	var ck, aW, fC, fD, cl, cm, fE, fF, fG, cn, co, cp, cq, cr, cs, fH int32
	var fI, aX, ct, cu, C, fJ, D, fK, aY, aZ, fL, cv, cw, cx, cy, cz int32
	var Z, cA, a0, aa, E, fM, fN, cB, fO, fP, fQ, cC, cD, cE, cF, fR int32
	var fS, cG, F, p, cH, fT, fU, fV, cI, cJ, cK, cL, fW, fX, cM, a1 int32
	var ab, fY, a2, fZ, a3, ac, a4, cN, cO, cP, f0, f1, cQ, a5, f2, cR int32
	var g, f3, cS, ad, a6, q, f4, f5, f6, f7, f8, f9, ga, G, cT, a7 int32
	var gb, gc, cU, cV, gd, ge, gf, cW, cX, cY, cZ, c0, gg, gh, c1, c2 int32
	var a8, a9, c3, c4, gi, gj, c5, ba, gk, c6, h, gl, c7, ae, bb, r int32
	var gm, gn, gp, gq, gr, gs, gt, H, c8, bc, gu, gv, c9, da, gw, gx int32
	var gy, db, dc, dd, de, gz, gA, df, I, bd, af, be, dg, dh, di, gB int32
	var gC, dj, bf, gD, dk, i, gE, dl, ag, bg, s, gF, gG, gH, gI, gJ int32
	var gK, gL, J, dm, bh, gM, gN, dn, do, gO, gP, gQ, dp, dq, dr, ds int32
	var dt, gR, gS, du, dv, bi, bj, dw, dx, gT, gU, dy, bk, gV, dz, j int32
	var gW, dA, ah, bl, t, gX, gY, gZ, g0, g1, g2, g3, K, dB, bm, g4 int32
	var g5, dC, dD, g6, g7, g8, dE, dF, dG, dH, g9, ha, dI, k, dJ, dK int32
	var bn, bo, dL, dM, dN, dO, dP, dQ, dR, bp, ai, aj, hb, bq, hc, hd int32
	var dS, br, he, dT, l, hf, dU, ak, bs, u, hg, hh, hi, hj, hk, hl int32
	var hm, L, dV, bt, hn, ho, dW, dX, hp, hq, hr, dY, dZ, d0, d1, hs int32
	var ht, d2, al, d3, d4, v, d5, d6, bu, bv, d7, d8, d9, ea, eb, ec int32
	var ed, bw, am, an, hu, bx, hv, hw, ee, by, hx, ef, n, hy, eg, ao int32
	var bz, w, hz, hA, hB, hC, hD, hE, hF, N, eh, bA, hG, hH, ei, ej int32
	var hI, hJ, hK, ek, el, em, en, hL, hM, eo, ap, ep, eq, aq, ar, er int32
	var es, et, bB, hN, bC, bD, eu, x, bE, ev, hO, ew, O, ex, ey, ez int32
	var eA, eB, eC, eD, hP, eE, eF, bF, eG, eH, eI, eJ, eK, bG, hQ, as int32
	var at, eL, au, y, eM, bH, bI, eN, eO, eP, hR, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, av, eY, bJ, eZ int32
	var P, e0, hS, hT, hU, hV, hW, hX, bK, Q, e1, e2, bL, R, e3, e4 float64
	var e5, bM, S, e6, e7, bN, T, e8, e9, aw, bO, U, fa, fb, ax, z float64
	var bP, V, fc, fd, ay, az, hY, hZ float64
	var fe, ff, fg, fh, fi, fj, fk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fp, fr, fE, fF, fH, fK, fL, fP, fR, fT, fW, f0, gd, ge, gg, gi
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gw, gx, gz, gB, gO, gP, gR, gT, g6, g7, g9, hc, hp, hq, hs, hv
	_, _, _, _, _ = hI, hJ, hL, hN, hQ
	bQ = 0
	fl = m.G0
	b = fl - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[79])) = bQ
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 < 1 {
		aF = bQ
		goto k
	}
	aA = d + 19316
	if l0 == 1 {
		bU = 0
		goto E
	}
	bR = 0
	W = bR
	bS = bR
l:
	aB = W + 1
	fm = int32(*(*int8)(unsafe.Add(a, uint32(aA+W))))
	if fm < 0 {
		W = aB
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = aB
	aC = aB
F:
	A = aC + 1
	fn = int32(*(*int8)(unsafe.Add(a, uint32(aA+aC))))
	if fn < 0 {
		aC = A
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = A
	bT = bS + 2
	if bT != l0&2147483646 {
		W = A
		bS = bT
		goto l
	}
	if l0&1 == 0 {
		aF = A
		goto k
	}
	bU = A
E:
	aD = bU
G:
	aE = aD + 1
	fo = int32(*(*int8)(unsafe.Add(a, uint32(aA+aD))))
	if fo < 0 {
		aD = aE
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = aE
	aF = aE
k:
	bV = 0
	aG = bV
	bW = bV
	aH = aF + d + 19316
H:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	aI = int32(int64(bX&127<<(uint(aG)%32)) | int64(bW))
	if bX < 0 {
		aG = aG + 7
		bW = aI
		aH = aH + 1
		goto H
	}
	bY = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aI
	X = d + 19428
	aJ = aI
	aK = bY
	bZ = bY
I:
	aL = aJ + 1
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(X+aJ))))
	aM = int32(int64(b0&127<<(uint(aK)%32)) | int64(bZ))
	if b0 < 0 {
		aJ = aL
		aK = aK + 7
		bZ = aM
		goto I
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aL
	aN = aL
	aO = b1
	b2 = b1
J:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(X+aN))))
	e = int32(int64(b3&127<<(uint(aO)%32)) | int64(b2))
	b4 = aN + 1
	if b3 < 0 {
		aN = b4
		aO = aO + 7
		b2 = e
		goto J
	}
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = b4
	c = *(*int32)(unsafe.Add(a, _consts[80]))
	if e < 1 {
		C = c
		goto K
	}
	b5 = 0
	b6 = b5
	b7 = b5
L:
	b8 = 0
	fq = *(*int32)(unsafe.Add(a, _consts[79]))
	aP = fq
	aQ = b8
	b9 = b8
M:
	aR = aP + 1
	ca = int32(*(*int8)(unsafe.Add(a, uint32(X+aP))))
	cb = int32(int64(ca&127<<(uint(aQ)%32)) | int64(b9))
	if ca < 0 {
		aP = aR
		aQ = aQ + 7
		b9 = cb
		goto M
	}
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aR
	aS = aR
	aT = cc
	cd = cc
N:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(X+aS))))
	cf = int32(int64(ce&127<<(uint(aT)%32)) | int64(cd))
	cg = aS + 1
	if ce < 0 {
		aS = cg
		aT = aT + 7
		cd = cf
		goto N
	}
	fr = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = cg
	fs = *(*int32)(unsafe.Add(a, _consts[80]))
	ch = (fs + 1) << 3
	aU = *(*int32)(unsafe.Add(a, _consts[81]))
	if ch <= aU {
		goto O
	}
	if aU != 0 {
		goto P
	}
	P = float64(4096)
Q:
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto m
	}
	ci = base.I32_trunc_sat_f64_s(P)
R:
	f = ci
S:
	if f < ch {
		f = f << 1
		goto S
	}
	if uint32(f) < 8193 {
		goto T
	}
	fu = Fn2503(m, f, 0)
	a = m.M
	B = fu
a:
	ck = 2147483647
	if uint32(B) < uint32(ck) {
		goto U
	}
	aW = ck
V:
	e0 = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(e0, float64(0)) != 0 {
		goto n
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[80]))
	cl = fD << 3
	if cl == fC {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cm+aW, cm+base.I32_trunc_sat_f64_u(e0), cl)
n:
	*(*int64)(unsafe.Add(a, _consts[83])) = 195
	fE = 0
	*(*float64)(unsafe.Add(a, _consts[82])) = base.F64_convert_i32_u(aW)
	*(*int32)(unsafe.Add(a, _consts[81])) = f
O:
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
	*(*int64)(unsafe.Add(a, uint32(b))) = fe
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[80]))
	hS = *(*float64)(unsafe.Add(a, _consts[82]))
	cn = fG<<3 + base.I32_trunc_sat_f64_u(hS)
	co = 2147483647
	if uint32(cn) < uint32(co) {
		goto W
	}
	cp = co
X:
	cq = d + cp
	cr = cb + b7
	cs = cf + cr
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[80]))
	aX = 1
	ct = fI + aX
	*(*int32)(unsafe.Add(a, _consts[80])) = ct
	cu = b6 + aX
	if cu != e {
		b6 = cu
		b7 = cs + aX
		goto L
	}
	C = ct
K:
	if aM == 0 {
		eZ = e
		goto Y
	}
	fJ = m.G0
	D = fJ - 16
	m.G0 = D
	hT = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_ne(hT, float64(0)) != 0 {
		goto Z
	}
	Fn1026(m, D)
	a = m.M
Z:
	fK = 0
	aY = *(*int32)(unsafe.Add(a, _consts[80]))
	aZ = *(*int32)(unsafe.Add(a, _consts[85]))
	if aZ < 1 {
		a1 = aY
		goto o
	}
	fL = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	hU = *(*float64)(unsafe.Add(a, _consts[84]))
	cw = base.I32_trunc_sat_f64_u(hU)
	cx = 2147483647
	if uint32(cw) < uint32(cx) {
		goto aa
	}
	cy = cx
ab:
	cz = cv + cy
	Z = aY
	cA = aZ
	a0 = cz + aZ<<2
	aa = cz
	E = -1
ac:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if int32(uint32(aM)>>(uint(fM)%32))&1 == 0 {
		goto ad
	}
	if E == -1 {
		goto ae
	}
	F = Z
	p = E
b:
	cH = cA + -1
	if cH != 0 {
		Z = F
		cA = cH
		a0 = a0 + 1
		aa = aa + 4
		E = p
		goto ac
	}
	if p == -1 {
		a1 = F
		goto o
	}
	Fn1020(m, D, 1)
	a = m.M
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[0]))
	fV = *(*int32)(unsafe.Add(a, _consts[80]))
	hW = *(*float64)(unsafe.Add(a, _consts[82]))
	cI = fV<<3 + base.I32_trunc_sat_f64_u(hW)
	cJ = 2147483647
	if uint32(cI) < uint32(cJ) {
		goto af
	}
	cK = cJ
ag:
	cL = fU + cK
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(cL))) = p
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[80]))
	cM = fX + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = cM
	a1 = cM
o:
	m.G0 = D + 16
	ab = a1 - aY
	fY = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[80]))
	if e < 1 {
		c4 = fY
		goto ah
	}
	fZ = 0
	hX = *(*float64)(unsafe.Add(a, _consts[82]))
	a3 = fZ
	ac = d + c<<3
	a4 = c + 1
	cN = a2
	bK = hX
ai:
	cO = base.I32_trunc_sat_f64_u(bK)
	cP = *(*int32)(unsafe.Add(a, uint32(ac+cO)))
	if cP <= a3 {
		c2 = cO
		a8 = cN
		bL = bK
		goto aj
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[80]))
	cQ = (f1 + 1) << 3
	a5 = *(*int32)(unsafe.Add(a, _consts[81]))
	if cQ <= a5 {
		goto ak
	}
	if a5 != 0 {
		goto al
	}
	Q = float64(4096)
am:
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto p
	}
	cR = base.I32_trunc_sat_f64_s(Q)
an:
	g = cR
ao:
	if g < cQ {
		g = g << 1
		goto ao
	}
	if uint32(g) < 8193 {
		goto ap
	}
	f3 = Fn2503(m, g, 0)
	a = m.M
	G = f3
c:
	cT = 2147483647
	if uint32(G) < uint32(cT) {
		goto aq
	}
	a7 = cT
ar:
	e1 = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(e1, float64(0)) != 0 {
		goto q
	}
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[80]))
	cU = gc << 3
	if cU == gb {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cV+a7, cV+base.I32_trunc_sat_f64_u(e1), cU)
q:
	*(*int64)(unsafe.Add(a, _consts[83])) = 195
	gd = 0
	*(*float64)(unsafe.Add(a, _consts[82])) = base.F64_convert_i32_u(a7)
	*(*int32)(unsafe.Add(a, _consts[81])) = g
ak:
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ff
	*(*int64)(unsafe.Add(a, uint32(b))) = ff
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[80]))
	e2 = *(*float64)(unsafe.Add(a, _consts[82]))
	cW = base.I32_trunc_sat_f64_u(e2)
	cX = gf<<3 + cW
	cY = 2147483647
	if uint32(cX) < uint32(cY) {
		goto as
	}
	cZ = cY
at:
	c0 = d + cZ
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = a3
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[80]))
	c1 = gh + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = c1
	c2 = cW
	a8 = c1
	bL = e2
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(ac+c2+4)))
	c3 = a9 + 1
	if 1114110 < a9 {
		goto au
	}
	if a4 < c+e {
		a3 = c3
		ac = ac + 8
		a4 = a4 + 1
		cN = a8
		bK = bL
		goto ai
	}
au:
	if 1114110 < a9 {
		I = a8
		e5 = bL
		goto av
	}
	c4 = c3
ah:
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[80]))
	c5 = (gj + 1) << 3
	ba = *(*int32)(unsafe.Add(a, _consts[81]))
	if c5 <= ba {
		goto aw
	}
	if ba != 0 {
		goto ax
	}
	R = float64(4096)
ay:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto r
	}
	c6 = base.I32_trunc_sat_f64_s(R)
az:
	h = c6
aA:
	if h < c5 {
		h = h << 1
		goto aA
	}
	if uint32(h) < 8193 {
		goto aB
	}
	gl = Fn2503(m, h, 0)
	a = m.M
	H = gl
d:
	c8 = 2147483647
	if uint32(H) < uint32(c8) {
		goto aC
	}
	bc = c8
aD:
	e3 = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(e3, float64(0)) != 0 {
		goto s
	}
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[80]))
	c9 = gv << 3
	if c9 == gu {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, da+bc, da+base.I32_trunc_sat_f64_u(e3), c9)
s:
	*(*int64)(unsafe.Add(a, _consts[83])) = 195
	gw = 0
	*(*float64)(unsafe.Add(a, _consts[82])) = base.F64_convert_i32_u(bc)
	*(*int32)(unsafe.Add(a, _consts[81])) = h
aw:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fg
	*(*int64)(unsafe.Add(a, uint32(b))) = fg
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[80]))
	e4 = *(*float64)(unsafe.Add(a, _consts[82]))
	db = gy<<3 + base.I32_trunc_sat_f64_u(e4)
	dc = 2147483647
	if uint32(db) < uint32(dc) {
		goto aE
	}
	dd = dc
aF:
	de = d + dd
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(de))) = c4
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[80]))
	df = gA + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = df
	I = df
	e5 = e4
av:
	if ab < 1 {
		dx = 0
		goto aG
	}
	bd = 0
	af = d + C<<3
	be = C + 1
	bM = e5
	dg = I
aH:
	dh = base.I32_trunc_sat_f64_u(bM)
	di = *(*int32)(unsafe.Add(a, uint32(af+dh)))
	if di <= bd {
		dv = dh
		bN = bM
		bi = dg
		goto aI
	}
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[80]))
	dj = (gC + 1) << 3
	bf = *(*int32)(unsafe.Add(a, _consts[81]))
	if dj <= bf {
		goto aJ
	}
	if bf != 0 {
		goto aK
	}
	S = float64(4096)
aL:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto t
	}
	dk = base.I32_trunc_sat_f64_s(S)
aM:
	i = dk
aN:
	if i < dj {
		i = i << 1
		goto aN
	}
	if uint32(i) < 8193 {
		goto aO
	}
	gE = Fn2503(m, i, 0)
	a = m.M
	J = gE
e:
	dm = 2147483647
	if uint32(J) < uint32(dm) {
		goto aP
	}
	bh = dm
aQ:
	e6 = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(e6, float64(0)) != 0 {
		goto u
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[80]))
	dn = gN << 3
	if dn == gM {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, do+bh, do+base.I32_trunc_sat_f64_u(e6), dn)
u:
	*(*int64)(unsafe.Add(a, _consts[83])) = 195
	gO = 0
	*(*float64)(unsafe.Add(a, _consts[82])) = base.F64_convert_i32_u(bh)
	*(*int32)(unsafe.Add(a, _consts[81])) = i
aJ:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fh
	*(*int64)(unsafe.Add(a, uint32(b))) = fh
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[80]))
	e7 = *(*float64)(unsafe.Add(a, _consts[82]))
	dp = base.I32_trunc_sat_f64_u(e7)
	dq = gQ<<3 + dp
	dr = 2147483647
	if uint32(dq) < uint32(dr) {
		goto aR
	}
	ds = dr
aS:
	dt = d + ds
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = di + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = bd
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[80]))
	du = gS + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = du
	dv = dp
	bN = e7
	bi = du
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(af+dv+4)))
	dw = bj + 1
	if 1114110 < bj {
		goto aT
	}
	if be < ab+C {
		bd = dw
		af = af + 8
		be = be + 1
		bM = bN
		dg = bi
		goto aH
	}
aT:
	if 1114110 < bj {
		aw = bN
		k = bi
		goto aU
	}
	dx = dw
aG:
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[80]))
	dy = (gU + 1) << 3
	bk = *(*int32)(unsafe.Add(a, _consts[81]))
	if dy <= bk {
		goto aV
	}
	if bk != 0 {
		goto aW
	}
	T = float64(4096)
aX:
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto v
	}
	dz = base.I32_trunc_sat_f64_s(T)
aY:
	j = dz
aZ:
	if j < dy {
		j = j << 1
		goto aZ
	}
	if uint32(j) < 8193 {
		goto a0
	}
	gW = Fn2503(m, j, 0)
	a = m.M
	K = gW
f:
	dB = 2147483647
	if uint32(K) < uint32(dB) {
		goto a1
	}
	bm = dB
a2:
	e8 = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(e8, float64(0)) != 0 {
		goto w
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[80]))
	dC = g5 << 3
	if dC == g4 {
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dD+bm, dD+base.I32_trunc_sat_f64_u(e8), dC)
w:
	*(*int64)(unsafe.Add(a, _consts[83])) = 195
	g6 = 0
	*(*float64)(unsafe.Add(a, _consts[82])) = base.F64_convert_i32_u(bm)
	*(*int32)(unsafe.Add(a, _consts[81])) = j
aV:
	fi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(b))) = fi
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[80]))
	e9 = *(*float64)(unsafe.Add(a, _consts[82]))
	dE = g8<<3 + base.I32_trunc_sat_f64_u(e9)
	dF = 2147483647
	if uint32(dE) < uint32(dF) {
		goto a3
	}
	dG = dF
a4:
	dH = d + dG
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(dH))) = dx
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[80]))
	dI = ha + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = dI
	aw = e9
	k = dI
aU:
	if 1 <= ab {
		goto a5
	}
	z = aw
	v = k
g:
	if e < 1 {
		az = z
		aq = v
		goto h
	}
	d5 = k - I
	if d5 < 1 {
		az = z
		aq = v
		goto h
	}
	d6 = 0
	bu = d6
	bv = d6
	bP = z
	d7 = v
a6:
	d8 = d + base.I32_trunc_sat_f64_u(bP)
	d9 = 3
	ea = d8 + (bu+c)<<(uint(d9)%32)
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = d8 + (bv+I)<<(uint(d9)%32)
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	if ed < eb {
		goto a7
	}
	bw = ed
a8:
	am = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	hu = base.B2i32(am < an)
	if am < an {
		goto a9
	}
	bx = an
ba:
	if bx < bw {
		ay = bP
		ap = d7
		goto bb
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[80]))
	ee = (hw + 1) << 3
	by = *(*int32)(unsafe.Add(a, _consts[81]))
	if ee <= by {
		goto bc
	}
	if by != 0 {
		goto bd
	}
	V = float64(4096)
be:
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto x
	}
	ef = base.I32_trunc_sat_f64_s(V)
bf:
	n = ef
bg:
	if n < ee {
		n = n << 1
		goto bg
	}
	if uint32(n) < 8193 {
		goto bh
	}
	hy = Fn2503(m, n, 0)
	a = m.M
	N = hy
i:
	eh = 2147483647
	if uint32(N) < uint32(eh) {
		goto bi
	}
	bA = eh
bj:
	fc = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(fc, float64(0)) != 0 {
		goto y
	}
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[80]))
	ei = hH << 3
	if ei == hG {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ej+bA, ej+base.I32_trunc_sat_f64_u(fc), ei)
y:
	*(*int64)(unsafe.Add(a, _consts[83])) = 195
	hI = 0
	*(*float64)(unsafe.Add(a, _consts[82])) = base.F64_convert_i32_u(bA)
	*(*int32)(unsafe.Add(a, _consts[81])) = n
bc:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fk
	*(*int64)(unsafe.Add(a, uint32(b))) = fk
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[80]))
	fd = *(*float64)(unsafe.Add(a, _consts[82]))
	ek = hK<<3 + base.I32_trunc_sat_f64_u(fd)
	el = 2147483647
	if uint32(ek) < uint32(el) {
		goto bk
	}
	em = el
bl:
	en = d + em
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(en))) = bw
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[80]))
	eo = hM + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = eo
	ay = fd
	ap = eo
bb:
	ep = bu + hu
	if e <= ep {
		az = ay
		aq = ap
		goto h
	}
	eq = bv + base.B2i32(an <= am)
	if eq < d5 {
		bu = ep
		bv = eq
		bP = ay
		d7 = ap
		goto a6
	}
	az = ay
	aq = ap
h:
	ar = aq - k
	er = ar << 3
	if er == 0 {
		goto bm
	}
	es = d + base.I32_trunc_sat_f64_u(az)
	et = 3
	base.MemoryCopy(m, es+c<<(uint(et)%32), es+k<<(uint(et)%32), er)
bm:
	bB = ar + c
	*(*int32)(unsafe.Add(a, _consts[80])) = bB
	if ar < 2 {
		goto bn
	}
	hN = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	hY = *(*float64)(unsafe.Add(a, _consts[82]))
	bD = base.I32_trunc_sat_f64_u(hY)
	eu = bC + bD
	x = c + 1
bo:
	bE = x << 3
	ev = eu + bE
	hO = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if x <= c {
		bF = bE
		goto z
	}
	O = bE
	ex = x + -1
bp:
	ey = eu + O
	ez = *(*int32)(unsafe.Add(a, uint32(ey+-8)))
	if ez <= ew {
		bF = O
		goto z
	}
	eA = bD + O
	eB = 2147483647
	if uint32(eA) < uint32(eB) {
		goto bq
	}
	eC = eB
br:
	eD = bC + eC
	hP = *(*int32)(unsafe.Add(a, uint32(ey+-4)))
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(eD))) = ez
	eE = O + -8
	eF = ex + -1
	if c <= eF {
		O = eE
		ex = eF
		goto bp
	}
	bF = eE
z:
	eG = bF + bD
	eH = 2147483647
	if uint32(eG) < uint32(eH) {
		goto bs
	}
	eI = eH
bt:
	eJ = bC + eI
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = hO
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ew
	eK = x + 1
	if eK < x {
		goto bu
	}
	bG = eK
bv:
	if bG < bB {
		x = bG
		goto bo
	}
bn:
	if ar < 1 {
		bJ = c
		goto bw
	}
	hQ = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	hZ = *(*float64)(unsafe.Add(a, _consts[82]))
	at = base.I32_trunc_sat_f64_u(hZ)
	eL = as + at
	au = as + (at + c<<3)
	y = c
	eM = c
bx:
	bH = y << 3
	bI = *(*int32)(unsafe.Add(a, uint32(au+4)))
	eN = *(*int32)(unsafe.Add(a, uint32(au)))
	if y <= c {
		goto A
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eL+bH+-4)))
	if eO+1 < eN {
		goto A
	}
	if bI <= eO {
		av = y
		goto B
	}
	eP = bH + -8
	hR = *(*int32)(unsafe.Add(a, uint32(eL+eP)))
	eQ = eP + at
	eR = 2147483647
	if uint32(eQ) < uint32(eR) {
		goto by
	}
	eS = eR
bz:
	eT = as + eS
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(eT))) = hR
	av = y
B:
	eY = eM + 1
	if eY < bB {
		au = au + 8
		y = av
		eM = eY
		goto bx
	}
	bJ = av
bw:
	*(*int32)(unsafe.Add(a, _consts[80])) = bJ
	eZ = bJ - c
Y:
	m.G0 = b + 16
	return eZ
m:
	ft = Fn2490(m, P)
	a = m.M
	ci = ft
	goto R
P:
	P = base.F64_convert_i32_s(aU)
	goto Q
T:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[86]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[3]))))
	aV = cj * 12
	o = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	fv = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[5])))
	if uint32(fv) <= uint32(o) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4]))) = o + Y
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[6]))
	fy = 254
	*(*uint8)(unsafe.Add(a, uint32(fx+int32(uint32(o)>>4)))) = uint8(fy)
	if Y == fw {
		B = o
		goto a
	}
	fz = 0
	fA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fA+o, fz, Y)
	B = o
	goto a
bA:
	fB = Fn2503(m, Y, 0)
	a = m.M
	B = fB
	goto a
U:
	aW = B
	goto V
W:
	cp = cn
	goto X
aa:
	cy = cw
	goto ab
ad:
	cB = -1
	if E == cB {
		F = Z
		p = cB
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn1020(m, D, 1)
	a = m.M
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[80]))
	hV = *(*float64)(unsafe.Add(a, _consts[82]))
	cC = fQ<<3 + base.I32_trunc_sat_f64_u(hV)
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto bB
	}
	cE = cD
bC:
	cF = cv + cE
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = fO + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = E
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[80]))
	cG = fS + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = cG
	F = cG
	p = -1
	goto b
ae:
	fN = *(*int32)(unsafe.Add(a, uint32(aa)))
	F = Z
	p = fN
	goto b
bB:
	cE = cC
	goto bC
af:
	cK = cI
	goto ag
p:
	f2 = Fn2490(m, Q)
	a = m.M
	cR = f2
	goto an
al:
	Q = base.F64_convert_i32_s(a5)
	goto am
ap:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[86]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[3]))))
	a6 = cS * 12
	q = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	f4 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[5])))
	if uint32(f4) <= uint32(q) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4]))) = q + ad
	f5 = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[6]))
	f7 = 254
	*(*uint8)(unsafe.Add(a, uint32(f6+int32(uint32(q)>>4)))) = uint8(f7)
	if ad == f5 {
		G = q
		goto c
	}
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, f9+q, f8, ad)
	G = q
	goto c
bD:
	ga = Fn2503(m, ad, 0)
	a = m.M
	G = ga
	goto c
aq:
	a7 = G
	goto ar
as:
	cZ = cX
	goto at
r:
	gk = Fn2490(m, R)
	a = m.M
	c6 = gk
	goto az
ax:
	R = base.F64_convert_i32_s(ba)
	goto ay
aB:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[86]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[3]))))
	bb = c7 * 12
	r = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	gm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[5])))
	if uint32(gm) <= uint32(r) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4]))) = r + ae
	gn = 0
	gp = *(*int32)(unsafe.Add(a, _consts[6]))
	gq = 254
	*(*uint8)(unsafe.Add(a, uint32(gp+int32(uint32(r)>>4)))) = uint8(gq)
	if ae == gn {
		H = r
		goto d
	}
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gs+r, gr, ae)
	H = r
	goto d
bE:
	gt = Fn2503(m, ae, 0)
	a = m.M
	H = gt
	goto d
aC:
	bc = H
	goto aD
aE:
	dd = db
	goto aF
t:
	gD = Fn2490(m, S)
	a = m.M
	dk = gD
	goto aM
aK:
	S = base.F64_convert_i32_s(bf)
	goto aL
aO:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[86]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(dl<<1)+uint32(_consts[3]))))
	bg = dl * 12
	s = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	gF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5])))
	if uint32(gF) <= uint32(s) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4]))) = s + ag
	gG = 0
	gH = *(*int32)(unsafe.Add(a, _consts[6]))
	gI = 254
	*(*uint8)(unsafe.Add(a, uint32(gH+int32(uint32(s)>>4)))) = uint8(gI)
	if ag == gG {
		J = s
		goto e
	}
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gK+s, gJ, ag)
	J = s
	goto e
bF:
	gL = Fn2503(m, ag, 0)
	a = m.M
	J = gL
	goto e
aP:
	bh = J
	goto aQ
aR:
	ds = dq
	goto aS
v:
	gV = Fn2490(m, T)
	a = m.M
	dz = gV
	goto aY
aW:
	T = base.F64_convert_i32_s(bk)
	goto aX
a0:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[86]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(dA<<1)+uint32(_consts[3]))))
	bl = dA * 12
	t = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	gX = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[5])))
	if uint32(gX) <= uint32(t) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4]))) = t + ah
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[6]))
	g0 = 254
	*(*uint8)(unsafe.Add(a, uint32(gZ+int32(uint32(t)>>4)))) = uint8(g0)
	if ah == gY {
		K = t
		goto f
	}
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, g2+t, g1, ah)
	K = t
	goto f
bG:
	g3 = Fn2503(m, ah, 0)
	a = m.M
	K = g3
	goto f
a1:
	bm = K
	goto a2
a3:
	dG = dE
	goto a4
a5:
	dJ = I - a2
	if !(1 <= dJ) {
		z = aw
		v = k
		goto g
	}
	dK = 0
	bn = dK
	bo = dK
	bO = aw
	dL = k
bH:
	dM = d + base.I32_trunc_sat_f64_u(bO)
	dN = 3
	dO = dM + (bn+C)<<(uint(dN)%32)
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = dM + (bo+a2)<<(uint(dN)%32)
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if dR < dP {
		goto bI
	}
	bp = dR
bJ:
	ai = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	hb = base.B2i32(ai < aj)
	if ai < aj {
		goto bK
	}
	bq = aj
bL:
	if bq < bp {
		ax = bO
		al = dL
		goto bM
	}
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[80]))
	dS = (hd + 1) << 3
	br = *(*int32)(unsafe.Add(a, _consts[81]))
	if dS <= br {
		goto bN
	}
	if br != 0 {
		goto bO
	}
	U = float64(4096)
bP:
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto C
	}
	dT = base.I32_trunc_sat_f64_s(U)
bQ:
	l = dT
bR:
	if l < dS {
		l = l << 1
		goto bR
	}
	if uint32(l) < 8193 {
		goto bS
	}
	hf = Fn2503(m, l, 0)
	a = m.M
	L = hf
j:
	dV = 2147483647
	if uint32(L) < uint32(dV) {
		goto bT
	}
	bt = dV
bU:
	fa = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(fa, float64(0)) != 0 {
		goto D
	}
	hn = 0
	ho = *(*int32)(unsafe.Add(a, _consts[80]))
	dW = ho << 3
	if dW == hn {
		goto D
	}
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dX+bt, dX+base.I32_trunc_sat_f64_u(fa), dW)
D:
	*(*int64)(unsafe.Add(a, _consts[83])) = 195
	hp = 0
	*(*float64)(unsafe.Add(a, _consts[82])) = base.F64_convert_i32_u(bt)
	*(*int32)(unsafe.Add(a, _consts[81])) = l
bN:
	fj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(b))) = fj
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[80]))
	fb = *(*float64)(unsafe.Add(a, _consts[82]))
	dY = hr<<3 + base.I32_trunc_sat_f64_u(fb)
	dZ = 2147483647
	if uint32(dY) < uint32(dZ) {
		goto bV
	}
	d0 = dZ
bW:
	d1 = d + d0
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(d1))) = bp
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[80]))
	d2 = ht + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = d2
	ax = fb
	al = d2
bM:
	d3 = bn + hb
	if ab <= d3 {
		z = ax
		v = al
		goto g
	}
	d4 = bo + base.B2i32(aj <= ai)
	if d4 < dJ {
		bn = d3
		bo = d4
		bO = ax
		dL = al
		goto bH
	}
	z = ax
	v = al
	goto g
bI:
	bp = dP
	goto bJ
bK:
	bq = ai
	goto bL
C:
	he = Fn2490(m, U)
	a = m.M
	dT = he
	goto bQ
bO:
	U = base.F64_convert_i32_s(br)
	goto bP
bS:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[86]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[3]))))
	bs = dU * 12
	u = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[4])))
	hg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[5])))
	if uint32(hg) <= uint32(u) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[4]))) = u + ak
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[6]))
	hj = 254
	*(*uint8)(unsafe.Add(a, uint32(hi+int32(uint32(u)>>4)))) = uint8(hj)
	if ak == hh {
		L = u
		goto j
	}
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hl+u, hk, ak)
	L = u
	goto j
bX:
	hm = Fn2503(m, ak, 0)
	a = m.M
	L = hm
	goto j
bT:
	bt = L
	goto bU
bV:
	d0 = dY
	goto bW
a7:
	bw = eb
	goto a8
a9:
	bx = am
	goto ba
x:
	hx = Fn2490(m, V)
	a = m.M
	ef = hx
	goto bf
bd:
	V = base.F64_convert_i32_s(by)
	goto be
bh:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[86]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(eg<<1)+uint32(_consts[3]))))
	bz = eg * 12
	w = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[4])))
	hz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[5])))
	if uint32(hz) <= uint32(w) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[4]))) = w + ao
	hA = 0
	hB = *(*int32)(unsafe.Add(a, _consts[6]))
	hC = 254
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(w)>>4)))) = uint8(hC)
	if ao == hA {
		N = w
		goto i
	}
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hE+w, hD, ao)
	N = w
	goto i
bY:
	hF = Fn2503(m, ao, 0)
	a = m.M
	N = hF
	goto i
bi:
	bA = N
	goto bj
bk:
	em = ek
	goto bl
bq:
	eC = eA
	goto br
bs:
	eI = eG
	goto bt
bu:
	bG = 2147483647
	goto bv
A:
	eU = bH + at
	eV = 2147483647
	if uint32(eU) < uint32(eV) {
		goto bZ
	}
	eW = eV
b0:
	eX = as + eW
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(eX))) = eN
	av = y + 1
	goto B
by:
	eS = eQ
	goto bz
bZ:
	eW = eU
	goto b0
}
func Fn1599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, fn, c, d, al, b, am, bR, an, ao, bS, ap, bT, bU, bV, bW int32
	var N, bX, aq, ar, bY, O, bZ, as, fo, fp, fq, b0, at, fr, b1, f int32
	var fs, b2, P, au, p, ft, fu, fv, fw, fx, fy, fz, y, b3, av, fA int32
	var fB, b4, b5, fC, fD, fE, b6, b7, b8, b9, fF, fG, ca, fH, cb, aw int32
	var cc, cd, ce, g, Q, e, ax, cf, ay, h, cg, az, ch, ci, cj, aA int32
	var aB, ck, cl, aC, aD, cm, cn, co, cp, aE, aF, cq, R, cr, q, cs int32
	var ct, cu, cv, cw, cx, aG, cy, aH, aI, cz, aJ, cA, cB, cC, aK, aL int32
	var cD, aM, cE, aN, cF, cG, aO, cH, cI, cJ, fI, fJ, fK, cK, aP, fL int32
	var cL, i, fM, cM, S, aQ, r, fN, fO, fP, fQ, fR, fS, fT, z, cN int32
	var aR, fU, fV, cO, cP, fW, fX, fY, cQ, cR, cS, cT, cU, cV, fZ, f0 int32
	var aS, T, cW, f1, aT, U, aU, cX, cY, cZ, f2, f3, c0, aV, f4, c1 int32
	var j, f5, c2, V, aW, s, f6, f7, f8, f9, ga, gb, gc, A, c3, aX int32
	var gd, ge, c4, c5, gf, gg, gh, c6, c7, c8, c9, da, gi, gj, db, dc int32
	var aY, aZ, dd, de, df, gk, gl, dg, a0, gm, dh, k, gn, di, W, a1 int32
	var t, gp, gq, gr, gs, gt, gu, gv, B, dj, a2, gw, gx, dk, dl, gy int32
	var gz, gA, dm, dn, do, dp, gB, gC, dq, a3, l, dr, ds, a4, a5, dt int32
	var du, dv, dw, dx, dy, dz, a6, X, Y, gD, a7, gE, gF, dA, a8, gG int32
	var dB, n, gH, dC, Z, a9, u, gI, gJ, gK, gL, gM, gN, gO, C, dD int32
	var ba, gP, gQ, dE, dF, gR, gS, gT, dG, dH, dI, dJ, gU, gV, dK, aa int32
	var dL, dM, ab, dN, dO, dP, dQ, gW, bb, dR, dS, bc, bd, be, dT, bf int32
	var bg, bh, dU, dV, bi, dW, dX, dY, bj, dZ, bk, bl, d0, bm, d1, d2 int32
	var d3, bn, bo, d4, d5, d6, bp, d7, bq, d8, d9, ea, eb, ec, br, bs int32
	var ed, ee, bt, bu, ef, eg, bv, eh, bw, bx, ei, by, ej, ek, bz, el int32
	var em, bA, gX, en, gY, gZ, eo, bB, g0, ep, o, g1, eq, ac, bC, v int32
	var g2, g3, g4, g5, g6, g7, g8, D, er, bD, g9, ha, es, et, hb, hc int32
	var hd, eu, ev, ew, ex, he, hf, ey, ad, ez, bE, eA, bF, eB, hg, bG int32
	var bH, eC, w, bI, eD, hh, eE, E, eF, eG, eH, eI, eJ, eK, eL, hi int32
	var eM, eN, bJ, eO, eP, eQ, eR, eS, bK, hj, ae, af, eT, ag, x, eU int32
	var bL, bM, eV, eW, eX, hk, eY, eZ, e0, e1, e2, e3, e4, e5, ah, e6 int32
	var bN, e7 int32
	var F, e8, hl, hm, G, e9, hn, ho, bO, H, fa, fb, bP, I, fc, fd float64
	var ai, bQ, J, fe, ff, aj, ak, K, fg, hp, hq, hr float64
	var fh, fi, fj, fk, fl, fm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fp, fC, fD, fF, fJ, fW, fX, fZ, f2, gf, gg, gi, gk, gy, gz, gB
	_, _, _, _, _, _, _, _, _, _, _ = gE, gR, gS, gU, gW, gY, hb, hc, he, hg, hj
	L = 0
	fn = m.G0
	c = fn - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[79])) = L
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	al = d + 51524
	b = *(*int32)(unsafe.Add(a, _consts[80]))
	am = L
	bR = L
	an = L
y:
	ao = am + 1
	bS = int32(*(*int8)(unsafe.Add(a, uint32(al+am))))
	ap = int32(int64(bS&127<<(uint(an)%32)) | int64(bR))
	if bS < 0 {
		am = ao
		bR = ap
		an = an + 7
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = ao
	if ap < 1 {
		g = b
		goto z
	}
	bT = 0
	bU = ao
	bV = b
	bW = bT
	N = bT
A:
	bX = 0
	aq = bU
	ar = bX
	bY = bX
B:
	O = aq + 1
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(al+aq))))
	as = int32(int64(bZ&127<<(uint(ar)%32)) | int64(bY))
	if bZ < 0 {
		aq = O
		ar = ar + 7
		bY = as
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = O
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(al+O))))
	if l0 != fo {
		cb = O
		aw = bV
		goto C
	}
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[80]))
	b0 = (fq + 1) << 3
	at = *(*int32)(unsafe.Add(a, _consts[81]))
	if b0 <= at {
		goto D
	}
	if at != 0 {
		goto E
	}
	F = float64(4096)
F:
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto i
	}
	b1 = base.I32_trunc_sat_f64_s(F)
G:
	f = b1
H:
	if f < b0 {
		f = f << 1
		goto H
	}
	if uint32(f) < 8193 {
		goto I
	}
	fs = Fn2503(m, f, 0)
	a = m.M
	y = fs
a:
	b3 = 2147483647
	if uint32(y) < uint32(b3) {
		goto J
	}
	av = b3
K:
	e8 = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(e8, float64(0)) != 0 {
		goto j
	}
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[80]))
	b4 = fB << 3
	if b4 == fA {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, b5+av, b5+base.I32_trunc_sat_f64_u(e8), b4)
j:
	*(*int64)(unsafe.Add(a, _consts[83])) = 195
	fC = 0
	*(*float64)(unsafe.Add(a, _consts[82])) = base.F64_convert_i32_u(av)
	*(*int32)(unsafe.Add(a, _consts[81])) = f
D:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fh
	*(*int64)(unsafe.Add(a, uint32(c))) = fh
	fD = 0
	fE = *(*int32)(unsafe.Add(a, _consts[80]))
	hl = *(*float64)(unsafe.Add(a, _consts[82]))
	b6 = fE<<3 + base.I32_trunc_sat_f64_u(hl)
	b7 = 2147483647
	if uint32(b6) < uint32(b7) {
		goto L
	}
	b8 = b7
M:
	b9 = d + b8
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = N + as + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = N
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[80]))
	ca = fG + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = ca
	fH = *(*int32)(unsafe.Add(a, _consts[79]))
	cb = fH
	aw = ca
C:
	cc = 1
	cd = cb + cc
	*(*int32)(unsafe.Add(a, _consts[79])) = cd
	ce = bW + cc
	if ce != ap {
		bU = cd
		bV = aw
		bW = ce
		N = as + N
		goto A
	}
	g = aw
z:
	hm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(hm, float64(0)) != 0 {
		goto N
	}
	e7 = g - b
O:
	m.G0 = c + 16
	return e7
i:
	fr = Fn2490(m, F)
	a = m.M
	b1 = fr
	goto G
E:
	F = base.F64_convert_i32_s(at)
	goto F
I:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[86]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<1)+uint32(_consts[3]))))
	au = b2 * 12
	p = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[4])))
	ft = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[5])))
	if uint32(ft) <= uint32(p) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[4]))) = p + P
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[6]))
	fw = 254
	*(*uint8)(unsafe.Add(a, uint32(fv+int32(uint32(p)>>4)))) = uint8(fw)
	if P == fu {
		y = p
		goto a
	}
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fy+p, fx, P)
	y = p
	goto a
P:
	fz = Fn2503(m, P, 0)
	a = m.M
	y = fz
	goto a
J:
	av = y
	goto K
L:
	b8 = b6
	goto M
N:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = Q
	e = d + 55060
	ax = Q
	cf = Q
	ay = Q
Q:
	h = ay + 1
	cg = int32(*(*int8)(unsafe.Add(a, uint32(e+ay))))
	az = int32(int64(cg&127<<(uint(ax)%32)) | int64(cf))
	if cg < 0 {
		ax = ax + 7
		cf = az
		ay = h
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = h
	if az < 1 {
		co = h
		goto R
	}
	ch = h
	ci = 0
S:
	cj = 0
	aA = cj
	aB = ch
	ck = cj
T:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(e+aB))))
	aC = int32(int64(cl&127<<(uint(aA)%32)) | int64(ck))
	aD = aB + 1
	if cl < 0 {
		aA = aA + 7
		aB = aD
		ck = aC
		goto T
	}
	cm = aC + aD
	*(*int32)(unsafe.Add(a, _consts[79])) = cm
	cn = ci + 1
	if cn != az {
		ch = cm
		ci = cn
		goto S
	}
	co = aC + aD
R:
	cp = 0
	aE = cp
	aF = co
	cq = cp
U:
	R = aF + 1
	cr = int32(*(*int8)(unsafe.Add(a, uint32(e+aF))))
	q = int32(int64(cr&127<<(uint(aE)%32)) | int64(cq))
	if cr < 0 {
		aE = aE + 7
		aF = R
		cq = q
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = R
	cs = g - b
	if 1 <= q {
		goto V
	}
	de = 0
	df = g
W:
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[80]))
	dg = (gl + 1) << 3
	a0 = *(*int32)(unsafe.Add(a, _consts[81]))
	if dg <= a0 {
		goto X
	}
	if a0 != 0 {
		goto Y
	}
	I = float64(4096)
Z:
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto k
	}
	dh = base.I32_trunc_sat_f64_s(I)
aa:
	k = dh
ab:
	if k < dg {
		k = k << 1
		goto ab
	}
	if uint32(k) < 8193 {
		goto ac
	}
	gn = Fn2503(m, k, 0)
	a = m.M
	B = gn
b:
	dj = 2147483647
	if uint32(B) < uint32(dj) {
		goto ad
	}
	a2 = dj
ae:
	fc = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(fc, float64(0)) != 0 {
		goto l
	}
	gw = 0
	gx = *(*int32)(unsafe.Add(a, _consts[80]))
	dk = gx << 3
	if dk == gw {
		goto l
	}
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dl+a2, dl+base.I32_trunc_sat_f64_u(fc), dk)
l:
	*(*int64)(unsafe.Add(a, _consts[83])) = 195
	gy = 0
	*(*float64)(unsafe.Add(a, _consts[82])) = base.F64_convert_i32_u(a2)
	*(*int32)(unsafe.Add(a, _consts[81])) = k
X:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fk
	*(*int64)(unsafe.Add(a, uint32(c))) = fk
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[80]))
	fd = *(*float64)(unsafe.Add(a, _consts[82]))
	dm = gA<<3 + base.I32_trunc_sat_f64_u(fd)
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto af
	}
	do = dn
ag:
	dp = d + do
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(dp))) = de
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[80]))
	dq = gC + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = dq
	a3 = df
	l = dq
	ai = fd
ah:
	if 1 <= cs {
		goto ai
	}
	ab = l
	ak = ai
c:
	dN = ab - l
	dO = dN << 3
	if dO == 0 {
		goto aj
	}
	dP = d + base.I32_trunc_sat_f64_u(ak)
	dQ = 3
	base.MemoryCopy(m, dP+b<<(uint(dQ)%32), dP+l<<(uint(dQ)%32), dO)
aj:
	gW = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = R
	bb = dN + b
	*(*int32)(unsafe.Add(a, _consts[80])) = bb
	if q < 1 {
		eA = bb
		goto m
	}
	dR = 0
	dS = dR
	bc = R
	bd = dR
	be = bb
ak:
	dT = 0
	bf = d + 55062 + bc
	bg = dT
	bh = bc
	dU = dT
al:
	dV = 1
	bi = bh + dV
	dW = int32(*(*int8)(unsafe.Add(a, uint32(e+bh))))
	dX = int32(int64(dW&127<<(uint(bg)%32)) | int64(dU))
	if dW < 0 {
		bf = bf + dV
		bg = bg + 7
		bh = bi
		dU = dX
		goto al
	}
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = bi
	bj = dY
	dZ = dY
	bk = bf
	bl = bi
am:
	d0 = 1
	bm = bl + d0
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(e+bl))))
	d2 = int32(int64(d1&127<<(uint(bj)%32)) | int64(dZ))
	if d1 < 0 {
		bj = bj + 7
		dZ = d2
		bk = bk + d0
		bl = bm
		goto am
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = bm
	bn = d3
	bo = bk
	d4 = d3
	d5 = bm
an:
	d6 = 1
	bp = d5 + d6
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	bq = int32(int64(d7&127<<(uint(bn)%32)) | int64(d4))
	if d7 < 0 {
		bn = bn + 7
		bo = bo + d6
		d4 = bq
		d5 = bp
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = h
	d8 = dX + dS
	d9 = d2 + d8
	if bq < 1 {
		bv = h
		goto ao
	}
	ea = 0
	eb = h
ap:
	ec = 0
	br = ec
	bs = eb
	ed = ec
aq:
	ee = int32(*(*int8)(unsafe.Add(a, uint32(e+bs))))
	bt = int32(int64(ee&127<<(uint(br)%32)) | int64(ed))
	bu = bs + 1
	if ee < 0 {
		br = br + 7
		bs = bu
		ed = bt
		goto aq
	}
	ef = bt + bu
	*(*int32)(unsafe.Add(a, _consts[79])) = ef
	eg = ea + 1
	if eg != bq {
		ea = eg
		eb = ef
		goto ap
	}
	bv = bt + bu
ao:
	eh = 0
	bw = eh
	bx = bv
	ei = eh
	by = d + 55061 + bv
ar:
	ej = 1
	ek = int32(*(*int8)(unsafe.Add(a, uint32(e+bx))))
	bz = int32(int64(ek&127<<(uint(bw)%32)) | int64(ei))
	el = bx + ej
	if ek < 0 {
		bw = bw + 7
		bx = el
		ei = bz
		by = by + ej
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = el
	if bz < 1 {
		ad = be
		goto d
	}
	em = bz
	bA = by
as:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if l0 == gX {
		goto at
	}
	en = em + -1
	if en == 0 {
		ad = be
		goto d
	}
	em = en
	bA = bA + 1
	goto as
V:
	ct = 0
	cu = ct
	cv = ct
au:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[79]))
	aG = cw
	cy = cw
	aH = cx
	aI = d + 55062 + cx
av:
	cz = 1
	aJ = aH + cz
	cA = int32(*(*int8)(unsafe.Add(a, uint32(e+aH))))
	cB = int32(int64(cA&127<<(uint(aG)%32)) | int64(cy))
	if cA < 0 {
		aG = aG + 7
		cy = cB
		aH = aJ
		aI = aI + cz
		goto av
	}
	cC = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aJ
	aK = aJ
	aL = cC
	cD = cC
	aM = aI
aw:
	cE = 1
	aN = aK + cE
	cF = int32(*(*int8)(unsafe.Add(a, uint32(e+aK))))
	cG = int32(int64(cF&127<<(uint(aL)%32)) | int64(cD))
	if cF < 0 {
		aK = aN
		aL = aL + 7
		cD = cG
		aM = aM + cE
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = aN
	aO = aM
	cH = aN
ax:
	cI = 1
	cJ = cH + cI
	fI = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if fI < 0 {
		aO = aO + cI
		cH = cJ
		goto ax
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = cJ
	fK = *(*int32)(unsafe.Add(a, _consts[80]))
	cK = (fK + 1) << 3
	aP = *(*int32)(unsafe.Add(a, _consts[81]))
	if cK <= aP {
		goto ay
	}
	if aP != 0 {
		goto az
	}
	G = float64(4096)
aA:
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto n
	}
	cL = base.I32_trunc_sat_f64_s(G)
aB:
	i = cL
aC:
	if i < cK {
		i = i << 1
		goto aC
	}
	if uint32(i) < 8193 {
		goto aD
	}
	fM = Fn2503(m, i, 0)
	a = m.M
	z = fM
e:
	cN = 2147483647
	if uint32(z) < uint32(cN) {
		goto aE
	}
	aR = cN
aF:
	e9 = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(e9, float64(0)) != 0 {
		goto o
	}
	fU = 0
	fV = *(*int32)(unsafe.Add(a, _consts[80]))
	cO = fV << 3
	if cO == fU {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cP+aR, cP+base.I32_trunc_sat_f64_u(e9), cO)
o:
	*(*int64)(unsafe.Add(a, _consts[83])) = 195
	fW = 0
	*(*float64)(unsafe.Add(a, _consts[82])) = base.F64_convert_i32_u(aR)
	*(*int32)(unsafe.Add(a, _consts[81])) = i
ay:
	fi = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(c))) = fi
	fX = 0
	fY = *(*int32)(unsafe.Add(a, _consts[80]))
	hn = *(*float64)(unsafe.Add(a, _consts[82]))
	cQ = fY<<3 + base.I32_trunc_sat_f64_u(hn)
	cR = 2147483647
	if uint32(cQ) < uint32(cR) {
		goto aG
	}
	cS = cR
aH:
	cT = d + cS
	cU = cB + cv
	cV = cG + cU
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[80]))
	aS = 1
	T = f0 + aS
	*(*int32)(unsafe.Add(a, _consts[80])) = T
	cW = cu + aS
	if cW != q {
		cu = cW
		cv = cV + aS
		goto au
	}
	f1 = 0
	ho = *(*float64)(unsafe.Add(a, _consts[82]))
	aT = g + 1
	U = d + g<<3
	aU = f1
	cX = T
	bO = ho
aI:
	cY = base.I32_trunc_sat_f64_u(bO)
	cZ = *(*int32)(unsafe.Add(a, uint32(U+cY)))
	if cZ <= aU {
		dc = cY
		aY = cX
		bP = bO
		goto aJ
	}
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[80]))
	c0 = (f3 + 1) << 3
	aV = *(*int32)(unsafe.Add(a, _consts[81]))
	if c0 <= aV {
		goto aK
	}
	if aV != 0 {
		goto aL
	}
	H = float64(4096)
aM:
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto p
	}
	c1 = base.I32_trunc_sat_f64_s(H)
aN:
	j = c1
aO:
	if j < c0 {
		j = j << 1
		goto aO
	}
	if uint32(j) < 8193 {
		goto aP
	}
	f5 = Fn2503(m, j, 0)
	a = m.M
	A = f5
f:
	c3 = 2147483647
	if uint32(A) < uint32(c3) {
		goto aQ
	}
	aX = c3
aR:
	fa = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(fa, float64(0)) != 0 {
		goto q
	}
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[80]))
	c4 = ge << 3
	if c4 == gd {
		goto q
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, c5+aX, c5+base.I32_trunc_sat_f64_u(fa), c4)
q:
	*(*int64)(unsafe.Add(a, _consts[83])) = 195
	gf = 0
	*(*float64)(unsafe.Add(a, _consts[82])) = base.F64_convert_i32_u(aX)
	*(*int32)(unsafe.Add(a, _consts[81])) = j
aK:
	fj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(c))) = fj
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[80]))
	fb = *(*float64)(unsafe.Add(a, _consts[82]))
	c6 = base.I32_trunc_sat_f64_u(fb)
	c7 = gh<<3 + c6
	c8 = 2147483647
	if uint32(c7) < uint32(c8) {
		goto aS
	}
	c9 = c8
aT:
	da = d + c9
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = aU
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[80]))
	db = gj + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = db
	dc = c6
	aY = db
	bP = fb
aJ:
	aZ = *(*int32)(unsafe.Add(a, uint32(U+dc+4)))
	dd = aZ + 1
	if 1114110 < aZ {
		goto aU
	}
	if aT < g+q {
		aT = aT + 1
		U = U + 8
		aU = dd
		cX = aY
		bO = bP
		goto aI
	}
aU:
	if 1114110 < aZ {
		a3 = T
		l = aY
		ai = bP
		goto ah
	}
	de = dd
	df = T
	goto W
n:
	fL = Fn2490(m, G)
	a = m.M
	cL = fL
	goto aB
az:
	G = base.F64_convert_i32_s(aP)
	goto aA
aD:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[86]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(cM<<1)+uint32(_consts[3]))))
	aQ = cM * 12
	r = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4])))
	fN = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[5])))
	if uint32(fN) <= uint32(r) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4]))) = r + S
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[6]))
	fQ = 254
	*(*uint8)(unsafe.Add(a, uint32(fP+int32(uint32(r)>>4)))) = uint8(fQ)
	if S == fO {
		z = r
		goto e
	}
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fS+r, fR, S)
	z = r
	goto e
aV:
	fT = Fn2503(m, S, 0)
	a = m.M
	z = fT
	goto e
aE:
	aR = z
	goto aF
aG:
	cS = cQ
	goto aH
p:
	f4 = Fn2490(m, H)
	a = m.M
	c1 = f4
	goto aN
aL:
	H = base.F64_convert_i32_s(aV)
	goto aM
aP:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[86]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c2<<1)+uint32(_consts[3]))))
	aW = c2 * 12
	s = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[4])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[5])))
	if uint32(f6) <= uint32(s) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[4]))) = s + V
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[6]))
	f9 = 254
	*(*uint8)(unsafe.Add(a, uint32(f8+int32(uint32(s)>>4)))) = uint8(f9)
	if V == f7 {
		A = s
		goto f
	}
	ga = 0
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gb+s, ga, V)
	A = s
	goto f
aW:
	gc = Fn2503(m, V, 0)
	a = m.M
	A = gc
	goto f
aQ:
	aX = A
	goto aR
aS:
	c9 = c7
	goto aT
k:
	gm = Fn2490(m, I)
	a = m.M
	dh = gm
	goto aa
Y:
	I = base.F64_convert_i32_s(a0)
	goto Z
ac:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[86]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1)+uint32(_consts[3]))))
	a1 = di * 12
	t = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4])))
	gp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	if uint32(gp) <= uint32(t) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4]))) = t + W
	gq = 0
	gr = *(*int32)(unsafe.Add(a, _consts[6]))
	gs = 254
	*(*uint8)(unsafe.Add(a, uint32(gr+int32(uint32(t)>>4)))) = uint8(gs)
	if W == gq {
		B = t
		goto b
	}
	gt = 0
	gu = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gu+t, gt, W)
	B = t
	goto b
aX:
	gv = Fn2503(m, W, 0)
	a = m.M
	B = gv
	goto b
ad:
	a2 = B
	goto ae
af:
	do = dm
	goto ag
ai:
	dr = l - a3
	if !(1 <= dr) {
		ab = l
		ak = ai
		goto c
	}
	ds = 0
	a4 = ds
	a5 = ds
	dt = l
	bQ = ai
aY:
	du = d + base.I32_trunc_sat_f64_u(bQ)
	dv = 3
	dw = du + (a5+b)<<(uint(dv)%32)
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = du + (a4+a3)<<(uint(dv)%32)
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if dz < dx {
		goto aZ
	}
	a6 = dz
a0:
	X = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	gD = base.B2i32(X < Y)
	if X < Y {
		goto a1
	}
	a7 = Y
a2:
	if a7 < a6 {
		aa = dt
		aj = bQ
		goto a3
	}
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[80]))
	dA = (gF + 1) << 3
	a8 = *(*int32)(unsafe.Add(a, _consts[81]))
	if dA <= a8 {
		goto a4
	}
	if a8 != 0 {
		goto a5
	}
	J = float64(4096)
a6:
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto r
	}
	dB = base.I32_trunc_sat_f64_s(J)
a7:
	n = dB
a8:
	if n < dA {
		n = n << 1
		goto a8
	}
	if uint32(n) < 8193 {
		goto a9
	}
	gH = Fn2503(m, n, 0)
	a = m.M
	C = gH
g:
	dD = 2147483647
	if uint32(C) < uint32(dD) {
		goto ba
	}
	ba = dD
bb:
	fe = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(fe, float64(0)) != 0 {
		goto s
	}
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[80]))
	dE = gQ << 3
	if dE == gP {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dF+ba, dF+base.I32_trunc_sat_f64_u(fe), dE)
s:
	*(*int64)(unsafe.Add(a, _consts[83])) = 195
	gR = 0
	*(*float64)(unsafe.Add(a, _consts[82])) = base.F64_convert_i32_u(ba)
	*(*int32)(unsafe.Add(a, _consts[81])) = n
a4:
	fl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fl
	*(*int64)(unsafe.Add(a, uint32(c))) = fl
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[80]))
	ff = *(*float64)(unsafe.Add(a, _consts[82]))
	dG = gT<<3 + base.I32_trunc_sat_f64_u(ff)
	dH = 2147483647
	if uint32(dG) < uint32(dH) {
		goto bc
	}
	dI = dH
bd:
	dJ = d + dI
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(dJ))) = a6
	gU = 0
	gV = *(*int32)(unsafe.Add(a, _consts[80]))
	dK = gV + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = dK
	aa = dK
	aj = ff
a3:
	dL = a5 + gD
	if cs <= dL {
		ab = aa
		ak = aj
		goto c
	}
	dM = a4 + base.B2i32(Y <= X)
	if dM < dr {
		a4 = dM
		a5 = dL
		dt = aa
		bQ = aj
		goto aY
	}
	ab = aa
	ak = aj
	goto c
aZ:
	a6 = dx
	goto a0
a1:
	a7 = X
	goto a2
r:
	gG = Fn2490(m, J)
	a = m.M
	dB = gG
	goto a7
a5:
	J = base.F64_convert_i32_s(a8)
	goto a6
a9:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[86]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(dC<<1)+uint32(_consts[3]))))
	a9 = dC * 12
	u = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[4])))
	gI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[5])))
	if uint32(gI) <= uint32(u) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[4]))) = u + Z
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[6]))
	gL = 254
	*(*uint8)(unsafe.Add(a, uint32(gK+int32(uint32(u)>>4)))) = uint8(gL)
	if Z == gJ {
		C = u
		goto g
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gN+u, gM, Z)
	C = u
	goto g
be:
	gO = Fn2503(m, Z, 0)
	a = m.M
	C = gO
	goto g
ba:
	ba = C
	goto bb
bc:
	dI = dG
	goto bd
m:
	bF = eA - b
	eB = bF + b
	if bF < 2 {
		goto bf
	}
	hg = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	hq = *(*float64)(unsafe.Add(a, _consts[82]))
	bH = base.I32_trunc_sat_f64_u(hq)
	eC = bG + bH
	w = b + 1
bg:
	bI = w << 3
	eD = eC + bI
	hh = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if w <= b {
		bJ = bI
		goto t
	}
	E = bI
	eF = w + -1
bh:
	eG = eC + E
	eH = *(*int32)(unsafe.Add(a, uint32(eG+-8)))
	if eH <= eE {
		bJ = E
		goto t
	}
	eI = bH + E
	eJ = 2147483647
	if uint32(eI) < uint32(eJ) {
		goto bi
	}
	eK = eJ
bj:
	eL = bG + eK
	hi = *(*int32)(unsafe.Add(a, uint32(eG+-4)))
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(eL))) = eH
	eM = E + -8
	eN = eF + -1
	if b <= eN {
		E = eM
		eF = eN
		goto bh
	}
	bJ = eM
t:
	eO = bJ + bH
	eP = 2147483647
	if uint32(eO) < uint32(eP) {
		goto bk
	}
	eQ = eP
bl:
	eR = bG + eQ
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = hh
	*(*int32)(unsafe.Add(a, uint32(eR))) = eE
	eS = w + 1
	if eS < w {
		goto bm
	}
	bK = eS
bn:
	if bK < eB {
		w = bK
		goto bg
	}
bf:
	if bF < 1 {
		bN = b
		goto bo
	}
	hj = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	hr = *(*float64)(unsafe.Add(a, _consts[82]))
	af = base.I32_trunc_sat_f64_u(hr)
	eT = ae + af
	ag = ae + (af + b<<3)
	x = b
	eU = b
bp:
	bL = x << 3
	bM = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if x <= b {
		goto u
	}
	eW = *(*int32)(unsafe.Add(a, uint32(eT+bL+-4)))
	if eW+1 < eV {
		goto u
	}
	if bM <= eW {
		ah = x
		goto v
	}
	eX = bL + -8
	hk = *(*int32)(unsafe.Add(a, uint32(eT+eX)))
	eY = eX + af
	eZ = 2147483647
	if uint32(eY) < uint32(eZ) {
		goto bq
	}
	e0 = eZ
br:
	e1 = ae + e0
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(e1))) = hk
	ah = x
v:
	e6 = eU + 1
	if e6 < eB {
		ag = ag + 8
		x = ah
		eU = e6
		goto bp
	}
	bN = ah
bo:
	*(*int32)(unsafe.Add(a, _consts[80])) = bN
	e7 = bN - b
	goto O
bs:
	eA = ad
	goto m
d:
	*(*int32)(unsafe.Add(a, _consts[79])) = bp
	ez = bd + 1
	if ez < bd {
		goto bt
	}
	bE = ez
bu:
	if bE < q {
		dS = d9 + 1
		bc = bp
		bd = bE
		be = ad
		goto ak
	}
	goto bs
at:
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[80]))
	eo = (gZ + 1) << 3
	bB = *(*int32)(unsafe.Add(a, _consts[81]))
	if eo <= bB {
		goto bv
	}
	if bB != 0 {
		goto bw
	}
	K = float64(4096)
bx:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto w
	}
	ep = base.I32_trunc_sat_f64_s(K)
by:
	o = ep
bz:
	if o < eo {
		o = o << 1
		goto bz
	}
	if uint32(o) < 8193 {
		goto bA
	}
	g1 = Fn2503(m, o, 0)
	a = m.M
	D = g1
h:
	er = 2147483647
	if uint32(D) < uint32(er) {
		goto bB
	}
	bD = er
bC:
	fg = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(fg, float64(0)) != 0 {
		goto x
	}
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[80]))
	es = ha << 3
	if es == g9 {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, et+bD, et+base.I32_trunc_sat_f64_u(fg), es)
x:
	*(*int64)(unsafe.Add(a, _consts[83])) = 195
	hb = 0
	*(*float64)(unsafe.Add(a, _consts[82])) = base.F64_convert_i32_u(bD)
	*(*int32)(unsafe.Add(a, _consts[81])) = o
bv:
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fm
	*(*int64)(unsafe.Add(a, uint32(c))) = fm
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[80]))
	hp = *(*float64)(unsafe.Add(a, _consts[82]))
	eu = hd<<3 + base.I32_trunc_sat_f64_u(hp)
	ev = 2147483647
	if uint32(eu) < uint32(ev) {
		goto bD
	}
	ew = ev
bE:
	ex = d + ew
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(ex))) = d8
	he = 0
	hf = *(*int32)(unsafe.Add(a, _consts[80]))
	ey = hf + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = ey
	ad = ey
	goto d
w:
	g0 = Fn2490(m, K)
	a = m.M
	ep = g0
	goto by
bw:
	K = base.F64_convert_i32_s(bB)
	goto bx
bA:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[86]))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(eq<<1)+uint32(_consts[3]))))
	bC = eq * 12
	v = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[4])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[5])))
	if uint32(g2) <= uint32(v) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[4]))) = v + ac
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[6]))
	g5 = 254
	*(*uint8)(unsafe.Add(a, uint32(g4+int32(uint32(v)>>4)))) = uint8(g5)
	if ac == g3 {
		D = v
		goto h
	}
	g6 = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, g7+v, g6, ac)
	D = v
	goto h
bF:
	g8 = Fn2503(m, ac, 0)
	a = m.M
	D = g8
	goto h
bB:
	bD = D
	goto bC
bD:
	ew = eu
	goto bE
bt:
	bE = 2147483647
	goto bu
bi:
	eK = eI
	goto bj
bk:
	eQ = eO
	goto bl
bm:
	bK = 2147483647
	goto bn
u:
	e2 = bL + af
	e3 = 2147483647
	if uint32(e2) < uint32(e3) {
		goto bG
	}
	e4 = e3
bH:
	e5 = ae + e4
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(e5))) = eV
	ah = x + 1
	goto v
bq:
	e0 = eY
	goto br
bG:
	e4 = e2
	goto bH
}
func Fn2652(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var dW, b, bq, br, bs, bt, bu, bv, u, ap, bw, v, aq, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, R, bI, bJ, w, bK, bL int32
	var bM, x, y, h, bN, S, bO, o, bP, bQ, bR, bS, ar, as, dX, dY int64
	var at, au, bT, bU, av, aw, dZ, d0, bV, z, e, p, ax, i, bW, d int64
	var bX, A, B, bY, bZ, T, b0, b1, b2, b3, b4, ay, d1, az, C, b5 int64
	var b6, U, b7, b8, b9, ca, cb, d2, d3, D, cc, E, cd, ce, V, cf int64
	var cg, ch, ci, cj, aA, d4, aB, F, ck, cl, W, cm, cn, co, cp, cq int64
	var d5, d6, G, cr, H, cs, ct, X, cu, cv, cw, cx, cy, aC, d7, aD int64
	var I, cz, cA, Y, cB, cC, cD, cE, cF, d8, d9, J, cG, K, cH, cI int64
	var Z, cJ, cK, cL, cM, cN, aE, ea, aF, L, cO, cP, aa, cQ, cR, cS int64
	var cT, cU, eb, ec, N, cV, O, cW, cX, ab, cY, cZ, c0, c1, c2, aG int64
	var ed, aH, P, c3, c4, ac, c5, c6, c7, c8, c9, da, db, c, ad, aI int64
	var ee, ef, dc, dd, j, de, df, dg, q, k, dh, aJ, di, dj, aK, aL int64
	var dk, dl, aM, aN, dm, aO, dn, do, dp, dq, dr, aP, ds, dt, aQ, aR int64
	var du, dv, aS, aT, dw, aU, aV, dx, ae, dy, af, dz, ag, aW, ah, ai int64
	var aX, aY, dA, aZ, a0, a1, a2, dB, a3, a4, dC, a5, a6, a7, a8, dD int64
	var dE, a9, Q, l, n, ba, aj, bb, dF, bc, bd, be, dG, bf, dH, dI int64
	var ak, r, bg, al, bh, dJ, bi, bj, bk, dK, bl, bm, dL, s, t, am int64
	var an, dM, dN, dO, dP, dQ, dR, bn, ao, dS, bo, bp, eg, eh, dT, dU int64
	var dV, f, g int64
	dW = m.G0
	b = dW - 208
	m.G0 = b
	bM = 281474976710655
	x = l4 & bM
	y = l2 & bM
	h = (l4 ^ l2) & int64(-9223372036854775807-1)
	bN = 48
	bq = 32767
	br = base.I32_wrap_i64(int64(uint64(l4)>>(uint(bN)%64))) & bq
	bs = base.I32_wrap_i64(int64(uint64(l2)>>(uint(bN)%64))) & bq
	if uint32(bs+-32767) < 4294934530 {
		goto g
	}
	if 4294934530 <= uint32(br+-32767) {
		z = l1
		e = l3
		p = x
		ax = y
		aq = 0
		goto b
	}
g:
	S = l2 & 9223372036854775807
	bO = 9223090561878065152
	if S == bO {
		goto h
	}
	bt = base.B2i32(uint64(S) < uint64(bO))
i:
	if bt != 0 {
		goto j
	}
	f = l1
	g = l2 | 140737488355328
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	m.G0 = b + 208
	return
b:
	bx = b + 160
	i = p | 281474976710656
	bW = i << 15
	d = int64(uint64(e)>>49) | bW
	bX = 0
	A = 8432131806905394308 - d
	B = 32
	bY = int64(uint64(A) >> (uint(B) % 64))
	bZ = int64(uint64(d) >> (uint(B) % 64))
	T = 4294967295
	b0 = A & T
	b1 = d & T
	b2 = b0 * b1
	b3 = int64(uint64(b2)>>(uint(B)%64)) + b0*bZ
	b4 = b3&T + bY*b1
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = bX*d + bX*A + bY*bZ + int64(uint64(b3)>>(uint(B)%64)) + int64(uint64(b4)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(bx))) = b4<<(uint(B)%64) | b2&T
	by = b + 144
	ay = 0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	az = ay - d1
	C = 32
	b5 = int64(uint64(A) >> (uint(C) % 64))
	b6 = int64(uint64(az) >> (uint(C) % 64))
	U = 4294967295
	b7 = A & U
	b8 = az & U
	b9 = b7 * b8
	ca = int64(uint64(b9)>>(uint(C)%64)) + b7*b6
	cb = ca&U + b5*b8
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = ay*az + ay*A + b5*b6 + int64(uint64(ca)>>(uint(C)%64)) + int64(uint64(cb)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(by))) = cb<<(uint(C)%64) | b9&U
	bz = b + 128
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	D = int64(uint64(d2)>>63) | d3<<1
	cc = 0
	E = 32
	cd = int64(uint64(d) >> (uint(E) % 64))
	ce = int64(uint64(D) >> (uint(E) % 64))
	V = 4294967295
	cf = d & V
	cg = D & V
	ch = cf * cg
	ci = int64(uint64(ch)>>(uint(E)%64)) + cf*ce
	cj = ci&V + cd*cg
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = cc*D + cc*d + cd*ce + int64(uint64(ci)>>(uint(E)%64)) + int64(uint64(cj)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bz))) = cj<<(uint(E)%64) | ch&V
	bA = b + 112
	aA = 0
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aB = aA - d4
	F = 32
	ck = int64(uint64(aB) >> (uint(F) % 64))
	cl = int64(uint64(D) >> (uint(F) % 64))
	W = 4294967295
	cm = aB & W
	cn = D & W
	co = cm * cn
	cp = int64(uint64(co)>>(uint(F)%64)) + cm*cl
	cq = cp&W + ck*cn
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = aA*D + aA*aB + ck*cl + int64(uint64(cp)>>(uint(F)%64)) + int64(uint64(cq)>>(uint(F)%64))
	*(*int64)(unsafe.Add(a, uint32(bA))) = cq<<(uint(F)%64) | co&W
	bB = b + 96
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	G = int64(uint64(d5)>>63) | d6<<1
	cr = 0
	H = 32
	cs = int64(uint64(d) >> (uint(H) % 64))
	ct = int64(uint64(G) >> (uint(H) % 64))
	X = 4294967295
	cu = d & X
	cv = G & X
	cw = cu * cv
	cx = int64(uint64(cw)>>(uint(H)%64)) + cu*ct
	cy = cx&X + cs*cv
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = cr*G + cr*d + cs*ct + int64(uint64(cx)>>(uint(H)%64)) + int64(uint64(cy)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(bB))) = cy<<(uint(H)%64) | cw&X
	bC = b + 80
	aC = 0
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aD = aC - d7
	I = 32
	cz = int64(uint64(aD) >> (uint(I) % 64))
	cA = int64(uint64(G) >> (uint(I) % 64))
	Y = 4294967295
	cB = aD & Y
	cC = G & Y
	cD = cB * cC
	cE = int64(uint64(cD)>>(uint(I)%64)) + cB*cA
	cF = cE&Y + cz*cC
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = aC*G + aC*aD + cz*cA + int64(uint64(cE)>>(uint(I)%64)) + int64(uint64(cF)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(bC))) = cF<<(uint(I)%64) | cD&Y
	bD = b + 64
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	J = int64(uint64(d8)>>63) | d9<<1
	cG = 0
	K = 32
	cH = int64(uint64(d) >> (uint(K) % 64))
	cI = int64(uint64(J) >> (uint(K) % 64))
	Z = 4294967295
	cJ = d & Z
	cK = J & Z
	cL = cJ * cK
	cM = int64(uint64(cL)>>(uint(K)%64)) + cJ*cI
	cN = cM&Z + cH*cK
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = cG*J + cG*d + cH*cI + int64(uint64(cM)>>(uint(K)%64)) + int64(uint64(cN)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(bD))) = cN<<(uint(K)%64) | cL&Z
	bE = b + 48
	aE = 0
	ea = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aF = aE - ea
	L = 32
	cO = int64(uint64(aF) >> (uint(L) % 64))
	cP = int64(uint64(J) >> (uint(L) % 64))
	aa = 4294967295
	cQ = aF & aa
	cR = J & aa
	cS = cQ * cR
	cT = int64(uint64(cS)>>(uint(L)%64)) + cQ*cP
	cU = cT&aa + cO*cR
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = aE*J + aE*aF + cO*cP + int64(uint64(cT)>>(uint(L)%64)) + int64(uint64(cU)>>(uint(L)%64))
	*(*int64)(unsafe.Add(a, uint32(bE))) = cU<<(uint(L)%64) | cS&aa
	bF = b + 32
	eb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ec = *(*int64)(unsafe.Add(a, uint32(b)+56))
	N = int64(uint64(eb)>>63) | ec<<1
	cV = 0
	O = 32
	cW = int64(uint64(d) >> (uint(O) % 64))
	cX = int64(uint64(N) >> (uint(O) % 64))
	ab = 4294967295
	cY = d & ab
	cZ = N & ab
	c0 = cY * cZ
	c1 = int64(uint64(c0)>>(uint(O)%64)) + cY*cX
	c2 = c1&ab + cW*cZ
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = cV*N + cV*d + cW*cX + int64(uint64(c1)>>(uint(O)%64)) + int64(uint64(c2)>>(uint(O)%64))
	*(*int64)(unsafe.Add(a, uint32(bF))) = c2<<(uint(O)%64) | c0&ab
	bG = b + 16
	aG = 0
	ed = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aH = aG - ed
	P = 32
	c3 = int64(uint64(aH) >> (uint(P) % 64))
	c4 = int64(uint64(N) >> (uint(P) % 64))
	ac = 4294967295
	c5 = aH & ac
	c6 = N & ac
	c7 = c5 * c6
	c8 = int64(uint64(c7)>>(uint(P)%64)) + c5*c4
	c9 = c8&ac + c3*c6
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = aG*N + aG*aH + c3*c4 + int64(uint64(c8)>>(uint(P)%64)) + int64(uint64(c9)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(bG))) = c9<<(uint(P)%64) | c7&ac
	bH = aq + (bs - br)
	da = 2
	db = z << (uint(da) % 64)
	c = 32
	ad = int64(uint64(db) >> (uint(c) % 64))
	aI = 0
	ee = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dc = -1
	dd = int64(uint64(ee)>>63) | ef<<1 + dc
	j = int64(uint64(dd) >> (uint(c) % 64))
	de = e << 15
	df = int64(uint64(de) >> (uint(c) % 64))
	dg = j * df
	q = 4294967295
	k = dd & q
	dh = d & q
	aJ = dg + k*dh
	di = de & 4294934528
	dj = j * di
	aK = dj + k*df
	aL = aJ + (int64(uint64(aK)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aK) < uint64(dj)))<<(uint(c)%64))
	dk = j * dh
	dl = int64(uint64(bW) >> (uint(c) % 64))
	aM = dk + k*dl
	aN = aL + aM<<(uint(c)%64)
	dm = aK << (uint(c) % 64)
	aO = aN + base.I64_extend_i32_u(base.B2i32(uint64(dm+k*di) < uint64(dm)))
	dn = aI - aO
	do = int64(uint64(dn) >> (uint(c) % 64))
	dp = do * j
	dq = aI - (int64(uint64(aM)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(dk)))<<(uint(c)%64) + j*dl + (base.I64_extend_i32_u(base.B2i32(uint64(aJ) < uint64(dg))) + base.I64_extend_i32_u(base.B2i32(uint64(aL) < uint64(aJ))) + base.I64_extend_i32_u(base.B2i32(uint64(aN) < uint64(aL))) + base.I64_extend_i32_u(base.B2i32(uint64(aO) < uint64(aN)))) + base.I64_extend_i32_u(base.B2i32(aO != aI)))
	dr = dq & q
	aP = dp + dr*k
	ds = dn & q
	dt = ds * j
	aQ = dt + do*k
	aR = aP + (int64(uint64(aQ)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aQ) < uint64(dt)))<<(uint(c)%64))
	du = dr * j
	dv = int64(uint64(dq) >> (uint(c) % 64))
	aS = du + dv*k
	aT = aR + aS<<(uint(c)%64)
	dw = aQ << (uint(c) % 64)
	aU = aT + base.I64_extend_i32_u(base.B2i32(uint64(dw+ds*k) < uint64(dw)))
	aV = aU + -2
	dx = base.I64_extend_i32_u(base.B2i32(uint64(aP) < uint64(dp))) + base.I64_extend_i32_u(base.B2i32(uint64(aR) < uint64(aP))) + base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(aR))) + (int64(uint64(aS)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aS) < uint64(du)))<<(uint(c)%64) + dv*j) + base.I64_extend_i32_u(base.B2i32(uint64(aU) < uint64(aT))) + base.I64_extend_i32_u(base.B2i32(uint64(aV) < uint64(aU))) + dc
	ae = int64(uint64(dx) >> (uint(c) % 64))
	dy = ad * ae
	af = int64(uint64(aV) >> (uint(c) % 64))
	dz = ax << (uint(da) % 64)
	ag = int64(uint64(dz)>>(uint(c)%64)) | 262144
	aW = dy + af*ag
	ah = dx & q
	ai = (int64(uint64(z)>>62) | dz) & q
	aX = aW + ah*ai
	aY = aV & q
	dA = aY * ai
	aZ = dA + af*ad
	a0 = db & 4294967292
	a1 = aZ + ah*a0
	a2 = aX + (base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(dA))) + base.I64_extend_i32_u(base.B2i32(uint64(a1) < uint64(aZ))))
	dB = ah * ag
	a3 = dB + ai*ae
	a4 = a2 + a3<<(uint(c)%64)
	dC = aY * ag
	a5 = dC + af*ai
	a6 = a5 + a0*ae
	a7 = a6 + ah*ad
	a8 = a4 + (int64(uint64(a7)>>(uint(c)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(dC)))+base.I64_extend_i32_u(base.B2i32(uint64(a6) < uint64(a5)))+base.I64_extend_i32_u(base.B2i32(uint64(a7) < uint64(a6))))<<(uint(c)%64))
	dD = aY * ad
	dE = dD + af*a0
	a9 = a1 + (int64(uint64(dE)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(dE) < uint64(dD)))<<(uint(c)%64))
	Q = a8 + (base.I64_extend_i32_u(base.B2i32(uint64(a9) < uint64(a1))) + base.I64_extend_i32_u(base.B2i32(uint64(a9+a7<<(uint(c)%64)) < uint64(a9))))
	l = base.I64_extend_i32_u(base.B2i32(uint64(aW) < uint64(dy))) + base.I64_extend_i32_u(base.B2i32(uint64(aX) < uint64(aW))) + ag*ae + base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(aX))) + (base.I64_extend_i32_u(base.B2i32(uint64(a3) < uint64(dB)))<<(uint(c)%64) | int64(uint64(a3)>>(uint(c)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(a4) < uint64(a2))) + base.I64_extend_i32_u(base.B2i32(uint64(a8) < uint64(a4))) + base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(a8)))
	if 562949953421312 <= uint64(l) {
		goto k
	}
	n = 32
	ba = int64(uint64(Q) >> (uint(n) % 64))
	aj = 4294967295
	bb = e & aj
	dF = ba * bb
	bc = Q & aj
	bd = int64(uint64(e) >> (uint(n) % 64))
	be = dF + bc*bd
	dG = be << (uint(n) % 64)
	bf = dG + bc*bb
	dH = 0
	s = dH - bf
	t = Q
	am = l
	R = bH + -1
	an = z<<49 - (base.I64_extend_i32_u(base.B2i32(uint64(bf) < uint64(dG))) + (int64(uint64(be)>>(uint(n)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(be) < uint64(dF)))<<(uint(n)%64) + (bc*(p&aj) + ba*bd + l&aj*bb)) + (e*int64(uint64(l)>>(uint(n)%64))+Q*int64(uint64(i)>>(uint(n)%64))+ba*p+bd*l)<<(uint(n)%64)) - base.I64_extend_i32_u(base.B2i32(bf != dH))
l:
	if R <= 16383 {
		goto m
	}
	f = 0
	g = h | 9223090561878065152
	goto a
j:
	o = l4 & 9223372036854775807
	bP = 9223090561878065152
	if o == bP {
		goto n
	}
	bu = base.B2i32(uint64(o) < uint64(bP))
o:
	if bu != 0 {
		goto p
	}
	f = l3
	g = l4 | 140737488355328
	goto a
h:
	bt = base.B2i32(l1 == 0)
	goto i
p:
	if l1|(S^9223090561878065152) != 0 {
		goto q
	}
	if base.B2i32(l3|(o^9223090561878065152) == 0) == 0 {
		goto r
	}
	f = 0
	g = 9223231299366420480
	goto a
n:
	bu = base.B2i32(l3 == 0)
	goto o
c:
	f = 0
	g = bV
	goto a
q:
	if l3|(o^9223090561878065152) == 0 {
		bV = h
		goto c
	}
	if l1|S != 0 {
		goto s
	}
	if l3|o == 0 {
		goto t
	}
	bQ = h
u:
	f = 0
	g = bQ
	goto a
r:
	bV = h | 9223090561878065152
	goto c
s:
	if l3|o != 0 {
		goto v
	}
	f = 0
	g = h | 9223090561878065152
	goto a
t:
	bQ = 9223231299366420480
	goto u
v:
	if 281474976710656 <= uint64(S) {
		at = l1
		au = y
		ap = 0
		goto w
	}
	bv = b + 192
	if y != 0 {
		goto x
	}
	bR = base.I64_clz(l1) + 64
y:
	u = (base.I32_wrap_i64(bR) + -15) & 255
	if u <= 63 {
		goto z
	}
	ar = 0
	as = l1 << (uint(base.I64_extend_i32_u(u)) % 64)
d:
	*(*int64)(unsafe.Add(a, uint32(bv))) = ar
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = as
	dX = *(*int64)(unsafe.Add(a, uint32(b)+200))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	at = dY
	au = dX
	ap = 1 - u
w:
	if 281474976710656 <= uint64(o) {
		z = at
		e = l3
		p = x
		ax = au
		aq = ap
		goto b
	}
	bw = b + 176
	if x != 0 {
		goto A
	}
	bT = base.I64_clz(l3) + 64
B:
	v = (base.I32_wrap_i64(bT) + -15) & 255
	if v <= 63 {
		goto C
	}
	av = 0
	aw = l3 << (uint(base.I64_extend_i32_u(v)) % 64)
e:
	*(*int64)(unsafe.Add(a, uint32(bw))) = av
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = aw
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	z = at
	e = d0
	p = dZ
	ax = au
	aq = v + ap + -1
	goto b
x:
	bR = base.I64_clz(y)
	goto y
z:
	if u == 0 {
		ar = l1
		as = y
		goto d
	}
	bS = base.I64_extend_i32_u(u)
	ar = l1 << (uint(bS) % 64)
	as = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-u))%64)) | y<<(uint(bS)%64)
	goto d
A:
	bT = base.I64_clz(x)
	goto B
C:
	if v == 0 {
		av = l3
		aw = x
		goto e
	}
	bU = base.I64_extend_i32_u(v)
	av = l3 << (uint(bU) % 64)
	aw = int64(uint64(l3)>>(uint(base.I64_extend_i32_u(0-v))%64)) | x<<(uint(bU)%64)
	goto e
k:
	dI = 1
	ak = int64(uint64(Q)>>(uint(dI)%64)) | l<<63
	r = 32
	bg = int64(uint64(ak) >> (uint(r) % 64))
	al = 4294967295
	bh = e & al
	dJ = bg * bh
	bi = ak & al
	bj = int64(uint64(e) >> (uint(r) % 64))
	bk = dJ + bi*bj
	dK = bk << (uint(r) % 64)
	bl = dK + bi*bh
	bm = int64(uint64(l) >> (uint(dI) % 64))
	dL = 0
	s = dL - bl
	t = ak
	am = bm
	R = bH
	an = z<<48 - (base.I64_extend_i32_u(base.B2i32(uint64(bl) < uint64(dK))) | (ak*int64(uint64(i)>>(uint(r)%64))+e*int64(uint64(l)>>33)+bj*bm+bg*p)<<(uint(r)%64) + (int64(uint64(bk)>>(uint(r)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(bk) < uint64(dJ)))<<(uint(r)%64) + (bm&al*bh + bg*bj + bi*(p&al)))) - base.I64_extend_i32_u(base.B2i32(bl != dL))
	goto l
m:
	bI = R + 16383
	if -16383 < R {
		goto D
	}
	if bI != 0 {
		goto E
	}
	dM = 1
	dN = an<<(uint(dM)%64) | int64(uint64(s)>>63)
	if dN == i {
		goto F
	}
	bJ = base.B2i32(uint64(i) < uint64(dN))
G:
	dO = t + base.I64_extend_i32_u(bJ)
	dP = am&281474976710655 + base.I64_extend_i32_u(base.B2i32(uint64(dO) < uint64(t)))
	if uint64(dP) < 281474976710656 {
		goto H
	}
	f = 0
	g = h | 281474976710656
	goto a
I:
	f = 0
	g = h
	goto a
D:
	dT = 1
	dU = an<<(uint(dT)%64) | int64(uint64(s)>>63)
	if dU == i {
		goto J
	}
	bL = base.B2i32(uint64(i) <= uint64(dU))
K:
	dV = t + base.I64_extend_i32_u(bL)
	f = dV
	g = am&281474976710655 | h + base.I64_extend_i32_u(base.B2i32(uint64(dV) < uint64(t))) + base.I64_extend_i32_u(bI)<<48
	goto a
E:
	w = (2 - R) & 127
	if 112 < uint32(w) {
		goto I
	}
	dQ = 1
	dR = an<<(uint(dQ)%64) | int64(uint64(s)>>63)
	if dR == i {
		goto L
	}
	bK = base.B2i32(uint64(i) < uint64(dR))
M:
	bn = t + base.I64_extend_i32_u(bK)
	ao = am + base.I64_extend_i32_u(base.B2i32(uint64(bn) < uint64(t)))
	if w <= 63 {
		goto N
	}
	bo = int64(uint64(ao) >> (uint(base.I64_extend_i32_u(w)) % 64))
	bp = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	eg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eh = *(*int64)(unsafe.Add(a, uint32(b)))
	f = eh
	g = eg&281474976710655 | h
	goto a
H:
	f = dO
	g = dP | h
	goto a
F:
	bJ = base.B2i32(uint64(e) < uint64(s<<(uint(dM)%64)))
	goto G
L:
	bK = base.B2i32(uint64(e) < uint64(s<<(uint(dQ)%64)))
	goto M
N:
	if w == 0 {
		bo = bn
		bp = ao
		goto f
	}
	dS = base.I64_extend_i32_u(w)
	bo = ao<<(uint(base.I64_extend_i32_u(0-w))%64) | int64(uint64(bn)>>(uint(dS)%64))
	bp = int64(uint64(ao) >> (uint(dS) % 64))
	goto f
J:
	bL = base.B2i32(uint64(e) <= uint64(s<<(uint(dT)%64)))
	goto K
}

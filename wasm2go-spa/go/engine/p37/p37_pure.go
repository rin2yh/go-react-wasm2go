package p37

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p36"
	"unsafe"
)

func Fn178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, ai, aj, ak, t, al, am, u, an, ao, v, ap, n, aq, o, w float64
	var x, y, z, c float64
	var d, A, B, ar, as, C, D, at, au, E, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, F, aG, aH, G, H, aI, aJ, I, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, J, aV, aW, K, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, L, a8, a9, N, O, ba, bb, P, Q int64
	var bc, bd, be, bf, bg, p, bh, bi, bj, q, bk, bl, bm, R, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, S, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b, h, g, e, i, b5, b6, T, b7, b8, b9, U, ca, j, cb int32
	var cc, V, cd, W, X, ce, cf, cg, k, ch, ci, Y, cj, Z, aa, ck int32
	var cl, l, cm, cn, ab, co, ac, ad, cp, cq, cr, cs, ae, ct, cu, cv int32
	var af, cw, cx, ag, r, cy, cz, ah, s, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI int32
	f = float64(0)
	d = 0
	b4 = m.G0
	b = b4 - 1072
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h|128 != 195 {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = g + base.I32_trunc_sat_f64_u(ai)
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	switch base.I32_rotl(i+-7, int32(31)) {
	case 0:
		goto q
	case 1:
		goto h
	case 2:
		goto e
	default:
		c = f
	case 5:
		goto c
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 1072
	return
i:
	Fn2501(m, 42, 68376)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c = float64(1)
	goto a
k:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bJ
	Fn1680(m, b+976, b+176, b+160)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(S+-1) {
		goto r
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+976))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto d
	}
l:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	Fn177(m, b+960, l1, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	Fn1687(m, b+864, b+32, b+16, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	goto j
s:
	bh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bi
	Fn2612(m, b+864, b+432, 85016, 1179944)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bj
	aq = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aq
	ah = g + l1
	o = *(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = o
	s = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[2]))))
	q = base.I64_extend_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = q
	if s == 0 {
		goto i
	}
	if s != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto i
	}
t:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	Fn1680(m, b+992, b+416, b+400)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(R+-1) {
		goto u
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+992))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto f
	}
m:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	Fn177(m, b+976, l1, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bG
	Fn1687(m, b+864, b+272, b+256, b+240)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	goto j
c:
	if h != 195 {
		goto v
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	af = cu
w:
	if af != 103 {
		c = f
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = P
	Q = 4681224081570267136
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Q
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	cw = Fn2594(m, b+224, b+208)
	a = m.M
	if cw == 0 {
		c = f
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	Fn2612(m, b+864, b+192, 85016, 1180016)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bg
	ap = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ap
	ag = g + l1
	n = *(*float64)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = n
	r = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[4]))))
	p = base.I64_extend_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = p
	if r == 0 {
		goto x
	}
	if r != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(n) != 0 {
		goto k
	}
x:
	Fn2501(m, 42, 68376)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h != 195 {
		goto y
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ae = cr
z:
	if ae != 112 {
		goto A
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = N
	O = 4680899725640073216
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = O
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	ct = Fn2594(m, b+464, b+448)
	a = m.M
	if ct != 0 {
		goto s
	}
A:
	if i != 17 {
		c = f
		goto a
	}
	goto c
g:
	switch i + -11 {
	case 0:
		goto e
	default:
		c = f
		goto a
	case 6:
		goto c
	}
B:
	l = g + l1
	an = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = an
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = K
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a7
	Fn177(m, b+1024, l1, b+688, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[5]))) = ao
	L = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[6]))) = uint8(L)
	v = float64(1)
	if uint32(base.I32_wrap_i64(L)) < 3 {
		c = v
		goto a
	}
	cn = 0
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	if ab == cn {
		goto n
	}
	if uint32(l1) < uint32(ab) {
		goto C
	}
	co = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = int32(uint32(l1) >> 5)
	ad = co + ac&134217472 + ac&224
	a8 = *(*int64)(unsafe.Add(a, uint32(ad)))
	a9 = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if a8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(a9^-1) == 0 {
		goto n
	}
C:
	cp = *(*int32)(unsafe.Add(a, _consts[9]))
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(l1)>>9)))) = uint8(cq)
n:
	c = v
	goto a
D:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	H = 4680922815384256512
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	cg = Fn2594(m, b+592, b+576)
	a = m.M
	if cg == 0 {
		goto g
	}
	k = g + l1
	al = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = al
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = I
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aU
	Fn177(m, b+1024, l1, b+560, b+544, b+528, b+512, b+496, b+480)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[10]))) = am
	J = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[11]))) = uint8(J)
	u = float64(1)
	if uint32(base.I32_wrap_i64(J)) < 3 {
		c = u
		goto a
	}
	ci = 0
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	if Y == ci {
		goto o
	}
	if uint32(l1) < uint32(Y) {
		goto E
	}
	cj = *(*int32)(unsafe.Add(a, _consts[8]))
	Z = int32(uint32(l1) >> 5)
	aa = cj + Z&134217472 + Z&224
	aV = *(*int64)(unsafe.Add(a, uint32(aa)))
	aW = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if aV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aW^-1) == 0 {
		goto o
	}
E:
	ck = *(*int32)(unsafe.Add(a, _consts[9]))
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(l1)>>9)))) = uint8(cl)
o:
	c = u
	goto a
F:
	j = g + l1
	aj = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aj
	E = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = E
	av = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	Fn177(m, b+1024, l1, b+816, b+800, b+784, b+768, b+752, b+736)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = ak
	F = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = uint8(F)
	t = float64(1)
	if uint32(base.I32_wrap_i64(F)) < 3 {
		c = t
		goto a
	}
	cc = 0
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	if V == cc {
		goto p
	}
	if uint32(l1) < uint32(V) {
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, _consts[8]))
	W = int32(uint32(l1) >> 5)
	X = cd + W&134217472 + W&224
	aG = *(*int64)(unsafe.Add(a, uint32(X)))
	aH = *(*int64)(unsafe.Add(a, uint32(X)+16))
	if aG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aH^-1) == 0 {
		goto p
	}
G:
	ce = *(*int32)(unsafe.Add(a, _consts[9]))
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(ce+int32(uint32(l1)>>9)))) = uint8(cf)
p:
	c = t
	goto a
h:
	if h != 195 {
		goto H
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	U = b8
I:
	switch U&65535 + -100 {
	case 0:
		goto D
	default:
		goto g
	case 9:
		goto J
	}
q:
	if h != 195 {
		goto K
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	T = b5
L:
	if T != 102 {
		goto M
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = A
	B = 4680914019291234304
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = B
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = A
	b7 = Fn2594(m, b+848, b+832)
	a = m.M
	if b7 != 0 {
		goto F
	}
M:
	switch i + -9 {
	case 0:
		goto h
	default:
		c = f
		goto a
	case 2:
		goto e
	case 8:
		goto c
	}
K:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	T = b6
	goto L
H:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	U = b9
	goto I
J:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = C
	D = 4680925014407512064
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = D
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = C
	ca = Fn2594(m, b+720, b+704)
	a = m.M
	if ca != 0 {
		goto B
	}
	goto g
b:
	return
y:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ae = cs
	goto z
v:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	af = cv
	goto w
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 0
	goto m
u:
	if R == 0 {
		goto f
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	cB = Fn2487(m, b+384)
	a = m.M
	if cB != 0 {
		goto m
	}
	goto f
d:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 0
	goto l
r:
	if S == 0 {
		goto d
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bL
	cF = Fn2487(m, b+144)
	a = m.M
	if cF != 0 {
		goto l
	}
	goto d
	goto d
}
func Fn223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ds, b, aJ, E, dt, du, ah, F, dv, c, bC, bD, dw, aK, ai, G int32
	var dx, d, bE, bF, dy, aL, aj, H, dz, e, bG, bH, dA, aM, ak, I int32
	var dB, f, bI, bJ, dC, aN, al, J, dD, g, bK, bL, dE, aO, am, K int32
	var dF, h, bM, bN, dG, aP, an, L, dH, i, bO, bP, dI, aQ, ao, N int32
	var dJ, j, bQ, bR, dK, aR, ap, O, dL, k, bS, bT, dM, aS, aq, P int32
	var dN, l, bU, bV, dO, aT, ar, Q, dP, n, bW, bX, dQ, aU, as, R int32
	var dR, o, bY, bZ, dS, aV, at, S, dT, p, b0, b1, dU, aW, au, T int32
	var dV, q, b2, b3, dW, aX, av, U, dX, r, b4, b5, dY, aY, aw, V int32
	var dZ, s, b6, b7, d0, aZ, ax, W, d1, t, b8, b9, d2, a0, ay, X int32
	var d3, u, ca, cb, d4, a1, az, Y, d5, v, cc, cd, d6, a2, aA, Z int32
	var d7, w, ce, cf, d8, a3, aB, aa, d9, x, cg, ch, ea, a4, aC, ab int32
	var eb, y, ci, cj, ec, a5, aD, ac, ed, z, ck, cl, ee, a6, aE, ad int32
	var ef, A, cm, cn, eg, a7, aF, ae, eh, B, co, cp, ei, a8, aG, af int32
	var ej, C, cq, cr, ek, a9, aH, cs, ag, el, D, ct, cu, em, ba, en int32
	var eo int32
	var aI, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD float64
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT float64
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 float64
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp float64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF float64
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV float64
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga float64
	var cv, bb, cw, gb, gc, cx, gd, ge, gf, gg, gh, bc, cy, gi, gj, cz int64
	var gk, gl, gm, gn, gp, bd, cA, gq, gr, cB, gs, gt, gu, gv, gw, be int64
	var cC, gx, gy, cD, gz, gA, gB, gC, gD, bf, cE, gE, gF, cF, gG, gH int64
	var gI, gJ, gK, bg, cG, gL, gM, cH, gN, gO, gP, gQ, gR, bh, cI, gS int64
	var gT, cJ, gU, gV, gW, gX, gY, bi, cK, gZ, g0, cL, g1, g2, g3, g4 int64
	var g5, bj, cM, g6, g7, cN, g8, g9, ha, hb, hc, bk, cO, hd, he, cP int64
	var hf, hg, hh, hi, hj, bl, cQ, hk, hl, cR, hm, hn, ho, hp, hq, bm int64
	var cS, hr, hs, cT, ht, hu, hv, hw, hx, bn, cU, hy, hz, cV, hA, hB int64
	var hC, hD, hE, bo, cW, hF, hG, cX, hH, hI, hJ, hK, hL, bp, cY, hM int64
	var hN, cZ, hO, hP, hQ, hR, hS, bq, c0, hT, hU, c1, hV, hW, hX, hY int64
	var hZ, br, c2, h0, h1, c3, h2, h3, h4, h5, h6, bs, c4, h7, h8, c5 int64
	var h9, ia, ib, ic, id, bt, c6, ie, ig, c7, ih, ii, ij, ik, il, bu int64
	var c8, im, in, c9, io, ip, iq, ir, is, bv, da, it, iu, db, iv, iw int64
	var ix, iy, iz, bw, dc, iA, iB, dd, iC, iD, iE, iF, iG, bx, de, iH int64
	var iI, df, iJ, iK, iL, iM, iN, by, dg, iO, iP, dh, iQ, iR, iS, iT int64
	var iU, bz, di, iV, iW, dj, iX, iY, iZ, i0, i1, bA, dk, i2, i3, dl int64
	var i4, i5, i6, i7, i8, bB, dm, i9, ja, dn, jb, jc, jd, je, jf, jg int64
	var do, dp, jh, ji, jj, dq, dr, jk, jl int64
	_, _ = dt, du
	ds = m.G0
	b = ds - 1392
	m.G0 = b
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cv != 1 {
		goto H
	}
	if base.F64_eq(aI, float64(1)) != 0 {
		goto b
	}
	if base.F64_eq(aI, float64(2)) != 0 {
		goto b
	}
	if base.F64_eq(aI, float64(4)) != 0 {
		goto b
	}
	if base.F64_ne(aI, float64(8)) != 0 {
		goto f
	}
b:
	jj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jj != 1 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	ga = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ga, float64(250))
c:
	m.G0 = b + 1392
	return
f:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bb
	cw = 4634204016564240384
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cw
	gb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bb
	ah = b + 912
	F = b + 896
	dv = m.G0
	c = dv - 32
	m.G0 = c
	cx = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if cx != bb {
		goto J
	}
	gd = *(*int64)(unsafe.Add(a, uint32(F)+8))
	ep = *(*float64)(unsafe.Add(a, uint32(ah)))
	eq = *(*float64)(unsafe.Add(a, uint32(F)))
	aK = base.B2i32(gd == 1) & base.F64_eq(ep, eq)
g:
	m.G0 = c + 32
	if aK != 0 {
		goto b
	}
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bc
	cy = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cy
	gi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bc
	ai = b + 880
	G = b + 864
	dx = m.G0
	d = dx - 32
	m.G0 = d
	cz = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if cz != bc {
		goto K
	}
	gk = *(*int64)(unsafe.Add(a, uint32(G)+8))
	et = *(*float64)(unsafe.Add(a, uint32(ai)))
	eu = *(*float64)(unsafe.Add(a, uint32(G)))
	aL = base.B2i32(gk == 1) & base.F64_eq(et, eu)
h:
	m.G0 = d + 32
	if aL != 0 {
		goto a
	}
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bd
	cA = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cA
	gq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bd
	aj = b + 848
	H = b + 832
	dz = m.G0
	e = dz - 32
	m.G0 = e
	cB = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if cB != bd {
		goto L
	}
	gs = *(*int64)(unsafe.Add(a, uint32(H)+8))
	ex = *(*float64)(unsafe.Add(a, uint32(aj)))
	ey = *(*float64)(unsafe.Add(a, uint32(H)))
	aM = base.B2i32(gs == 1) & base.F64_eq(ex, ey)
i:
	m.G0 = e + 32
	if aM != 0 {
		goto a
	}
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = be
	cC = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cC
	gx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = be
	ak = b + 816
	I = b + 800
	dB = m.G0
	f = dB - 32
	m.G0 = f
	cD = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if cD != be {
		goto M
	}
	gz = *(*int64)(unsafe.Add(a, uint32(I)+8))
	eB = *(*float64)(unsafe.Add(a, uint32(ak)))
	eC = *(*float64)(unsafe.Add(a, uint32(I)))
	aN = base.B2i32(gz == 1) & base.F64_eq(eB, eC)
j:
	m.G0 = f + 32
	if aN != 0 {
		goto a
	}
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bf
	cE = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cE
	gE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bf
	al = b + 784
	J = b + 768
	dD = m.G0
	g = dD - 32
	m.G0 = g
	cF = *(*int64)(unsafe.Add(a, uint32(al)+8))
	if cF != bf {
		goto N
	}
	gG = *(*int64)(unsafe.Add(a, uint32(J)+8))
	eF = *(*float64)(unsafe.Add(a, uint32(al)))
	eG = *(*float64)(unsafe.Add(a, uint32(J)))
	aO = base.B2i32(gG == 1) & base.F64_eq(eF, eG)
k:
	m.G0 = g + 32
	if aO != 0 {
		goto a
	}
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bg
	cG = 4647714815446351872
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cG
	gL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bg
	am = b + 752
	K = b + 736
	dF = m.G0
	h = dF - 32
	m.G0 = h
	cH = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if cH != bg {
		goto O
	}
	gN = *(*int64)(unsafe.Add(a, uint32(K)+8))
	eJ = *(*float64)(unsafe.Add(a, uint32(am)))
	eK = *(*float64)(unsafe.Add(a, uint32(K)))
	aP = base.B2i32(gN == 1) & base.F64_eq(eJ, eK)
l:
	m.G0 = h + 32
	if aP != 0 {
		goto a
	}
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bh
	cI = 4652218415073722368
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cI
	gS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bh
	an = b + 720
	L = b + 704
	dH = m.G0
	i = dH - 32
	m.G0 = i
	cJ = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if cJ != bh {
		goto P
	}
	gU = *(*int64)(unsafe.Add(a, uint32(L)+8))
	eN = *(*float64)(unsafe.Add(a, uint32(an)))
	eO = *(*float64)(unsafe.Add(a, uint32(L)))
	aQ = base.B2i32(gU == 1) & base.F64_eq(eN, eO)
m:
	m.G0 = i + 32
	if aQ != 0 {
		goto a
	}
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bi
	cK = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cK
	gZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bi
	ao = b + 688
	N = b + 672
	dJ = m.G0
	j = dJ - 32
	m.G0 = j
	cL = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if cL != bi {
		goto Q
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	eR = *(*float64)(unsafe.Add(a, uint32(ao)))
	eS = *(*float64)(unsafe.Add(a, uint32(N)))
	aR = base.B2i32(g1 == 1) & base.F64_eq(eR, eS)
n:
	m.G0 = j + 32
	if aR != 0 {
		goto a
	}
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bj
	cM = 4661225614328463360
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cM
	g6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	ap = b + 656
	O = b + 640
	dL = m.G0
	k = dL - 32
	m.G0 = k
	cN = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	if cN != bj {
		goto R
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(O)+8))
	eV = *(*float64)(unsafe.Add(a, uint32(ap)))
	eW = *(*float64)(unsafe.Add(a, uint32(O)))
	aS = base.B2i32(g8 == 1) & base.F64_eq(eV, eW)
o:
	m.G0 = k + 32
	if aS != 0 {
		goto a
	}
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bk
	cO = 4665729213955833856
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cO
	hd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bk
	aq = b + 624
	P = b + 608
	dN = m.G0
	l = dN - 32
	m.G0 = l
	cP = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if cP != bk {
		goto S
	}
	hf = *(*int64)(unsafe.Add(a, uint32(P)+8))
	eZ = *(*float64)(unsafe.Add(a, uint32(aq)))
	e0 = *(*float64)(unsafe.Add(a, uint32(P)))
	aT = base.B2i32(hf == 1) & base.F64_eq(eZ, e0)
p:
	m.G0 = l + 32
	if aT != 0 {
		goto a
	}
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bl
	cQ = 4670232813583204352
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cQ
	hk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	ar = b + 592
	Q = b + 576
	dP = m.G0
	n = dP - 32
	m.G0 = n
	cR = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if cR != bl {
		goto T
	}
	hm = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	e3 = *(*float64)(unsafe.Add(a, uint32(ar)))
	e4 = *(*float64)(unsafe.Add(a, uint32(Q)))
	aU = base.B2i32(hm == 1) & base.F64_eq(e3, e4)
q:
	m.G0 = n + 32
	if aU != 0 {
		goto a
	}
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bm
	cS = 4674736413210574848
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cS
	hr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	as = b + 560
	R = b + 544
	dR = m.G0
	o = dR - 32
	m.G0 = o
	cT = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if cT != bm {
		goto U
	}
	ht = *(*int64)(unsafe.Add(a, uint32(R)+8))
	e7 = *(*float64)(unsafe.Add(a, uint32(as)))
	e8 = *(*float64)(unsafe.Add(a, uint32(R)))
	aV = base.B2i32(ht == 1) & base.F64_eq(e7, e8)
r:
	m.G0 = o + 32
	if aV != 0 {
		goto a
	}
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bn
	cU = 4679240012837945344
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cU
	hy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	at = b + 528
	S = b + 512
	dT = m.G0
	p = dT - 32
	m.G0 = p
	cV = *(*int64)(unsafe.Add(a, uint32(at)+8))
	if cV != bn {
		goto V
	}
	hA = *(*int64)(unsafe.Add(a, uint32(S)+8))
	fb = *(*float64)(unsafe.Add(a, uint32(at)))
	fc = *(*float64)(unsafe.Add(a, uint32(S)))
	aW = base.B2i32(hA == 1) & base.F64_eq(fb, fc)
s:
	m.G0 = p + 32
	if aW != 0 {
		goto a
	}
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bo
	cW = 4683743612465315840
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cW
	hF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bo
	au = b + 496
	T = b + 480
	dV = m.G0
	q = dV - 32
	m.G0 = q
	cX = *(*int64)(unsafe.Add(a, uint32(au)+8))
	if cX != bo {
		goto W
	}
	hH = *(*int64)(unsafe.Add(a, uint32(T)+8))
	ff = *(*float64)(unsafe.Add(a, uint32(au)))
	fg = *(*float64)(unsafe.Add(a, uint32(T)))
	aX = base.B2i32(hH == 1) & base.F64_eq(ff, fg)
t:
	m.G0 = q + 32
	if aX != 0 {
		goto a
	}
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bp
	cY = 4688247212092686336
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cY
	hM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	av = b + 464
	U = b + 448
	dX = m.G0
	r = dX - 32
	m.G0 = r
	cZ = *(*int64)(unsafe.Add(a, uint32(av)+8))
	if cZ != bp {
		goto X
	}
	hO = *(*int64)(unsafe.Add(a, uint32(U)+8))
	fj = *(*float64)(unsafe.Add(a, uint32(av)))
	fk = *(*float64)(unsafe.Add(a, uint32(U)))
	aY = base.B2i32(hO == 1) & base.F64_eq(fj, fk)
u:
	m.G0 = r + 32
	if aY != 0 {
		goto a
	}
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bq
	c0 = 4692750811720056832
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c0
	hT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	aw = b + 432
	V = b + 416
	dZ = m.G0
	s = dZ - 32
	m.G0 = s
	c1 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if c1 != bq {
		goto Y
	}
	hV = *(*int64)(unsafe.Add(a, uint32(V)+8))
	fn = *(*float64)(unsafe.Add(a, uint32(aw)))
	fo = *(*float64)(unsafe.Add(a, uint32(V)))
	aZ = base.B2i32(hV == 1) & base.F64_eq(fn, fo)
v:
	m.G0 = s + 32
	if aZ != 0 {
		goto a
	}
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = br
	c2 = 4697254411347427328
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c2
	h0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = br
	ax = b + 400
	W = b + 384
	d1 = m.G0
	t = d1 - 32
	m.G0 = t
	c3 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	if c3 != br {
		goto Z
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	fr = *(*float64)(unsafe.Add(a, uint32(ax)))
	fs = *(*float64)(unsafe.Add(a, uint32(W)))
	a0 = base.B2i32(h2 == 1) & base.F64_eq(fr, fs)
w:
	m.G0 = t + 32
	if a0 != 0 {
		goto a
	}
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bs
	c4 = 4701758010974797824
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c4
	h7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	ay = b + 368
	X = b + 352
	d3 = m.G0
	u = d3 - 32
	m.G0 = u
	c5 = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	if c5 != bs {
		goto aa
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(X)+8))
	fv = *(*float64)(unsafe.Add(a, uint32(ay)))
	fw = *(*float64)(unsafe.Add(a, uint32(X)))
	a1 = base.B2i32(h9 == 1) & base.F64_eq(fv, fw)
x:
	m.G0 = u + 32
	if a1 != 0 {
		goto a
	}
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bt
	c6 = 4706261610602168320
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c6
	ie = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bt
	az = b + 304
	Y = b + 288
	d5 = m.G0
	v = d5 - 32
	m.G0 = v
	c7 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if c7 != bt {
		goto ab
	}
	ih = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	fz = *(*float64)(unsafe.Add(a, uint32(az)))
	fA = *(*float64)(unsafe.Add(a, uint32(Y)))
	a2 = base.B2i32(ih == 1) & base.F64_eq(fz, fA)
y:
	m.G0 = v + 32
	if a2 != 0 {
		goto d
	}
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bu
	c8 = 4710765210229538816
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c8
	im = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	aA = b + 272
	Z = b + 256
	d7 = m.G0
	w = d7 - 32
	m.G0 = w
	c9 = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	if c9 != bu {
		goto ac
	}
	io = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	fD = *(*float64)(unsafe.Add(a, uint32(aA)))
	fE = *(*float64)(unsafe.Add(a, uint32(Z)))
	a3 = base.B2i32(io == 1) & base.F64_eq(fD, fE)
z:
	m.G0 = w + 32
	if a3 != 0 {
		goto d
	}
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bv
	da = 4715268809856909312
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = da
	it = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	aB = b + 240
	aa = b + 224
	d9 = m.G0
	x = d9 - 32
	m.G0 = x
	db = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if db != bv {
		goto ad
	}
	iv = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	fH = *(*float64)(unsafe.Add(a, uint32(aB)))
	fI = *(*float64)(unsafe.Add(a, uint32(aa)))
	a4 = base.B2i32(iv == 1) & base.F64_eq(fH, fI)
A:
	m.G0 = x + 32
	if a4 != 0 {
		goto d
	}
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bw
	dc = 4719772409484279808
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dc
	iA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bw
	aC = b + 208
	ab = b + 192
	eb = m.G0
	y = eb - 32
	m.G0 = y
	dd = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	if dd != bw {
		goto ae
	}
	iC = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	fL = *(*float64)(unsafe.Add(a, uint32(aC)))
	fM = *(*float64)(unsafe.Add(a, uint32(ab)))
	a5 = base.B2i32(iC == 1) & base.F64_eq(fL, fM)
B:
	m.G0 = y + 32
	if a5 != 0 {
		goto d
	}
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bx
	de = 4724276009111650304
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = de
	iH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	aD = b + 176
	ac = b + 160
	ed = m.G0
	z = ed - 32
	m.G0 = z
	df = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	if df != bx {
		goto af
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	fP = *(*float64)(unsafe.Add(a, uint32(aD)))
	fQ = *(*float64)(unsafe.Add(a, uint32(ac)))
	a6 = base.B2i32(iJ == 1) & base.F64_eq(fP, fQ)
C:
	m.G0 = z + 32
	if a6 != 0 {
		goto e
	}
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = by
	dg = 4728779608739020800
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dg
	iO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	aE = b + 144
	ad = b + 128
	ef = m.G0
	A = ef - 32
	m.G0 = A
	dh = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	if dh != by {
		goto ag
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	fT = *(*float64)(unsafe.Add(a, uint32(aE)))
	fU = *(*float64)(unsafe.Add(a, uint32(ad)))
	a7 = base.B2i32(iQ == 1) & base.F64_eq(fT, fU)
D:
	m.G0 = A + 32
	if a7 != 0 {
		goto e
	}
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bz
	di = 4733283208366391296
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = di
	iV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	aF = b + 112
	ae = b + 96
	eh = m.G0
	B = eh - 32
	m.G0 = B
	dj = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	if dj != bz {
		goto ah
	}
	iX = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	fX = *(*float64)(unsafe.Add(a, uint32(aF)))
	fY = *(*float64)(unsafe.Add(a, uint32(ae)))
	a8 = base.B2i32(iX == 1) & base.F64_eq(fX, fY)
E:
	m.G0 = B + 32
	if a8 != 0 {
		goto e
	}
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bA
	dk = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dk
	i2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	aG = b + 80
	af = b + 64
	ej = m.G0
	C = ej - 32
	m.G0 = C
	dl = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	if dl != bA {
		goto ai
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	f1 = *(*float64)(unsafe.Add(a, uint32(aG)))
	f2 = *(*float64)(unsafe.Add(a, uint32(af)))
	a9 = base.B2i32(i4 == 1) & base.F64_eq(f1, f2)
F:
	m.G0 = C + 32
	if a9 != 0 {
		goto e
	}
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bB
	dm = 4742290407621132288
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dm
	i9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	aH = b + 48
	cs = 32
	ag = b + cs
	el = m.G0
	D = el - cs
	m.G0 = D
	dn = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	if dn != bB {
		goto aj
	}
	jb = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	f5 = *(*float64)(unsafe.Add(a, uint32(aH)))
	f6 = *(*float64)(unsafe.Add(a, uint32(ag)))
	ba = base.B2i32(jb == 1) & base.F64_eq(f5, f6)
G:
	m.G0 = D + 32
	if ba == 0 {
		goto ak
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto c
H:
	aJ = base.I32_trunc_sat_f64_u(aI)
	E = base.I32_wrap_i64(cv)
	dt = base.B2i32(E != 1)
	if E != 1 {
		goto al
	}
	if aJ == 1 {
		goto b
	}
al:
	if E != 1 {
		goto am
	}
	if aJ == 2 {
		goto b
	}
am:
	du = base.B2i32(E != 1)
	if E != 1 {
		goto an
	}
	if aJ == 4 {
		goto b
	}
an:
	if E != 1 {
		goto f
	}
	if aJ == 8 {
		goto b
	}
	goto f
J:
	bC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bD = base.I32_wrap_i64(cx)
	if bD&-129 != 67 {
		goto ao
	}
	if bC&-129 == 67 {
		ge = *(*int64)(unsafe.Add(a, uint32(ah)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = ge
		gf = *(*int64)(unsafe.Add(a, uint32(ah)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = gf
		gg = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(c))) = gg
		gh = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = gh
		dw = Fn2594(m, c+16, c)
		a = m.M
		aK = dw
		goto g
	}
ao:
	if bD != bC {
		aK = 0
		goto g
	}
	er = *(*float64)(unsafe.Add(a, uint32(ah)))
	es = *(*float64)(unsafe.Add(a, uint32(F)))
	aK = base.B2i32(base.I32_trunc_sat_f64_u(er) == base.I32_trunc_sat_f64_u(es))
	goto g
ak:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto c
a:
	jg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jg != 1 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	f9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(f9, float64(5000))
	goto c
K:
	bE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bF = base.I32_wrap_i64(cz)
	if bF&-129 != 67 {
		goto aq
	}
	if bE&-129 == 67 {
		gl = *(*int64)(unsafe.Add(a, uint32(ai)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = gl
		gm = *(*int64)(unsafe.Add(a, uint32(ai)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = gm
		gn = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(d))) = gn
		gp = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = gp
		dy = Fn2594(m, d+16, d)
		a = m.M
		aL = dy
		goto h
	}
aq:
	if bF != bE {
		aL = 0
		goto h
	}
	ev = *(*float64)(unsafe.Add(a, uint32(ai)))
	ew = *(*float64)(unsafe.Add(a, uint32(G)))
	aL = base.B2i32(base.I32_trunc_sat_f64_u(ev) == base.I32_trunc_sat_f64_u(ew))
	goto h
L:
	bG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bH = base.I32_wrap_i64(cB)
	if bH&-129 != 67 {
		goto ar
	}
	if bG&-129 == 67 {
		gt = *(*int64)(unsafe.Add(a, uint32(aj)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = gt
		gu = *(*int64)(unsafe.Add(a, uint32(aj)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = gu
		gv = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(e))) = gv
		gw = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = gw
		dA = Fn2594(m, e+16, e)
		a = m.M
		aM = dA
		goto i
	}
ar:
	if bH != bG {
		aM = 0
		goto i
	}
	ez = *(*float64)(unsafe.Add(a, uint32(aj)))
	eA = *(*float64)(unsafe.Add(a, uint32(H)))
	aM = base.B2i32(base.I32_trunc_sat_f64_u(ez) == base.I32_trunc_sat_f64_u(eA))
	goto i
M:
	bI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bJ = base.I32_wrap_i64(cD)
	if bJ&-129 != 67 {
		goto as
	}
	if bI&-129 == 67 {
		gA = *(*int64)(unsafe.Add(a, uint32(ak)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = gA
		gB = *(*int64)(unsafe.Add(a, uint32(ak)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = gB
		gC = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(f))) = gC
		gD = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = gD
		dC = Fn2594(m, f+16, f)
		a = m.M
		aN = dC
		goto j
	}
as:
	if bJ != bI {
		aN = 0
		goto j
	}
	eD = *(*float64)(unsafe.Add(a, uint32(ak)))
	eE = *(*float64)(unsafe.Add(a, uint32(I)))
	aN = base.B2i32(base.I32_trunc_sat_f64_u(eD) == base.I32_trunc_sat_f64_u(eE))
	goto j
N:
	bK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bL = base.I32_wrap_i64(cF)
	if bL&-129 != 67 {
		goto at
	}
	if bK&-129 == 67 {
		gH = *(*int64)(unsafe.Add(a, uint32(al)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = gH
		gI = *(*int64)(unsafe.Add(a, uint32(al)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = gI
		gJ = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(g))) = gJ
		gK = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = gK
		dE = Fn2594(m, g+16, g)
		a = m.M
		aO = dE
		goto k
	}
at:
	if bL != bK {
		aO = 0
		goto k
	}
	eH = *(*float64)(unsafe.Add(a, uint32(al)))
	eI = *(*float64)(unsafe.Add(a, uint32(J)))
	aO = base.B2i32(base.I32_trunc_sat_f64_u(eH) == base.I32_trunc_sat_f64_u(eI))
	goto k
O:
	bM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bN = base.I32_wrap_i64(cH)
	if bN&-129 != 67 {
		goto au
	}
	if bM&-129 == 67 {
		gO = *(*int64)(unsafe.Add(a, uint32(am)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = gO
		gP = *(*int64)(unsafe.Add(a, uint32(am)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = gP
		gQ = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(h))) = gQ
		gR = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = gR
		dG = Fn2594(m, h+16, h)
		a = m.M
		aP = dG
		goto l
	}
au:
	if bN != bM {
		aP = 0
		goto l
	}
	eL = *(*float64)(unsafe.Add(a, uint32(am)))
	eM = *(*float64)(unsafe.Add(a, uint32(K)))
	aP = base.B2i32(base.I32_trunc_sat_f64_u(eL) == base.I32_trunc_sat_f64_u(eM))
	goto l
P:
	bO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bP = base.I32_wrap_i64(cJ)
	if bP&-129 != 67 {
		goto av
	}
	if bO&-129 == 67 {
		gV = *(*int64)(unsafe.Add(a, uint32(an)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = gV
		gW = *(*int64)(unsafe.Add(a, uint32(an)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = gW
		gX = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(i))) = gX
		gY = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = gY
		dI = Fn2594(m, i+16, i)
		a = m.M
		aQ = dI
		goto m
	}
av:
	if bP != bO {
		aQ = 0
		goto m
	}
	eP = *(*float64)(unsafe.Add(a, uint32(an)))
	eQ = *(*float64)(unsafe.Add(a, uint32(L)))
	aQ = base.B2i32(base.I32_trunc_sat_f64_u(eP) == base.I32_trunc_sat_f64_u(eQ))
	goto m
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bR = base.I32_wrap_i64(cL)
	if bR&-129 != 67 {
		goto aw
	}
	if bQ&-129 == 67 {
		g2 = *(*int64)(unsafe.Add(a, uint32(ao)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = g2
		g3 = *(*int64)(unsafe.Add(a, uint32(ao)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = g3
		g4 = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(j))) = g4
		g5 = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = g5
		dK = Fn2594(m, j+16, j)
		a = m.M
		aR = dK
		goto n
	}
aw:
	if bR != bQ {
		aR = 0
		goto n
	}
	eT = *(*float64)(unsafe.Add(a, uint32(ao)))
	eU = *(*float64)(unsafe.Add(a, uint32(N)))
	aR = base.B2i32(base.I32_trunc_sat_f64_u(eT) == base.I32_trunc_sat_f64_u(eU))
	goto n
R:
	bS = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bT = base.I32_wrap_i64(cN)
	if bT&-129 != 67 {
		goto ax
	}
	if bS&-129 == 67 {
		g9 = *(*int64)(unsafe.Add(a, uint32(ap)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = g9
		ha = *(*int64)(unsafe.Add(a, uint32(ap)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = ha
		hb = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(k))) = hb
		hc = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = hc
		dM = Fn2594(m, k+16, k)
		a = m.M
		aS = dM
		goto o
	}
ax:
	if bT != bS {
		aS = 0
		goto o
	}
	eX = *(*float64)(unsafe.Add(a, uint32(ap)))
	eY = *(*float64)(unsafe.Add(a, uint32(O)))
	aS = base.B2i32(base.I32_trunc_sat_f64_u(eX) == base.I32_trunc_sat_f64_u(eY))
	goto o
S:
	bU = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bV = base.I32_wrap_i64(cP)
	if bV&-129 != 67 {
		goto ay
	}
	if bU&-129 == 67 {
		hg = *(*int64)(unsafe.Add(a, uint32(aq)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = hg
		hh = *(*int64)(unsafe.Add(a, uint32(aq)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = hh
		hi = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(l))) = hi
		hj = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = hj
		dO = Fn2594(m, l+16, l)
		a = m.M
		aT = dO
		goto p
	}
ay:
	if bV != bU {
		aT = 0
		goto p
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(aq)))
	e2 = *(*float64)(unsafe.Add(a, uint32(P)))
	aT = base.B2i32(base.I32_trunc_sat_f64_u(e1) == base.I32_trunc_sat_f64_u(e2))
	goto p
T:
	bW = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bX = base.I32_wrap_i64(cR)
	if bX&-129 != 67 {
		goto az
	}
	if bW&-129 == 67 {
		hn = *(*int64)(unsafe.Add(a, uint32(ar)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = hn
		ho = *(*int64)(unsafe.Add(a, uint32(ar)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = ho
		hp = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(n))) = hp
		hq = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = hq
		dQ = Fn2594(m, n+16, n)
		a = m.M
		aU = dQ
		goto q
	}
az:
	if bX != bW {
		aU = 0
		goto q
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(ar)))
	e6 = *(*float64)(unsafe.Add(a, uint32(Q)))
	aU = base.B2i32(base.I32_trunc_sat_f64_u(e5) == base.I32_trunc_sat_f64_u(e6))
	goto q
U:
	bY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bZ = base.I32_wrap_i64(cT)
	if bZ&-129 != 67 {
		goto aA
	}
	if bY&-129 == 67 {
		hu = *(*int64)(unsafe.Add(a, uint32(as)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = hu
		hv = *(*int64)(unsafe.Add(a, uint32(as)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = hv
		hw = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(o))) = hw
		hx = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = hx
		dS = Fn2594(m, o+16, o)
		a = m.M
		aV = dS
		goto r
	}
aA:
	if bZ != bY {
		aV = 0
		goto r
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(as)))
	fa = *(*float64)(unsafe.Add(a, uint32(R)))
	aV = base.B2i32(base.I32_trunc_sat_f64_u(e9) == base.I32_trunc_sat_f64_u(fa))
	goto r
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b1 = base.I32_wrap_i64(cV)
	if b1&-129 != 67 {
		goto aB
	}
	if b0&-129 == 67 {
		hB = *(*int64)(unsafe.Add(a, uint32(at)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = hB
		hC = *(*int64)(unsafe.Add(a, uint32(at)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = hC
		hD = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(p))) = hD
		hE = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = hE
		dU = Fn2594(m, p+16, p)
		a = m.M
		aW = dU
		goto s
	}
aB:
	if b1 != b0 {
		aW = 0
		goto s
	}
	fd = *(*float64)(unsafe.Add(a, uint32(at)))
	fe = *(*float64)(unsafe.Add(a, uint32(S)))
	aW = base.B2i32(base.I32_trunc_sat_f64_u(fd) == base.I32_trunc_sat_f64_u(fe))
	goto s
W:
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	b3 = base.I32_wrap_i64(cX)
	if b3&-129 != 67 {
		goto aC
	}
	if b2&-129 == 67 {
		hI = *(*int64)(unsafe.Add(a, uint32(au)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = hI
		hJ = *(*int64)(unsafe.Add(a, uint32(au)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = hJ
		hK = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(q))) = hK
		hL = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = hL
		dW = Fn2594(m, q+16, q)
		a = m.M
		aX = dW
		goto t
	}
aC:
	if b3 != b2 {
		aX = 0
		goto t
	}
	fh = *(*float64)(unsafe.Add(a, uint32(au)))
	fi = *(*float64)(unsafe.Add(a, uint32(T)))
	aX = base.B2i32(base.I32_trunc_sat_f64_u(fh) == base.I32_trunc_sat_f64_u(fi))
	goto t
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b5 = base.I32_wrap_i64(cZ)
	if b5&-129 != 67 {
		goto aD
	}
	if b4&-129 == 67 {
		hP = *(*int64)(unsafe.Add(a, uint32(av)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = hP
		hQ = *(*int64)(unsafe.Add(a, uint32(av)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = hQ
		hR = *(*int64)(unsafe.Add(a, uint32(U)))
		*(*int64)(unsafe.Add(a, uint32(r))) = hR
		hS = *(*int64)(unsafe.Add(a, uint32(U)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = hS
		dY = Fn2594(m, r+16, r)
		a = m.M
		aY = dY
		goto u
	}
aD:
	if b5 != b4 {
		aY = 0
		goto u
	}
	fl = *(*float64)(unsafe.Add(a, uint32(av)))
	fm = *(*float64)(unsafe.Add(a, uint32(U)))
	aY = base.B2i32(base.I32_trunc_sat_f64_u(fl) == base.I32_trunc_sat_f64_u(fm))
	goto u
Y:
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b7 = base.I32_wrap_i64(c1)
	if b7&-129 != 67 {
		goto aE
	}
	if b6&-129 == 67 {
		hW = *(*int64)(unsafe.Add(a, uint32(aw)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = hW
		hX = *(*int64)(unsafe.Add(a, uint32(aw)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = hX
		hY = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(s))) = hY
		hZ = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = hZ
		d0 = Fn2594(m, s+16, s)
		a = m.M
		aZ = d0
		goto v
	}
aE:
	if b7 != b6 {
		aZ = 0
		goto v
	}
	fp = *(*float64)(unsafe.Add(a, uint32(aw)))
	fq = *(*float64)(unsafe.Add(a, uint32(V)))
	aZ = base.B2i32(base.I32_trunc_sat_f64_u(fp) == base.I32_trunc_sat_f64_u(fq))
	goto v
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	b9 = base.I32_wrap_i64(c3)
	if b9&-129 != 67 {
		goto aF
	}
	if b8&-129 == 67 {
		h3 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = h3
		h4 = *(*int64)(unsafe.Add(a, uint32(ax)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = h4
		h5 = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(t))) = h5
		h6 = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = h6
		d2 = Fn2594(m, t+16, t)
		a = m.M
		a0 = d2
		goto w
	}
aF:
	if b9 != b8 {
		a0 = 0
		goto w
	}
	ft = *(*float64)(unsafe.Add(a, uint32(ax)))
	fu = *(*float64)(unsafe.Add(a, uint32(W)))
	a0 = base.B2i32(base.I32_trunc_sat_f64_u(ft) == base.I32_trunc_sat_f64_u(fu))
	goto w
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cb = base.I32_wrap_i64(c5)
	if cb&-129 != 67 {
		goto aG
	}
	if ca&-129 == 67 {
		ia = *(*int64)(unsafe.Add(a, uint32(ay)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+24)) = ia
		ib = *(*int64)(unsafe.Add(a, uint32(ay)))
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = ib
		ic = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(u))) = ic
		id = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = id
		d4 = Fn2594(m, u+16, u)
		a = m.M
		a1 = d4
		goto x
	}
aG:
	if cb != ca {
		a1 = 0
		goto x
	}
	fx = *(*float64)(unsafe.Add(a, uint32(ay)))
	fy = *(*float64)(unsafe.Add(a, uint32(X)))
	a1 = base.B2i32(base.I32_trunc_sat_f64_u(fx) == base.I32_trunc_sat_f64_u(fy))
	goto x
ab:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cd = base.I32_wrap_i64(c7)
	if cd&-129 != 67 {
		goto aH
	}
	if cc&-129 == 67 {
		ii = *(*int64)(unsafe.Add(a, uint32(az)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+24)) = ii
		ij = *(*int64)(unsafe.Add(a, uint32(az)))
		*(*int64)(unsafe.Add(a, uint32(v)+16)) = ij
		ik = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(v))) = ik
		il = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = il
		d6 = Fn2594(m, v+16, v)
		a = m.M
		a2 = d6
		goto y
	}
aH:
	if cd != cc {
		a2 = 0
		goto y
	}
	fB = *(*float64)(unsafe.Add(a, uint32(az)))
	fC = *(*float64)(unsafe.Add(a, uint32(Y)))
	a2 = base.B2i32(base.I32_trunc_sat_f64_u(fB) == base.I32_trunc_sat_f64_u(fC))
	goto y
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cf = base.I32_wrap_i64(c9)
	if cf&-129 != 67 {
		goto aI
	}
	if ce&-129 == 67 {
		ip = *(*int64)(unsafe.Add(a, uint32(aA)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+24)) = ip
		iq = *(*int64)(unsafe.Add(a, uint32(aA)))
		*(*int64)(unsafe.Add(a, uint32(w)+16)) = iq
		ir = *(*int64)(unsafe.Add(a, uint32(Z)))
		*(*int64)(unsafe.Add(a, uint32(w))) = ir
		is = *(*int64)(unsafe.Add(a, uint32(Z)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = is
		d8 = Fn2594(m, w+16, w)
		a = m.M
		a3 = d8
		goto z
	}
aI:
	if cf != ce {
		a3 = 0
		goto z
	}
	fF = *(*float64)(unsafe.Add(a, uint32(aA)))
	fG = *(*float64)(unsafe.Add(a, uint32(Z)))
	a3 = base.B2i32(base.I32_trunc_sat_f64_u(fF) == base.I32_trunc_sat_f64_u(fG))
	goto z
ad:
	cg = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ch = base.I32_wrap_i64(db)
	if ch&-129 != 67 {
		goto aJ
	}
	if cg&-129 == 67 {
		iw = *(*int64)(unsafe.Add(a, uint32(aB)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+24)) = iw
		ix = *(*int64)(unsafe.Add(a, uint32(aB)))
		*(*int64)(unsafe.Add(a, uint32(x)+16)) = ix
		iy = *(*int64)(unsafe.Add(a, uint32(aa)))
		*(*int64)(unsafe.Add(a, uint32(x))) = iy
		iz = *(*int64)(unsafe.Add(a, uint32(aa)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = iz
		ea = Fn2594(m, x+16, x)
		a = m.M
		a4 = ea
		goto A
	}
aJ:
	if ch != cg {
		a4 = 0
		goto A
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(aB)))
	fK = *(*float64)(unsafe.Add(a, uint32(aa)))
	a4 = base.B2i32(base.I32_trunc_sat_f64_u(fJ) == base.I32_trunc_sat_f64_u(fK))
	goto A
ae:
	ci = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cj = base.I32_wrap_i64(dd)
	if cj&-129 != 67 {
		goto aK
	}
	if ci&-129 == 67 {
		iD = *(*int64)(unsafe.Add(a, uint32(aC)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = iD
		iE = *(*int64)(unsafe.Add(a, uint32(aC)))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = iE
		iF = *(*int64)(unsafe.Add(a, uint32(ab)))
		*(*int64)(unsafe.Add(a, uint32(y))) = iF
		iG = *(*int64)(unsafe.Add(a, uint32(ab)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = iG
		ec = Fn2594(m, y+16, y)
		a = m.M
		a5 = ec
		goto B
	}
aK:
	if cj != ci {
		a5 = 0
		goto B
	}
	fN = *(*float64)(unsafe.Add(a, uint32(aC)))
	fO = *(*float64)(unsafe.Add(a, uint32(ab)))
	a5 = base.B2i32(base.I32_trunc_sat_f64_u(fN) == base.I32_trunc_sat_f64_u(fO))
	goto B
af:
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cl = base.I32_wrap_i64(df)
	if cl&-129 != 67 {
		goto aL
	}
	if ck&-129 == 67 {
		iK = *(*int64)(unsafe.Add(a, uint32(aD)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = iK
		iL = *(*int64)(unsafe.Add(a, uint32(aD)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = iL
		iM = *(*int64)(unsafe.Add(a, uint32(ac)))
		*(*int64)(unsafe.Add(a, uint32(z))) = iM
		iN = *(*int64)(unsafe.Add(a, uint32(ac)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = iN
		ee = Fn2594(m, z+16, z)
		a = m.M
		a6 = ee
		goto C
	}
aL:
	if cl != ck {
		a6 = 0
		goto C
	}
	fR = *(*float64)(unsafe.Add(a, uint32(aD)))
	fS = *(*float64)(unsafe.Add(a, uint32(ac)))
	a6 = base.B2i32(base.I32_trunc_sat_f64_u(fR) == base.I32_trunc_sat_f64_u(fS))
	goto C
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cn = base.I32_wrap_i64(dh)
	if cn&-129 != 67 {
		goto aM
	}
	if cm&-129 == 67 {
		iR = *(*int64)(unsafe.Add(a, uint32(aE)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+24)) = iR
		iS = *(*int64)(unsafe.Add(a, uint32(aE)))
		*(*int64)(unsafe.Add(a, uint32(A)+16)) = iS
		iT = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(A))) = iT
		iU = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = iU
		eg = Fn2594(m, A+16, A)
		a = m.M
		a7 = eg
		goto D
	}
aM:
	if cn != cm {
		a7 = 0
		goto D
	}
	fV = *(*float64)(unsafe.Add(a, uint32(aE)))
	fW = *(*float64)(unsafe.Add(a, uint32(ad)))
	a7 = base.B2i32(base.I32_trunc_sat_f64_u(fV) == base.I32_trunc_sat_f64_u(fW))
	goto D
ah:
	co = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cp = base.I32_wrap_i64(dj)
	if cp&-129 != 67 {
		goto aN
	}
	if co&-129 == 67 {
		iY = *(*int64)(unsafe.Add(a, uint32(aF)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+24)) = iY
		iZ = *(*int64)(unsafe.Add(a, uint32(aF)))
		*(*int64)(unsafe.Add(a, uint32(B)+16)) = iZ
		i0 = *(*int64)(unsafe.Add(a, uint32(ae)))
		*(*int64)(unsafe.Add(a, uint32(B))) = i0
		i1 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = i1
		ei = Fn2594(m, B+16, B)
		a = m.M
		a8 = ei
		goto E
	}
aN:
	if cp != co {
		a8 = 0
		goto E
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(aF)))
	f0 = *(*float64)(unsafe.Add(a, uint32(ae)))
	a8 = base.B2i32(base.I32_trunc_sat_f64_u(fZ) == base.I32_trunc_sat_f64_u(f0))
	goto E
ai:
	cq = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cr = base.I32_wrap_i64(dl)
	if cr&-129 != 67 {
		goto aO
	}
	if cq&-129 == 67 {
		i5 = *(*int64)(unsafe.Add(a, uint32(aG)+8))
		*(*int64)(unsafe.Add(a, uint32(C)+24)) = i5
		i6 = *(*int64)(unsafe.Add(a, uint32(aG)))
		*(*int64)(unsafe.Add(a, uint32(C)+16)) = i6
		i7 = *(*int64)(unsafe.Add(a, uint32(af)))
		*(*int64)(unsafe.Add(a, uint32(C))) = i7
		i8 = *(*int64)(unsafe.Add(a, uint32(af)+8))
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = i8
		ek = Fn2594(m, C+16, C)
		a = m.M
		a9 = ek
		goto F
	}
aO:
	if cr != cq {
		a9 = 0
		goto F
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(aG)))
	f4 = *(*float64)(unsafe.Add(a, uint32(af)))
	a9 = base.B2i32(base.I32_trunc_sat_f64_u(f3) == base.I32_trunc_sat_f64_u(f4))
	goto F
aj:
	ct = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cu = base.I32_wrap_i64(dn)
	if cu&-129 != 67 {
		goto aP
	}
	if ct&-129 == 67 {
		jc = *(*int64)(unsafe.Add(a, uint32(aH)+8))
		*(*int64)(unsafe.Add(a, uint32(D)+24)) = jc
		jd = *(*int64)(unsafe.Add(a, uint32(aH)))
		*(*int64)(unsafe.Add(a, uint32(D)+16)) = jd
		je = *(*int64)(unsafe.Add(a, uint32(ag)))
		*(*int64)(unsafe.Add(a, uint32(D))) = je
		jf = *(*int64)(unsafe.Add(a, uint32(ag)+8))
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = jf
		em = Fn2594(m, D+16, D)
		a = m.M
		ba = em
		goto G
	}
aP:
	if cu != ct {
		ba = 0
		goto G
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(aH)))
	f8 = *(*float64)(unsafe.Add(a, uint32(ag)))
	ba = base.B2i32(base.I32_trunc_sat_f64_u(f7) == base.I32_trunc_sat_f64_u(f8))
	goto G
ap:
	do = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = do
	dp = 4662219572839972864
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dp
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = do
	Fn1501(m, l0, b+336, b+320)
	a = m.M
	en = m.ExcPending
	if en == 0 {
		goto c
	}
aQ:
	return
I:
	dq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dq
	dr = 4643000109586448384
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dr
	jk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jl
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dq
	Fn1501(m, l0, b+16, b)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto aQ
	}
	goto c
	goto c
}
func Fn242(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, av, aw, ax, ay, az, aA, aB, aC, s, aD, aE, aF, H, aG, aH int64
	var aI, aJ, aK, aL, I, J, l, K, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, L, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, t, N, bq, br, O, bs, bt, bu, bv, bw, bx, by, P, bz, bA int64
	var n, bB, bC, u, bD, bE, Q, v, bF, bG, bH, bI, R, S, bJ, bK int64
	var bL, T, bM, bN, U, V, W, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, w, b1, b2, b3, b4, X int64
	var b5, b, b6, b7, o, f, b8, b9, ca, cb, d, p, cc, cd, Y, Z int32
	var ce, cf, cg, ch, ci, aa, ab, cj, ac, ck, q, ad, x, cl, cm, cn int32
	var i, g, co, e, ae, af, cp, j, cq, cr, cs, ag, ct, ah, ai, cu int32
	var cv, cw, cx, y, cy, aj, h, cz, cA, ak, cB, al, am, cC, cD, cE int32
	var z, cF, cG, cH, cI, an, cJ, ao, cK, ap, aq, cL, cM, cN int32
	var k, A, B, ar, cO, cP, C, as, cQ, cR, cS, cT, cU, D, r, at float64
	var E, F, G, cV, cW, cX, au float64
	_, _ = b8, b9
	c = 0
	b5 = m.G0
	b = b5 - 880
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ay
	Fn2612(m, b+816, b+656, 87824, 1400912)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aC
	Fn2612(m, b+864, b+640, 87784, 1400984)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	aD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aD
	k = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if s != 1 {
		goto s
	}
	if base.F64_eq(k, float64(15)) != 0 {
		goto b
	}
	if base.F64_eq(k, float64(0)) != 0 {
		goto b
	}
	if base.F64_eq(k, float64(11)) != 0 {
		goto i
	}
	if base.F64_eq(k, float64(5)) != 0 {
		goto j
	}
c:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bI
	Fn69(m, b+864, l1, b+448, b+432)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	R = 37
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = R
	G = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = G
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	h = aj + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2624)))
	cV = *(*float64)(unsafe.Add(a, uint32(h)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	bL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bL
	Fn226(m, b+752, b+416, b+400)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))) = cW
	T = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto d
	}
	cA = 0
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	if ak == cA {
		goto d
	}
	if uint32(l1) < uint32(ak) {
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, _consts[8]))
	al = int32(uint32(l1) >> 5)
	am = cB + al&134217472 + al&224
	bM = *(*int64)(unsafe.Add(a, uint32(am)))
	bN = *(*int64)(unsafe.Add(a, uint32(am)+16))
	if bM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bN^-1) == 0 {
		goto d
	}
t:
	cC = *(*int32)(unsafe.Add(a, _consts[9]))
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(l1)>>9)))) = uint8(cD)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	U = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = G
	W = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2624)))
	cX = *(*float64)(unsafe.Add(a, uint32(h)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cX
	bO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bQ
	Fn768(m, b+848, l1, b+384, b+368, b+352)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	z = aj
k:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	Fn2612(m, b+864, b+48, 87904, 1463480)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bW
	cG = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if cG == 0 {
		goto u
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	Fn1531(m, b+784, b+32, 87976, b+16, 1463552, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+848))
	w = int64(*(*uint32)(unsafe.Add(a, uint32(b)+856)))
	if w != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(au) != 0 {
		goto l
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	Fn243(m, b+816, l1, b)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
e:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 880
	return
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(y))) = v
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(q)
	if q == 0 {
		goto c
	}
	ad = b + 760
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = A
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2048)))
	C = *(*float64)(unsafe.Add(a, uint32(d)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = base.I64_extend_i32_u(x) & 255
	if 1 < uint32((x+-1)&255) {
		goto v
	}
	as = float64(0)
	if base.F64_gt(C, as)|base.F64_lt(C, as) == 1 {
		goto m
	}
n:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bE
	Fn228(m, b+864, l1, b+464)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = A
	cx = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2048)) = uint8(cx)
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+2040)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Q
	v = 2
	y = ad
	goto f
w:
	ac = base.I32_wrap_i64(H)
	if ac&-129 != 67 {
		goto o
	}
	if p&127 != 67 {
		goto o
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bj
	ck = Fn2594(m, b+608, b+592)
	a = m.M
	q = ck
	goto g
i:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	Fn2612(m, b+800, b+336, 87904, 1404512)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	Fn2612(m, b+768, b+320, 68448, 1404584)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	Fn2612(m, b+752, b+304, 69848, 1404656)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	Fn2612(m, b+720, b+288, 68440, 1404728)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = aa + l1
	cP = *(*float64)(unsafe.Add(a, uint32(ab)+2584))
	L = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+2592)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cP
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	bb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	Fn767(m, b+848, l1, b+272, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	z = aa
	goto k
b:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	Fn2612(m, b+800, b+176, 87904, 1404368)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	Fn2612(m, b+768, b+160, 68448, 1404440)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l1)
	I = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = Y + l1
	cO = *(*float64)(unsafe.Add(a, uint32(Z)+2584))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+2592)))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cO
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	aS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	Fn767(m, b+848, l1, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	z = Y
	goto k
j:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aF
	Fn233(m, b+864, l1, b+624)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	A = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	d = cb + l1
	B = *(*float64)(unsafe.Add(a, uint32(d)+2008))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = base.I64_extend_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = B
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H != 1 {
		goto w
	}
	q = base.B2i32(p == 1) & base.F64_eq(ar, B)
	goto g
s:
	o = base.I32_trunc_sat_f64_u(k)
	f = base.I32_wrap_i64(s)
	b8 = base.B2i32(f != 1)
	if f != 1 {
		goto x
	}
	if o == 15 {
		goto b
	}
x:
	if f != 1 {
		goto y
	}
	if o == 0 {
		goto b
	}
y:
	b9 = base.B2i32(f != 1)
	if f != 1 {
		goto z
	}
	if o == 11 {
		goto i
	}
z:
	if f != 1 {
		goto c
	}
	if o != 5 {
		goto c
	}
	goto j
o:
	if ac != p {
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = 0
		v = 2
		y = b + 792
		goto f
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(ar) == base.I32_trunc_sat_f64_u(B))
	goto g
m:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	Fn228(m, b+864, l1, b+560)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bp
	Fn2612(m, b+736, b+544, 87784, 1404800)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	N = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	bq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = br
	i = b + 528
	g = b + 512
	co = m.G0
	e = co - 32
	m.G0 = e
	O = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if O != t {
		goto A
	}
	bs = *(*int64)(unsafe.Add(a, uint32(g)+8))
	cQ = *(*float64)(unsafe.Add(a, uint32(i)))
	cR = *(*float64)(unsafe.Add(a, uint32(g)))
	j = base.B2i32(bs == 1) & base.F64_eq(cQ, cR)
h:
	m.G0 = e + 32
	if j != 0 {
		goto B
	}
	r = base.F64_convert_i32_s(j)
C:
	at = float64(0)
	if base.F64_gt(r, at)|base.F64_lt(r, at) == 1 {
		goto D
	}
	u = 2
	F = r
p:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = F
	v = u
	y = ad
	goto f
v:
	if x&255 == 0 {
		goto n
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	cl = Fn2487(m, b+576)
	a = m.M
	if cl == 0 {
		goto n
	}
	goto m
B:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = by
	Fn2612(m, b+864, b+496, 87856, 1404872)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if base.B2i32(P == 0) == 0 {
		goto E
	}
	D = float64(0)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = D
	r = D
	goto C
A:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = base.I32_wrap_i64(O)
	if af&-129 != 67 {
		goto G
	}
	if ae&-129 == 67 {
		bt = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = bt
		bu = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = bu
		bv = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(e))) = bv
		bw = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bw
		cp = Fn2594(m, e+16, e)
		a = m.M
		j = cp
		goto h
	}
G:
	if af != ae {
		j = 0
		goto h
	}
	cS = *(*float64)(unsafe.Add(a, uint32(i)))
	cT = *(*float64)(unsafe.Add(a, uint32(g)))
	j = base.B2i32(base.I32_trunc_sat_f64_u(cS) == base.I32_trunc_sat_f64_u(cT))
	goto h
E:
	cU = *(*float64)(unsafe.Add(a, uint32(b)+864))
	D = base.F64_convert_i32_u(base.B2i32(P != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cU) != 0))
	goto F
D:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bA
	Fn2612(m, b+864, b+480, 87856, 1404944)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+864))
	n = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(d)+2064)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(d)+2056)) = E
	if uint32(base.I32_wrap_i64(n)) < 3 {
		u = n
		F = E
		goto p
	}
	cs = 0
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	if ag == cs {
		goto q
	}
	if uint32(l1) < uint32(ag) {
		goto H
	}
	ct = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = int32(uint32(l1) >> 5)
	ai = ct + ah&134217472 + ah&224
	bB = *(*int64)(unsafe.Add(a, uint32(ai)))
	bC = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if bB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bC^-1) == 0 {
		goto q
	}
H:
	cu = *(*int32)(unsafe.Add(a, _consts[9]))
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(l1)>>9)))) = uint8(cv)
q:
	u = n
	F = E
	goto p
u:
	Fn2501(m, 42, 67560)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(l1)
	an = z + l1
	*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[15]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(an)+uint32(_consts[14]))) = au
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto e
	}
	cJ = 0
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	if ao == cJ {
		goto r
	}
	if uint32(l1) < uint32(ao) {
		goto I
	}
	cK = *(*int32)(unsafe.Add(a, _consts[8]))
	ap = int32(uint32(l1) >> 5)
	aq = cK + ap&134217472 + ap&224
	b3 = *(*int64)(unsafe.Add(a, uint32(aq)))
	b4 = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	if b3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(b4^-1) == 0 {
		goto r
	}
I:
	cL = *(*int32)(unsafe.Add(a, _consts[9]))
	cM = 1
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(l1)>>9)))) = uint8(cM)
r:
	goto e
	goto e
}
func Fn324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, ah, ai, x, aj, y, z, e, A, B, C, ak, D, E, d, al int64
	var am, an, ao, ap, aq, ar, as, at, au, F, G, av, aw, H, I, ax int64
	var ay, J, K, L, N, az, aA, aB, aC, aD, aE, g, q, aF, aG, aH int64
	var aI, i, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, r, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, O, P, j, a1, a2, a3, a4, Q, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, R, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD int64
	var bE, b, bF, bG, bH, S, T, U, s, k, bI, bJ, bK, h, l, V int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, W, bX, bY, bZ int32
	var X, b0, b1, n, b2, b3, b4, b5, b6, b7, b8, Y, b9, ca, cb, Z int32
	var aa, t, o, cc, cd, ce, cf, f, ab, cg, p, ch, ci, cj, u, v int32
	var w, ck int32
	var cl, cm, ac, ad, cn, ae, af, co, ag, cp float64
	c = 0
	bE = m.G0
	b = bE - 1072
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	Fn319(m, b+1056, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ai
	Fn2612(m, b+1024, b+688, 88816, 1279736)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = x
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aj
	switch base.I32_wrap_i64(x) {
	case 0:
		goto h
	default:
	case 7:
		goto i
	}
j:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	Fn1531(m, b+880, b+512, 89168, b+496, 1279808, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = au
	Fn2612(m, b+880, b+480, 89152, 1279880)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = F
	av = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	Fn2612(m, b+880, b+464, 68600, 1279952)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = H
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	Fn2612(m, b+880, b+448, 87936, 1280024)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	bU = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if bU != 7 {
		goto k
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(cm) == 0 {
		goto l
	}
k:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = L
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = N
	az = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	Fn1531(m, b+880, b+432, 68600, b+416, 1280096, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	Fn2612(m, b+880, b+400, 4208, 1280168)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g
	ac = *(*float64)(unsafe.Add(a, uint32(b)+992))
	W = base.I32_wrap_i64(g)
b:
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	Fn2612(m, b+944, b+384, 73920, 1280240)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	aM = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	Fn1689(m, b+880, b+368, b+352, b+336, b+320)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	Fn2612(m, b+928, b+304, 4208, 1280312)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = r
	aT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aT
	ad = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if r != 1 {
		goto m
	}
	if g != 1 {
		goto b
	}
	if base.F64_ne(ad, ac) != 0 {
		goto b
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(l1)
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	n = b1 + l1
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aY
	cn = *(*float64)(unsafe.Add(a, uint32(n)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cn
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	Fn2612(m, b+880, b+256, 87936, 1280384)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = P
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn1689(m, b+912, b+240, b+224, b+208, b+192)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(Q+-1) {
		goto n
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+912))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto c
	}
e:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if b6 == 0 {
		goto o
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	Fn1531(m, b+880, b+160, 87936, b+144, 1280456, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	Fn2612(m, b+880, b+128, 88800, 1280528)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = R
	bf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bf
	if base.I32_wrap_i64(R) == 7 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
f:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	Fn1531(m, b+880, b+80, 89192, b+64, 1280672, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = br
l:
	cb = 2
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[17]))))
	t = Z * 12
	o = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
	if uint32(cc) <= uint32(o) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18]))) = o + aa
	cd = *(*int32)(unsafe.Add(a, _consts[20]))
	ce = 72
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(o)>>4)))) = uint8(ce)
	f = o
r:
	ab = 0
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	p = cg + f
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	bs = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	Fn2575(m, f, 0, b+48)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	Fn2575(m, f, 1, b+32)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(f)
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cj == 0 {
		goto s
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	u = b + 16
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto g
	}
	if v&2147483519 == 67 {
		goto g
	}
	cp = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cp) != 0) != 0 {
		w = u
		goto t
	}
g:
	w = b
t:
	bA = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
u:
	m.G0 = b + 1072
	return
a:
	return
h:
	Fn2501(m, 42, 67560)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(cl) != 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	S = 72
	T = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[17]))))
	s = T * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	if uint32(bI) <= uint32(k) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18]))) = k + U
	bJ = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(k)>>4)))) = uint8(S)
	h = k
w:
	l = bH + h
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h + 16
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	y = 4644178786051424256
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = y
	Fn2574(m, h, V, b+672)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	A = 4644178786051424256
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = A
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(h)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	ak = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ak
	Fn776(m, b+880, b+656, b+640, b+624, b+608)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = E
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	Fn984(m, b+800, b+592, b+576, b+560, b+544)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	Fn2499(m, b+528)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bK = Fn2503(m, U, S)
	a = m.M
	h = bK
	goto w
o:
	Fn2501(m, 42, 67560)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto d
m:
	X = base.I32_wrap_i64(r)
	if X&-129 != 67 {
		goto y
	}
	if W&-129 == 67 {
		goto z
	}
y:
	if X != W {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ad) != base.I32_trunc_sat_f64_u(ac) {
		goto b
	}
	goto d
z:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	b0 = Fn2594(m, b+288, b+272)
	a = m.M
	if b0 == 0 {
		goto b
	}
	goto x
c:
	b5 = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+2928)) = uint8(b5)
	*(*int64)(unsafe.Add(a, uint32(n)+2920)) = 4607182418800017408
	goto e
n:
	if Q == 0 {
		goto c
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	b4 = Fn2487(m, b+176)
	a = m.M
	if b4 != 0 {
		goto e
	}
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	co = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	Y = base.I32_trunc_sat_f64_u(co)
	if Y != 0 {
		goto A
	}
	ag = float64(1)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ag
	if Y != 0 {
		goto f
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	Fn1531(m, b+880, b+112, 88784, b+96, 1280600, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bl
	goto f
A:
	ag = float64(0)
	goto B
q:
	cf = Fn2503(m, aa, 72)
	a = m.M
	f = cf
	goto r
s:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	goto u
}
func Fn343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, j, y, z, k, e, l, n, A, B, C, D, E, F, G, o int64
	var H, I, p, J, K, q, L, N, r, s, O, P, Q, R, S, T int64
	var t, u, U, V, W, X int64
	var Y, b, g, f, Z, aa, c, v, h, ab, ac, ad, w, ae, af, ag int32
	var i, ah, ai, aj, ak int32
	var al, am, x, an, ao, ap float64
	d = 0
	Y = m.G0
	b = Y - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g = base.I32_wrap_i64(j)
	if g != 33 {
		goto f
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	f = b + 240
	Z = 0
	aa = m.G0
	c = aa - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(b+160)))
	h = v + base.I32_trunc_sat_f64_u(al)
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if ab == Z {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ac != 0 {
		goto h
	}
g:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
b:
	n = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	w = base.I32_wrap_i64(n)
	if w == 33 {
		goto i
	}
	if w != 6 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665034322607079424
e:
	m.G0 = c + 48
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	ae = Fn2593(m, b+144, 7576, 6)
	a = m.M
	x = base.F64_convert_i32_s(ae)
k:
	if base.F64_eq(x, float64(0)) != 0 {
		goto c
	}
	if j&4294967295 != 7 {
		goto l
	}
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(an) == 0 {
		goto c
	}
l:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn2612(m, l0, b+128, 68296, 1077272)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto c
	}
	if o != 7 {
		goto m
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto c
	}
m:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	Fn2612(m, b+288, b+112, 68296, 1077344)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if i < 6 {
		goto d
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ap) == 0) != 0 {
		goto d
	}
	if i|128 == 195 {
		goto d
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	q = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn1127(m, b+272, b+96, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
n:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn1168(m, b+256, b+64, b+48)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn342(m, b+192, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
o:
	m.G0 = b + 304
	return
f:
	x = base.F64_convert_i32_u(base.B2i32(2 < uint32(g&-5)) & base.B2i32(g&-129 != 67))
	goto k
h:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(v+ad)))
	if e == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665051914793123840
	goto e
i:
	B = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	C = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	am = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(am))
	goto e
c:
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	u = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	Fn1695(m, b+192, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		W = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
		X = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
		goto o
	}
a:
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	goto n
}
func Fn401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, t, u, S, T, U, V, W, v, w, X, Y, Z, aa, ab, ac int64
	var x, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, i, y, aB, aC, aD, aE, aF int64
	var aG, f, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, z, A, aZ, B, a0, a1, a2, C, D, a3, a4, E int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, F, bY, bZ, G int64
	var b0, b, b1, p, H, b2, b3, b4, b5, b6, j, b7, k, I, b8, b9 int32
	var ca, cb, cc, cd, q, g, ce, cf, cg, ch, J, K, d, L, r, ci int32
	var cj, ck, N, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, O, l int32
	var cw, cx, cy, cz, n int32
	var cA, cB, e, cC, P, h, Q, s, R, o, cD, cE, cF, cG float64
	_ = ce
	c = 0
	b0 = m.G0
	b = b0 - 880
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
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
	t = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if t != 72 {
		goto l
	}
	b1 = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	cA = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = p + base.I32_trunc_sat_f64_u(cA)
	b2 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(b2)
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u
	S = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = S
	b3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if b3 == b1 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	Fn2612(m, b+768, b+592, 68512, 1091528)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aa
	Fn1682(m, b+800, b+576, b+560, b+544)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
n:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aj
	q = p
o:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+832))
	g = base.I32_wrap_i64(t)
	ce = base.B2i32(g != 72)
	i = aA
	e = cB
p:
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 0
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = y
	if i != y {
		goto q
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto f
	}
b:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 880
	return
l:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = al
	Fn1690(m, b+816, b+672)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ar
	Fn2612(m, b+720, b+656, 68512, 1467656)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ax
	Fn1682(m, b+864, b+640, b+624, b+608)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = az
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	q = cd
	goto o
m:
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	j = Fn2481(m, b6, 72)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	k = p + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	I = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ac
	Fn2575(m, j, I, b+528)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(j)
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ad
	Fn1136(m, b+864, b+512, b+496)
	a = m.M
	b9 = m.ExcPending
	if b9 == 0 {
		ag = *(*int64)(unsafe.Add(a, uint32(b)+872))
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = ag
		ah = *(*int64)(unsafe.Add(a, uint32(b)+864))
		*(*int64)(unsafe.Add(a, uint32(b)+800)) = ah
		goto n
	}
a:
	return
f:
	if i == 1 {
		P = e
		goto r
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
	Fn1001(m, b+864, b+448)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+864))
	P = cC
r:
	h = base.F64_add(P, float64(-1))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
t:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	d = int32(uint32(K) >> 1)
	o = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = o
	if g != 72 {
		goto u
	}
	if d == 2147483647 {
		goto v
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = base.I32_trunc_sat_f64_u(cD)
	r = q + L
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ci) <= uint32(d) {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(cj) <= uint32(d) {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int64)(unsafe.Add(a, uint32(q+ck+d<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = A
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aZ
	if base.I32_wrap_i64(A) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(L)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	Fn1583(m, b+784, b+368, d)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
x:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a2
e:
	C = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	Fn402(m, b+864, b+320, b+304)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 0
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = E
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if a5 != E {
		goto y
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_gt(cE, float64(0)) == 0 {
		goto b
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = o
	if g == 72 {
		goto A
	}
	if g != 0 {
		goto B
	}
	Fn2501(m, 42, 67560)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	cf = Fn2606(m, b+480, b+464)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != -1 {
		goto b
	}
	goto f
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		J = 0
		goto C
	}
	Q = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), Q)), h)
	if base.F64_lt(s, float64(0)) != 0 {
		goto D
	}
	R = s
E:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
C:
	K = J
	goto t
D:
	R = base.F64_add(s, Q)
	goto E
c:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = z
	goto d
u:
	if g&-129 != 67 {
		goto F
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	Fn1086(m, b+864, b+400, b+384)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aS
	goto e
v:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	Fn1683(m, b+864, b+352, b+336)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aM
	goto e
w:
	if f&4398046511104 != 0 {
		N = b + 864
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
F:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	Fn1683(m, b+864, b+432, b+416)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aY
	goto e
y:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	cq = Fn2606(m, b+288, b+272)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != -1 {
		goto b
	}
	goto z
g:
	if base.I32_wrap_i64(i) != 1 {
		goto G
	}
	if g != 72 {
		goto H
	}
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto h
	}
	l = base.I32_trunc_sat_f64_u(e)
I:
	if 2147483646 < uint32(l) {
		goto i
	}
	if base.F64_ne(e, base.F64_convert_i32_u(l)) != 0 {
		goto i
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	Fn2578(m, base.I32_trunc_sat_f64_u(cG), l, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bz
j:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bH
	n = b + 768
k:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = o
	bY = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bZ
	i = F
	e = o
	goto p
B:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	Fn1126(m, b+864, b+192, b+176, b+160)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bv
	goto g
A:
	if d == 2147483647 {
		goto J
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	Fn2578(m, base.I32_trunc_sat_f64_u(cF), d, b+256)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bd
K:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bn
	goto g
J:
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	Fn1126(m, b+864, b+240, b+224, b+208)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bl
	goto K
G:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	Fn1126(m, b+864, b+144, b+128, b+112)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bX
	n = b + 752
	goto k
H:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	Fn1126(m, b+864, b+96, b+80, b+64)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bP
	n = b + 768
	goto k
h:
	if base.F64_gt(e, float64(0)) != 0 {
		goto L
	}
	O = 0
M:
	l = O
	goto I
L:
	O = -1
	goto M
i:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	Fn1126(m, b+752, b+48, b+32, b+16)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, F, aB, aC, aD, G, aE, aF, H, aG, aH, aI, I, aJ, aK, aL int64
	var J, aM, aN, aO, aP, K, aQ, aR, aS, L, aT, aU, aV, aW, i, N int64
	var O, aX, aY, aZ, a0, a1, a2, P, a3, a4, a5, a6, x, a7, a8, a9 int64
	var ba, bb, bc, Q, bd, be, R, bf, bg, bh, bi, bj, bk, p, S, bl int64
	var bm, bn, T, j, U, V, W, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, X, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, Y, bY, bZ int64
	var b0, b, k, d, b1, b2, b3, b4, b5, b6, Z, q, aa, s, b7, b8 int32
	var b9, ca, cb, cc, t, cd, ce, cf, cg, ch, ci, cj, ab, y, z, u int32
	var ck, ac, A, g, B, h, cl, cm, cn, ad, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, v, C, cy, cz, cA, cB, n, cC, c, ae, af, cD int32
	var D, cE, ag, ah, ai, l, f, aj, ak, E, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, al, w, cN, cO, cP, cQ, cR, am int32
	var cS, an, ao, cT, cU, ap, aq, ar, cV, as, at, au, av, o, aw, ax float64
	var cW, cX, ay, r, cY, cZ, az, c0, c1, c2, c3, c4, aA float64
	_, _ = b9, cg
	e = 0
	b0 = m.G0
	b = b0 - 832
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	d = k + l1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1568)))
	cS = *(*float64)(unsafe.Add(a, uint32(d)+1560))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
	aB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aD
	Fn1683(m, b+720, b+624, b+608)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(G+-1) {
		goto v
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto m
	}
n:
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1584)))
	cU = *(*float64)(unsafe.Add(a, uint32(d)+1576))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = I
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aL
	Fn1683(m, b+704, b+544, b+528)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(J+-1) {
		goto w
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		goto h
	}
x:
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1584)))
	ar = *(*float64)(unsafe.Add(a, uint32(d)+1576))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	Fn1683(m, b+768, b+496, b+480)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Z = 0
	L = int64(*(*uint32)(unsafe.Add(a, uint32(b)+776)))
	if L != 7 {
		t = Z
		goto i
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+768))
	q = base.I32_trunc_sat_f64_u(cV)
	aa = k + q
	s = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+6)))
	if s == 0 {
		t = q
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aU
	b7 = Fn1158(m, b+464)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		t = q
		goto i
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = *(*int32)(unsafe.Add(a, _consts[21]))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ca+cb+s*24)+22)))
	if cc == 0 {
		goto y
	}
	t = q
i:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aW
	Fn1005(m, b+816, b+448)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ce = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(as))))
	at = as
	ab = Z
	y = t
	z = ce
	u = 65536
z:
	ck = *(*int32)(unsafe.Add(a, _consts[22]))
	if z == 0 {
		goto A
	}
	ac = k + y
	A = k + base.I32_trunc_sat_f64_u(at)
	g = ab + k + 9
	B = k
	h = 0
B:
	if u != 65536 {
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(cl) <= uint32(h) {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(cm) <= uint32(h) {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = *(*int64)(unsafe.Add(a, uint32(B+cn)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
k:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aY
E:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+6)))
	if u == cq {
		goto d
	}
	if L != 7 {
		goto F
	}
	cr = *(*int32)(unsafe.Add(a, _consts[22]))
	if cr == ck {
		goto d
	}
F:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	Fn1523(m, b+672, b+432, b+416)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(P+-1) {
		goto G
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+672))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto d
	}
b:
	am = h + 1
	if z != am {
		g = g + 12
		B = B + 8
		h = am
		goto B
	}
A:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
l:
	m.G0 = b + 832
	return
a:
	return
m:
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1568)))
	cT = *(*float64)(unsafe.Add(a, uint32(d)+1560))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	aG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aI
	Fn1683(m, l0, b+576, b+560)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto l
v:
	if G == 0 {
		goto n
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aF
	b2 = Fn2487(m, b+592)
	a = m.M
	if b2 == 0 {
		goto n
	}
	goto m
h:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto l
w:
	if J == 0 {
		goto h
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aN
	b5 = Fn2487(m, b+512)
	a = m.M
	if b5 != 0 {
		goto x
	}
	goto h
y:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = *(*int32)(unsafe.Add(a, _consts[21]))
	cj = *(*int32)(unsafe.Add(a, uint32(ch+ci+s*24)+8))
	at = ar
	ab = cj + 8
	y = q
	z = cf
	u = s
	goto z
j:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = O
	goto k
C:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if co&4 == 0 {
		goto b
	}
	N = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	if N == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	cp = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(cp)
	goto E
D:
	if i&4398046511104 != 0 {
		ad = b + 688
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
d:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a6
	x = *(*int64)(unsafe.Add(a, uint32(b)+808))
	o = *(*float64)(unsafe.Add(a, uint32(b)+800))
	Fn2612(m, b+752, b+384, 67016, 1467872)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	Fn1682(m, b+784, b+368, b+352, b+336)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(Q+-1) {
		goto H
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		goto b
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(l1)
	cW = *(*float64)(unsafe.Add(a, uint32(d)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cW
	R = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	bf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bh
	Fn1090(m, b+688, b+304, b+288)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(cX, float64(0)) != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1568)))
	ay = *(*float64)(unsafe.Add(a, uint32(d)+1560))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = base.I64_extend_i32_u(v)
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if C == 72 {
		goto J
	}
	if C != 7 {
		goto K
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if y != base.I32_trunc_sat_f64_u(cY) {
		goto c
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+6)))
	if u != cy {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	if cz != base.I32_trunc_sat_f64_u(o) {
		goto c
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.I32_wrap_i64(x) != cA {
		goto c
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if cB&1 != 0 {
		goto c
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	n = b + 736
	cC = m.G0
	c = cC - 48
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = *(*float64)(unsafe.Add(a, uint32(b+224)))
	af = ae + base.I32_trunc_sat_f64_u(cZ)
	cD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	D = ae + cD
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(af)+6)))
	if cE != 0 {
		goto L
	}
	ag = D + h*20
	az = *(*float64)(unsafe.Add(a, uint32(ag)+8))
	p = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if p != 58 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	S = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	Fn2591(m, c+32, c)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n))) = bm
o:
	m.G0 = c + 48
N:
	if bi != 1 {
		goto O
	}
	if v == 72 {
		goto P
	}
	if v != 0 {
		goto Q
	}
	Fn2501(m, 42, 67560)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if P == 0 {
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	ct = Fn2487(m, b+400)
	a = m.M
	if ct == 0 {
		goto b
	}
	goto d
H:
	if Q == 0 {
		goto b
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = be
	cw = Fn2487(m, b+320)
	a = m.M
	if cw == 0 {
		goto b
	}
	goto I
p:
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = c2
	goto N
e:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	X = bB
	goto p
c:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	Fn1683(m, b+688, b+208, b+192)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto e
K:
	if C&-129 != 67 {
		goto c
	}
	if x != 1 {
		goto c
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn1086(m, b+688, b+176, b+160)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto e
J:
	if x != 1 {
		goto c
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto q
	}
	l = base.I32_trunc_sat_f64_u(o)
R:
	if 2147483646 < uint32(l) {
		goto r
	}
	if base.F64_ne(o, base.F64_convert_i32_u(l)) != 0 {
		goto r
	}
	f = b + 688
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aj = base.I32_trunc_sat_f64_u(c1)
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	E = ak + aj
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(cF) <= uint32(l) {
		goto S
	}
	cG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(l) < uint32(cG) {
		goto T
	}
S:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(f))) = T
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(V) != 0 {
		X = V
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aj)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	bo = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	Fn1583(m, b+688, b+240, l)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto e
L:
	ah = h << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(D+h+ah&-64))))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bn
	c0 = *(*float64)(unsafe.Add(a, uint32(D+ah+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(n))) = c0
	goto o
M:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(n))) = az
	goto o
q:
	if base.F64_gt(o, float64(0)) != 0 {
		goto U
	}
	ai = 0
V:
	l = ai
	goto R
U:
	ai = -1
	goto V
r:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	Fn1683(m, b+688, b+272, b+256)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto e
T:
	cH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j = *(*int64)(unsafe.Add(a, uint32(ak+cH+l<<3)))
	if j == 0 {
		U = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = U
		*(*int64)(unsafe.Add(a, uint32(f))) = U
		goto f
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(f))) = j
		goto f
	}
	if j&4398046511104 != 0 {
		Fn2482(m, f, j)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
W:
	Fn2501(m, 42, 67560)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*float64)(unsafe.Add(a, uint32(l0))) = aA
	goto l
g:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	Y = bX
	aA = c4
	goto s
O:
	if v == 0 {
		goto W
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	Fn1126(m, b+688, b+144, b+128, b+112)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto g
Q:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	Fn1126(m, b+688, b+32, b+16, b)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto g
P:
	if base.F64_gt(r, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto t
	}
	w = base.I32_trunc_sat_f64_u(r)
X:
	if 2147483646 < uint32(w) {
		goto u
	}
	if base.F64_ne(r, base.F64_convert_i32_u(w)) != 0 {
		goto u
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	Fn2578(m, base.I32_trunc_sat_f64_u(ay), w, b+48)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+744))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	Y = bE
	aA = c3
	goto s
t:
	if base.F64_gt(r, float64(0)) != 0 {
		goto Y
	}
	al = 0
Z:
	w = al
	goto X
Y:
	al = -1
	goto Z
u:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	Fn1126(m, b+688, b+96, b+80, b+64)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, y, d, e, z, ak, A, o, p, B, C, q, D, E, j, F float64
	var al, am float64
	var c, G, an, ao, ap, aq, ar, as, at, h, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, H, I, aK, J, aL, aM int64
	var aN, K, L, r, aO, aP, aQ, aR, aS, aT, N, O, aU, aV, aW, aX int64
	var aY, aZ, s, a0, a1, a2, a3, a4, P, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, Q, R, S, T, bj, bk, bl, bm, bn int64
	var bo, bp, bq, U, V, br, bs, bt, bu, bv, bw, W int64
	var bx, b, g, f, by, X, bz, bA, bB, bC, bD, Y, t, Z, i, aa int32
	var u, bE, bF, bG, ab, bH, bI, bJ, bK, bL, k, ac, bM, bN, ad, ae int32
	var bO, bP, l, af, bQ, ag, ah, v, bR, ai, n, bS, bT, bU, bV, aj int32
	var w, bW, bX, bY, bZ, b0, b1 int32
	x = float64(0)
	c = 0
	bx = m.G0
	b = bx - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	f = g + l1
	y = base.F64_convert_i32_u(l1)
	d = x
	e = x
o:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = e
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	X = g + by
	G = int64(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	z = *(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = z
	if G != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	bz = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(z))))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(bz)
q:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if ap != 1 {
		goto r
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_lt(e, ak) != 0 {
		goto j
	}
s:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = g + bV
	F = *(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = F
	w = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(w)
	if w != 72 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(F))
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Q
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	S = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	T = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bk
	Fn1084(m, b+768, b+464, b+448, b+432)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
u:
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	Fn2612(m, b+768, b+416, 97304, 1196144)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = al
	U = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = U
	V = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	am = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	br = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	Fn1682(m, b+768, b+400, b+384, b+368)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 0 {
		goto v
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
w:
	m.G0 = b + 784
	return
p:
	an = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ao
	Fn1690(m, b+688, b+544)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		goto q
	}
a:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = e
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = g + bD
	t = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[23]))))
	A = *(*float64)(unsafe.Add(a, uint32(Y)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(t)
	if t != 72 {
		goto x
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto k
	}
	i = base.I32_trunc_sat_f64_u(e)
y:
	if 2147483646 < uint32(i) {
		goto l
	}
	if base.F64_ne(e, base.F64_convert_i32_u(i)) != 0 {
		goto l
	}
	aa = base.I32_trunc_sat_f64_u(A)
	u = g + aa
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(bE) <= uint32(i) {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(bF) <= uint32(i) {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(g+bG+i<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	aK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aK
	if base.I32_wrap_i64(I) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aa)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	Fn1583(m, b+608, b+256, i)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
A:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aN
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn2612(m, b+768, b+240, 91960, 1195856)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+768))
	p = *(*float64)(unsafe.Add(a, uint32(f)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	r = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = p
	if r != 1 {
		goto B
	}
	if k != 1 {
		goto b
	}
	if base.F64_eq(o, p) != 0 {
		goto g
	}
b:
	P = 37
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(ag)
	ah = g + ag
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[23]))))
	E = *(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = d
	if v == 72 {
		goto C
	}
	if v != 0 {
		goto D
	}
	Fn2501(m, 42, 67560)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = at
	bB = Fn2606(m, b+528, b+512)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != -1 {
		goto s
	}
	goto j
d:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = H
	goto e
x:
	if t&127 != 67 {
		goto E
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	Fn1086(m, b+768, b+320, b+304)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	goto f
k:
	if base.F64_gt(e, float64(0)) != 0 {
		goto F
	}
	Z = 0
G:
	i = Z
	goto y
F:
	Z = -1
	goto G
l:
	au = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	Fn1683(m, b+624, b+288, b+272)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto f
z:
	if h&4398046511104 != 0 {
		ab = b + 768
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
E:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	Fn1683(m, b+768, b+352, b+336)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aJ
	goto f
c:
	d = j
	e = base.F64_add(e, float64(1))
	goto o
g:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	Fn2612(m, b+656, b+192, 91984, 1195928)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*float64)(unsafe.Add(a, uint32(b)+656))
	O = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if O != 1 {
		goto H
	}
	if N != 1 {
		goto b
	}
	if base.F64_eq(C, B) != 0 {
		goto h
	}
	goto b
B:
	ac = base.I32_wrap_i64(r)
	if ac&-129 != 67 {
		goto I
	}
	if k&127 == 67 {
		goto J
	}
I:
	if ac != k {
		goto b
	}
	if base.I32_trunc_sat_f64_u(o) == base.I32_trunc_sat_f64_u(p) {
		goto g
	}
	goto b
J:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aR
	bM = Fn2594(m, b+224, b+208)
	a = m.M
	if bM == 0 {
		goto b
	}
	goto g
h:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	Fn2612(m, b+768, b+144, 92000, 1196000)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = y
	q = *(*float64)(unsafe.Add(a, uint32(f)+24))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = q
	D = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if s != 1 {
		goto K
	}
	if l != 1 {
		goto b
	}
	if base.F64_ne(D, q) != 0 {
		goto b
	}
	j = d
	goto c
H:
	ad = base.I32_wrap_i64(N)
	ae = base.I32_wrap_i64(O)
	if ae&-129 != 67 {
		goto L
	}
	if ad&-129 == 67 {
		goto M
	}
L:
	if ae != ad {
		goto b
	}
	if base.I32_trunc_sat_f64_u(C) == base.I32_trunc_sat_f64_u(B) {
		goto h
	}
	goto b
M:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	bO = Fn2594(m, b+176, b+160)
	a = m.M
	if bO == 0 {
		goto b
	}
	goto h
K:
	af = base.I32_wrap_i64(s)
	if af&-129 != 67 {
		goto N
	}
	if l&127 == 67 {
		goto O
	}
N:
	if af != l {
		goto b
	}
	if base.I32_trunc_sat_f64_u(D) != base.I32_trunc_sat_f64_u(q) {
		goto b
	}
	j = d
	goto c
O:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	bQ = Fn2594(m, b+128, b+112)
	a = m.M
	if bQ != 0 {
		j = d
		goto c
	}
	goto b
i:
	j = base.F64_add(d, float64(1))
	goto c
D:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	Fn1126(m, b+768, b+32, b+16, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto i
C:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto m
	}
	n = base.I32_trunc_sat_f64_u(d)
P:
	if 2147483646 < uint32(n) {
		goto n
	}
	if base.F64_ne(d, base.F64_convert_i32_u(n)) != 0 {
		goto n
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	Fn2578(m, base.I32_trunc_sat_f64_u(E), n, b+48)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto i
m:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Q
	}
	ai = 0
R:
	n = ai
	goto P
Q:
	ai = -1
	goto R
n:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	Fn1126(m, b+768, b+96, b+80, b+64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto i
S:
	Fn2501(m, 42, 67560)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	if w == 0 {
		goto S
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bo
	Fn1531(m, b+768, b+496, 304, b+480, 1196072, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto u
v:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto w
}
func Fn546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, an, ao, ap, k, t, aq, ar, u, v, w, x, y, z, A, B float64
	var C, D, as, E, at, c float64
	var i, au, av, aw, F, G, H, ax, ay, I, J, az, aA, K, L, aB int64
	var aC, aD, aE, l, N, O, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var P, Q, aP, aQ, aR, aS, aT, aU, R, f, S, T, aV, aW, aX, aY int64
	var aZ, a0, a1, U, a2, a3, a4, n, a5, a6, a7, a8, a9, o, ba, bb int64
	var bc, bd, be, p, bf, bg, bh, bi, bj, V, bk, W, X, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, Y, Z, bv, bw, q, bx, by, bz, bA int64
	var bB, r, bC, bD, bE, bF, bG, aa, bH, bI, bJ, ab, ac, bK, bL, bM int64
	var ad, ae int64
	var bN, b, bO, j, bP, g, bQ, bR, bS, af, bT, bU, bV, ag, bW, bX int32
	var bY, ah, bZ, b0, b1, b2, b3, b4, ai, b5, b6, b7, aj, h, b8, b9 int32
	var e, ak, s, ca, cb, cc, al, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, am, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	d = float64(0)
	i = 0
	bN = m.G0
	b = bN - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if au != 1 {
		goto k
	}
	an = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(an, float64(1)) != 0 {
		c = d
		goto a
	}
k:
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aw
	Fn2612(m, b+768, b+624, 88104, 1120040)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if F == 0 {
		goto l
	}
	if F != 7 {
		c = d
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		c = d
		goto a
	}
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j|128 != 195 {
		c = d
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = bP + base.I32_trunc_sat_f64_u(ap)
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	switch bQ + -4 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		c = d
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 784
	return
b:
	return
p:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	X = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = X
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	cm = Fn2594(m, b+240, b+224)
	a = m.M
	if cm == 0 {
		c = d
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	Fn2612(m, b+768, b+208, 88160, 1120328)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if bp&4294967167 != 67 {
		c = d
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	Fn2612(m, b+752, b+192, 88152, 1120400)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if bs&4294967167 != 67 {
		c = d
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	Fn2612(m, b+768, b+176, 88152, 1120472)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	am = 0
	cq = Fn2593(m, b+160, am, am)
	a = m.M
	if cq != 0 {
		c = d
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	Fn2612(m, b+768, b+144, 88168, 1120544)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = q
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bx
	if 1 < uint64(q+-1) {
		goto q
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+752))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto d
	}
	c = d
	goto a
h:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aS
	Fn2612(m, b+752, b+544, 88232, 1120976)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if aj == 6 {
		c = d
		goto a
	}
	if aj != 33 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aU
	h = b + 640
	b8 = 0
	b9 = m.G0
	e = b9 - 48
	m.G0 = e
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, uint32(b+528)))
	s = ak + base.I32_trunc_sat_f64_u(aq)
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if ca == b8 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cb != 0 {
		goto t
	}
s:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = R
c:
	T = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = T
	aV = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aV
	al = base.I32_wrap_i64(T)
	if al == 33 {
		goto u
	}
	if al != 6 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665034322607079424
i:
	m.G0 = e + 48
	aY = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aZ
	cd = Fn2593(m, b+512, 7560, 8)
	a = m.M
	if cd != 0 {
		c = d
		goto a
	}
r:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	Fn2612(m, b+768, b+496, 88232, 1121048)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a2
	if base.I32_wrap_i64(U) == 5 {
		c = d
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	Fn2612(m, b+768, b+480, 88168, 1121120)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a5
	if 1 < uint64(n+-1) {
		goto w
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+752))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto e
	}
	c = d
	goto a
x:
	if l == 0 {
		c = d
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aQ
	b6 = Fn2487(m, b+560)
	a = m.M
	if b6 == 0 {
		c = d
		goto a
	}
	goto h
y:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	O = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = O
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	b1 = Fn2594(m, b+368, b+352)
	a = m.M
	if b1 == 0 {
		c = d
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	Fn2612(m, b+768, b+336, 72968, 1120112)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if aJ&4294967167 != 67 {
		c = d
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aL
	Fn2612(m, b+752, b+320, 88152, 1120184)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if aM&4294967167 != 67 {
		c = d
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	Fn2612(m, b+768, b+304, 88152, 1120256)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	ai = 0
	b5 = Fn2593(m, b+288, ai, ai)
	a = m.M
	if b5 != 0 {
		c = d
		goto a
	}
	c = float64(1)
	goto a
o:
	if j != 195 {
		goto z
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	ah = bX
A:
	if ah != 115 {
		c = d
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = K
	L = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = L
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	bZ = Fn2594(m, b+608, b+592)
	a = m.M
	if bZ == 0 {
		c = d
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	Fn2612(m, b+768, b+576, 88232, 1120904)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+768))
	l = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = k
	if 1 < uint64(l+-1) {
		goto x
	}
	t = float64(0)
	if base.F64_gt(k, t)|base.F64_lt(k, t) == 1 {
		goto h
	}
	c = d
	goto a
n:
	if j != 195 {
		goto B
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	ag = bU
C:
	switch ag&65535 + -115 {
	case 0:
		goto y
	case 1:
		goto D
	default:
		c = d
		goto a
	}
m:
	if j != 195 {
		goto E
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	af = bR
F:
	switch af&65535 + -108 {
	case 0:
		goto p
	case 1:
		goto G
	default:
		c = d
		goto a
	}
E:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	af = bS
	goto F
G:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	H = 4680791973500551168
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = H
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	bT = Fn2594(m, b+16, b)
	a = m.M
	if bT == 0 {
		c = d
		goto a
	}
	c = float64(1)
	goto a
B:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	ag = bV
	goto C
D:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = I
	J = 4680793073012178944
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = J
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	bW = Fn2594(m, b+272, b+256)
	a = m.M
	if bW == 0 {
		c = d
		goto a
	}
	c = float64(1)
	goto a
z:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	ah = bY
	goto A
t:
	cc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = *(*int64)(unsafe.Add(a, uint32(ak+cc)))
	if f == 0 {
		S = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = S
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = S
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn2482(m, e+32, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
v:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665051914793123840
	goto i
u:
	aW = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aX
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	ar = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ar))
	goto i
e:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	Fn2612(m, b+768, b+448, 88184, 1121192)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	ba = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ba
	if 1 < uint64(o+-1) {
		goto H
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+752))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto f
	}
	c = d
	goto a
w:
	if n == 0 {
		goto e
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a7
	cg = Fn2487(m, b+464)
	a = m.M
	if cg != 0 {
		c = d
		goto a
	}
	goto e
f:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	Fn2612(m, b+768, b+416, 88248, 1121264)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	bf = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bf
	if 1 < uint64(p+-1) {
		goto I
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+752))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto j
	}
	c = d
	goto a
H:
	if o == 0 {
		goto f
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	ci = Fn2487(m, b+432)
	a = m.M
	if ci != 0 {
		c = d
		goto a
	}
	goto f
j:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	Fn2612(m, b+768, b+384, 88248, 1121336)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V
	bk = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bk
	if V&4294967167 != 67 {
		c = d
		goto a
	}
	c = float64(1)
	goto a
I:
	if p == 0 {
		c = d
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	ck = Fn2487(m, b+400)
	a = m.M
	if ck == 0 {
		c = d
		goto a
	}
	goto j
d:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bB
	Fn2612(m, b+768, b+112, 88184, 1120616)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	bC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bC
	if 1 < uint64(r+-1) {
		goto J
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+752))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto g
	}
	c = d
	goto a
q:
	if q == 0 {
		goto d
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	cs = Fn2487(m, b+128)
	a = m.M
	if cs != 0 {
		c = d
		goto a
	}
	goto d
g:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	Fn2612(m, b+768, b+80, 88160, 1120688)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = as
	aa = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	bH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	cw = Fn2593(m, b+64, 88200, 10)
	a = m.M
	if cw != 0 {
		goto K
	}
	c = float64(1)
	goto a
J:
	if r == 0 {
		goto g
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	cu = Fn2487(m, b+96)
	a = m.M
	if cu != 0 {
		c = d
		goto a
	}
	goto g
K:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	Fn2612(m, b+768, b+48, 88216, 1120760)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ac
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn2612(m, b+768, b+32, 72968, 1120832)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	ad = bM & 4294967167
	if ad == 67 {
		goto L
	}
	if ad == 67 {
		goto M
	}
	E = float64(0)
N:
	c = E
	goto a
L:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae == 0 {
		c = float64(1)
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.F64_convert_i32_u(base.B2i32(ae == 7) & base.B2i32(base.I32_trunc_sat_f64_u(at) == 0))
	goto a
M:
	E = float64(1)
	goto N
}
func Fn567(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, ab, ac, l, ad, ae, n, o, p, af, ag, ah, ai, aj, ak int64
	var al, am, an, q, r, ao, ap, aq, ar, as, at, s, au, av, aw, ax int64
	var ay, e, az, aA, t, aB, aC, u, aD, aE, v, w, x, y, z, aF int64
	var aG, aH, aI, aJ, aK, aL, A, B, aM, aN, aO, aP, aQ, aR, C, aS int64
	var aT, aU, aV, aW, f, aX, aY, D, aZ, a0, E, a1, a2, F, G, H int64
	var I, a3, a4, a5, a6, a7, a8, J, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, g, bi, bj, K, L, N, bk, bl, bm, O, P, Q, bn, bo, bp int64
	var bq, b, br, c, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, R, S, T, bQ, bR, bS, bT, h, U, bU, V, W, bV, bW, bX float64
	var bY, i, X, bZ, Y, Z, b0, j, aa, b1, b2 float64
	d = 0
	bq = m.G0
	b = bq - 992
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	c = br + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+848)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = k
	bP = *(*float64)(unsafe.Add(a, uint32(c)+840))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bP
	R = base.F64_convert_i32_u(l1)
	if k != 6 {
		goto r
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ac
	Fn1507(m, b+880, b+720)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(l+-1) {
		goto s
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+880))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto d
	}
e:
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+864)))
	bT = *(*float64)(unsafe.Add(a, uint32(c)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	aw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	Fn1682(m, b+976, b+608, b+592, b+576)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
f:
	e = *(*int64)(unsafe.Add(a, uint32(b)+984))
	h = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e
	if 1 < uint64(e+-1) {
		goto t
	}
	U = float64(0)
	if base.F64_gt(h, U)|base.F64_lt(h, U) == 1 {
		goto g
	}
h:
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+848)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = t
	bU = *(*float64)(unsafe.Add(a, uint32(c)+840))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bU
	if t != 6 {
		goto u
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aC
	Fn1507(m, b+864, b+464)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(u+-1) {
		goto v
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+864))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto i
	}
j:
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+880)))
	bY = *(*float64)(unsafe.Add(a, uint32(c)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = C
	aS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	aU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	Fn1682(m, b+976, b+352, b+336, b+320)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
k:
	f = *(*int64)(unsafe.Add(a, uint32(b)+984))
	i = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	if 1 < uint64(f+-1) {
		goto w
	}
	X = float64(0)
	if base.F64_gt(i, X)|base.F64_lt(i, X) == 1 {
		goto l
	}
m:
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+896)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = D
	bZ = *(*float64)(unsafe.Add(a, uint32(c)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bZ
	if D != 9 {
		goto x
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	Fn1507(m, b+848, b+224)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(E+-1) {
		goto y
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto n
	}
o:
	be = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	Fn1547(m, b+976, b+128, b+112)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
p:
	g = *(*int64)(unsafe.Add(a, uint32(b)+984))
	j = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g
	if 1 < uint64(g+-1) {
		goto z
	}
	aa = float64(0)
	if base.F64_gt(j, aa)|base.F64_lt(j, aa) == 1 {
		goto b
	}
q:
	b2 = *(*float64)(unsafe.Add(a, uint32(c)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = b2
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = P
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+880)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	bn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn1685(m, b+976, b+32, b+16, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 992
	return
r:
	am = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = an
	Fn2612(m, b+976, b+800, 67040, 1470896)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bR
	q = *(*int64)(unsafe.Add(a, uint32(b)+984))
	bS = *(*float64)(unsafe.Add(a, uint32(c)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+864)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	ap = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	ar = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = at
	Fn1689(m, b+976, b+784, b+768, b+752, b+736)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto f
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	Fn2612(m, b+928, b+688, 67040, 1183184)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bQ
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+864)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p
	af = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	aj = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = al
	Fn1689(m, b+976, b+672, b+656, b+640, b+624)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto f
s:
	if l == 0 {
		goto e
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ae
	bs = Fn2487(m, b+704)
	a = m.M
	if bs == 0 {
		goto e
	}
	goto d
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
t:
	if e == 0 {
		goto h
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aA
	by = Fn2487(m, b+560)
	a = m.M
	if by == 0 {
		goto h
	}
	goto g
u:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	Fn2612(m, b+976, b+544, 67040, 1470968)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bW
	A = *(*int64)(unsafe.Add(a, uint32(b)+984))
	bX = *(*float64)(unsafe.Add(a, uint32(c)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = A
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+880)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = B
	aM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	aP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	Fn1689(m, b+976, b+528, b+512, b+496, b+480)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto k
i:
	v = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	Fn2612(m, b+976, b+432, 67040, 1183256)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = y
	bV = *(*float64)(unsafe.Add(a, uint32(c)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bV
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+880)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	aF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	aH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	Fn1689(m, b+976, b+416, b+400, b+384, b+368)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto k
v:
	if u == 0 {
		goto j
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
	bz = Fn2487(m, b+448)
	a = m.M
	if bz == 0 {
		goto j
	}
	goto i
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
w:
	if f == 0 {
		goto m
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	bF = Fn2487(m, b+304)
	a = m.M
	if bF == 0 {
		goto m
	}
	goto l
x:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	Fn2612(m, b+976, b+288, 82136, 1471040)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = b0
	J = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	Fn1682(m, b+976, b+272, b+256, b+240)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto p
n:
	F = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	Fn2612(m, b+976, b+192, 82136, 1183328)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	Fn1682(m, b+976, b+176, b+160, b+144)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto p
y:
	if E == 0 {
		goto o
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	bG = Fn2487(m, b+208)
	a = m.M
	if bG == 0 {
		goto o
	}
	goto n
b:
	b1 = *(*float64)(unsafe.Add(a, uint32(c)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = b1
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = K
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = L
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+864)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	bk = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	Fn1685(m, l0, b+80, b+64, b+48)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto c
z:
	if g == 0 {
		goto q
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bM = Fn2487(m, b+96)
	a = m.M
	if bM == 0 {
		goto q
	}
	goto b
	goto b
}
func Fn744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, al, am, an, ao, ap, aq, ar, as, at, au, u, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var g, aP, aQ, aR, aS, v, aT, aU, aV, aW, h, aX, aY, aZ, a0, a1 int64
	var i, a2, a3, a4, a5, a6, w, a7, a8, a9, ba, j, bb, bc, bd, be int64
	var bf, x, bg, bh, bi, y, z, bj, bk, bl, bm, bn, bo, A, B, bp int64
	var bq, br, bs, C, D, bt, bu, bv, bw, bx, by, bz, bA, k, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, E, bK int64
	var bL, b, l, c, n, bM, bN, o, bO, bP, bQ, bR, bS, bT, F, bU int32
	var G, H, bV, bW, bX, bY, I, bZ, J, K, b0, b1, b2, b3, L, b4 int32
	var N, O, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, p, ct, cu, cv, cw, cx int32
	var cy, cz, cA, e, cB, f, P, cC, cD int32
	var q, Q, R, r, S, T, U, s, V, W, X, Y, Z, aa, ab, ac float64
	var ad, ae, af, cE, ag, ah, t, ai, aj, ak float64
	d = 0
	bL = m.G0
	b = bL - 640
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1312)))
	q = *(*float64)(unsafe.Add(a, uint32(c)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(n) & 255
	if 1 < uint32((n+-1)&255) {
		goto v
	}
	Q = float64(0)
	if base.F64_gt(q, Q)|base.F64_lt(q, Q) == 1 {
		goto m
	}
n:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aI
	b8 = Fn2593(m, b+448, 89512, 5)
	a = m.M
	if b8 != 0 {
		goto w
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aK
	b9 = Fn2593(m, b+432, 84744, 8)
	a = m.M
	if b9 != 0 {
		goto x
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	ca = Fn2593(m, b+64, 90320, 14)
	a = m.M
	if ca != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 640
	return
m:
	R = base.F64_convert_i32_u(l1)
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ao
	bN = Fn2593(m, b+528, 90320, 14)
	a = m.M
	if bN != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = R
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1328)))
	r = *(*float64)(unsafe.Add(a, uint32(c)+1320))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(o) & 255
	if 1 < uint32((o+-1)&255) {
		goto z
	}
	S = float64(0)
	if base.F64_gt(r, S)|base.F64_lt(r, S) != 1 {
		goto i
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 0
A:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto c
v:
	if n&255 == 0 {
		goto n
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = am
	bM = Fn2487(m, b+544)
	a = m.M
	if bM == 0 {
		goto n
	}
	goto m
h:
	Fn263(m, l2, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = R
	bS = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1088)) = uint8(bS)
	*(*int64)(unsafe.Add(a, uint32(c)+1080)) = 0
	bT = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	if F == bT {
		goto o
	}
	if uint32(l1) < uint32(F) {
		goto B
	}
	bU = *(*int32)(unsafe.Add(a, _consts[8]))
	G = int32(uint32(l1) >> 5)
	H = bU + G&134217472 + G&224
	ax = *(*int64)(unsafe.Add(a, uint32(H)))
	ay = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if ax&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ay^-1) == 0 {
		goto o
	}
B:
	bV = *(*int32)(unsafe.Add(a, _consts[9]))
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(l1)>>9)))) = uint8(bW)
o:
	bX = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1072)) = uint8(bX)
	*(*int64)(unsafe.Add(a, uint32(c)+1064)) = 0
	bY = 0
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	if I == bY {
		goto p
	}
	if uint32(l1) < uint32(I) {
		goto C
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[8]))
	J = int32(uint32(l1) >> 5)
	K = bZ + J&134217472 + J&224
	az = *(*int64)(unsafe.Add(a, uint32(K)))
	aA = *(*int64)(unsafe.Add(a, uint32(K)+16))
	if az&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aA^-1) == 0 {
		goto p
	}
C:
	b0 = *(*int32)(unsafe.Add(a, _consts[9]))
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(l1)>>9)))) = uint8(b1)
p:
	b2 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1056)) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(c)+1048)) = 0
	b3 = 0
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	if L == b3 {
		goto q
	}
	if uint32(l1) < uint32(L) {
		goto D
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[8]))
	N = int32(uint32(l1) >> 5)
	O = b4 + N&134217472 + N&224
	aB = *(*int64)(unsafe.Add(a, uint32(O)))
	aC = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if aB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aC^-1) == 0 {
		goto q
	}
D:
	b5 = *(*int32)(unsafe.Add(a, _consts[9]))
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(l1)>>9)))) = uint8(b6)
q:
	b7 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+1312)) = uint8(b7)
	*(*int64)(unsafe.Add(a, uint32(c)+1304)) = 0
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aE
	goto A
i:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = au
	Fn741(m, b+624, l1, b+496, b+480)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(u+-1) {
		goto E
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+624))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto g
	}
	goto h
z:
	if o&255 == 0 {
		goto i
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aq
	bO = Fn2487(m, b+512)
	a = m.M
	if bO != 0 {
		goto g
	}
	goto i
a:
	return
E:
	if u == 0 {
		goto g
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	bQ = Fn2487(m, b+464)
	a = m.M
	if bQ == 0 {
		goto g
	}
	goto h
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
d:
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	Fn2612(m, b+624, b+144, 84880, 1175192)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	bB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bB
	if 1 < uint64(k+-1) {
		goto F
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto b
	}
r:
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bF
	Fn2612(m, b+624, b+112, 84880, 1175264)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bH
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	e = Fn2481(m, cA, 72)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	f = l + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	P = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	bI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	Fn2575(m, e, P, b+96)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(e)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	bK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	Fn1623(m, l0, b+80)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto c
y:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1344)))
	t = *(*float64)(unsafe.Add(a, uint32(c)+1336))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(p) & 255
	if 1 < uint32((p+-1)&255) {
		goto G
	}
	ai = float64(0)
	if base.F64_gt(t, ai)|base.F64_lt(t, ai) == 1 {
		goto s
	}
j:
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	Fn2612(m, b+576, b, 73896, 1175408)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bw
H:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto c
x:
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	Fn2612(m, b+624, b+416, 82912, 1174616)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+624))
	g = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = s
	if 1 < uint64(g+-1) {
		goto I
	}
	V = float64(0)
	if base.F64_gt(s, V)|base.F64_lt(s, V) != 1 {
		goto k
	}
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	Fn2612(m, b+624, b+320, 82912, 1174832)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a2
	if 1 < uint64(i+-1) {
		goto J
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto t
	}
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	Fn2612(m, b+624, b+256, 95832, 1174976)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	bb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bb
	if 1 < uint64(j+-1) {
		goto K
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+592))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto u
	}
	goto d
k:
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aS
	Fn2612(m, b+592, b+384, 82944, 1174688)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(v+-1) {
		goto L
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+592))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto l
	}
	goto e
I:
	if g == 0 {
		goto k
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	cc = Fn2487(m, b+400)
	a = m.M
	if cc != 0 {
		goto e
	}
	goto k
l:
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	Fn2612(m, b+624, b+352, 82960, 1174760)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	aX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aX
	if 1 < uint64(h+-1) {
		goto M
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+592))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto e
	}
	goto f
L:
	if v == 0 {
		goto l
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	ce = Fn2487(m, b+368)
	a = m.M
	if ce != 0 {
		goto e
	}
	goto l
M:
	if h == 0 {
		goto f
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	cg = Fn2487(m, b+336)
	a = m.M
	if cg == 0 {
		goto f
	}
	goto e
t:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	Fn2612(m, b+576, b+288, 82944, 1174904)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(w+-1) {
		goto N
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) != 1 {
		goto b
	}
	goto f
J:
	if i == 0 {
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	ci = Fn2487(m, b+304)
	a = m.M
	if ci == 0 {
		goto b
	}
	goto t
N:
	if w == 0 {
		goto b
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	ck = Fn2487(m, b+272)
	a = m.M
	if ck == 0 {
		goto b
	}
	goto f
u:
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	Fn2612(m, b+624, b+224, 95832, 1175048)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bg
	if base.I32_wrap_i64(x) != 72 {
		goto O
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+576))
	co = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(cE))))
	ah = base.F64_convert_i32_u(co)
P:
	if base.F64_gt(ah, float64(1)) == 0 {
		goto d
	}
Q:
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	Fn2612(m, b+624, b+160, 95832, 1175120)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto c
K:
	if j == 0 {
		goto d
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	cm = Fn2487(m, b+240)
	a = m.M
	if cm == 0 {
		goto d
	}
	goto u
R:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	cq = Fn2606(m, b+192, b+176)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != -1 {
		goto d
	}
	goto Q
O:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	Fn1690(m, b+624, b+208)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+624))
	y = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ag
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	if y != z {
		goto R
	}
	ah = ag
	goto P
s:
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	Fn2612(m, b+624, b+32, 84864, 1175336)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	cv = Fn2593(m, b+16, 95760, 2)
	a = m.M
	if cv != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 0
	goto H
G:
	if p&255 == 0 {
		goto j
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	ct = Fn2487(m, b+48)
	a = m.M
	if ct == 0 {
		goto j
	}
	goto s
F:
	if k == 0 {
		goto b
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	cy = Fn2487(m, b+128)
	a = m.M
	if cy == 0 {
		goto b
	}
	goto r
	goto r
}
func Fn923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aK, aL, b, D, E, F, w, p, aM, aN, aO, aP, g, aQ, q, G int32
	var H, aR, I, aS, J, K, aT, r, o, aU, L, aV, N, O, aW, aX int32
	var P, Q, aY, aZ, a0, R, S, a1, a2, a3, a4, a5, a6, a7, a8, k int32
	var a9, ba, c, T, x, bb, bc, bd, U, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, V, bq, W, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, l, bC, bD, d, X, y, bE, bF, bG, Y, bH, bI, bJ int32
	var z, bK, Z, bL, aa, ab, bM, bN, bO, n, bP, bQ, e, ac, A, bR int32
	var bS, bT, ad, bU, bV, bW, bX, bY int32
	var f, ae, af, bZ, b0, ag, ah, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, ai, aj, ak, cb, cc, cd, ce, cf, cg, ch, ci, al, cj, ck, cl int64
	var cm, cn, co, cp, cq, am, h, an, ao, cr, cs, ct, cu, cv, cw, cx int64
	var cy, cz, ap, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, aq, ar int64
	var cL, cM, cN, cO, cP, cQ, s, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, as, i, at, au, dj, dk, dl, dm, dn, av, t, do, dp int64
	var dq, dr, ds, u, dt, du, dv, dw, dx, dy, aw, dz, dA, dB, dC, dD int64
	var dE, ax, j, ay, az, dF, dG, dH, dI, dJ, v, dK, dL, dM, dN, dO int64
	var dP int64
	var dQ, aA, aB, aC, aD, aE, aF, dR, dS, aG, B, dT, dU, dV, dW, dX float64
	var dY, aH, aI, dZ, d0, d1, aJ, C float64
	_, _ = bz, bA
	aK = 0
	f = 0
	aL = m.G0
	b = aL - 1040
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[17]))))
	w = E * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	aM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	if uint32(aM) <= uint32(p) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18]))) = p + F
	aN = *(*int32)(unsafe.Add(a, _consts[20]))
	aO = 37
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(p)>>4)))) = uint8(aO)
	g = p
v:
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aQ+g))) = aK
	q = g + 32
	G = 0
w:
	H = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aR + q
	*(*uint8)(unsafe.Add(a, uint32(I+-16))) = uint8(H)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(I+-24))) = ae
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aS + q
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(J+-8))) = ae
	K = G + 2
	if 2 != K {
		q = q + 32
		G = K
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aT+g)+4)) = 2
	r = D + g
	dQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = dQ
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(af)
	o = base.I32_wrap_i64(af)
	if uint32(o) < 3 {
		goto h
	}
	aU = 0
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	if L == aU {
		goto h
	}
	if uint32(g) < uint32(L) {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	N = int32(uint32(g) >> 5)
	O = aV + N&134217472 + N&224
	bZ = *(*int64)(unsafe.Add(a, uint32(O)))
	b0 = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if bZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(b0^-1) == 0 {
		goto h
	}
x:
	aW = *(*int32)(unsafe.Add(a, _consts[9]))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(g)>>9)))) = uint8(aX)
h:
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	ag = *(*int64)(unsafe.Add(a, _consts[26]))
	aB = *(*float64)(unsafe.Add(a, _consts[27]))
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ah != 1 {
		goto y
	}
	if ag != 1 {
		goto c
	}
	if base.F64_ne(aA, aB) != 0 {
		goto c
	}
j:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b6
	b7 = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b7
	b8 = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b8
	Fn1121(m, b+1008, b+736, b+720)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
b:
	m.G0 = b + 1040
	return
u:
	aP = Fn2503(m, F, 37)
	a = m.M
	g = aP
	goto v
c:
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if ai != 5 {
		goto z
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l3)))
	aj = *(*int64)(unsafe.Add(a, _consts[28]))
	aD = *(*float64)(unsafe.Add(a, _consts[29]))
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ak != 1 {
		goto A
	}
	if aj != 1 {
		goto d
	}
	if base.F64_ne(aC, aD) != 0 {
		goto d
	}
k:
	a3 = *(*int32)(unsafe.Add(a, _consts[30]))
	a4 = Fn2579(m, a3+24, g)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(a4)
	goto b
y:
	P = base.I32_wrap_i64(ag)
	Q = base.I32_wrap_i64(ah)
	if Q&-129 != 67 {
		goto B
	}
	if P&-129 == 67 {
		goto C
	}
B:
	if Q != P {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aA) == base.I32_trunc_sat_f64_u(aB) {
		goto j
	}
	goto c
C:
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b2
	aY = 0
	b3 = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b3
	b4 = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b4
	aZ = Fn2594(m, b+768, b+752)
	a = m.M
	if aZ == aY {
		goto c
	}
	goto j
a:
	return
d:
	c1 = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c1
	c2 = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c4
	Fn1680(m, b+992, b+336, b+320)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if bx != 0 {
		goto l
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(dW) != 0 {
		goto l
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c8
	Fn1683(m, l0, b+16, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
z:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ci
	Fn921(m, b+1024, b+704, b+688)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(al+-1) {
		goto D
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto m
	}
n:
	if o != 33 {
		goto E
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cq
	k = b + 800
	a9 = 0
	ba = m.G0
	c = ba - 48
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	dR = *(*float64)(unsafe.Add(a, uint32(b+624)))
	x = T + base.I32_trunc_sat_f64_u(dR)
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if bb == a9 {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bc != 0 {
		goto G
	}
F:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = am
e:
	ao = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	cr = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cr
	U = base.I32_wrap_i64(ao)
	if U == 33 {
		goto H
	}
	if U != 6 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665034322607079424
o:
	m.G0 = c + 48
	cu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cv
	be = Fn2593(m, b+608, 64280, 8)
	a = m.M
	B = base.F64_convert_i32_s(be)
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = B
	if base.F64_eq(B, float64(0)) != 0 {
		goto p
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cx
	bf = Fn2593(m, b+592, 64160, 4)
	a = m.M
	if bf != 0 {
		goto K
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cz
	bg = Fn2593(m, b+576, 64168, 5)
	a = m.M
	if bg == 0 {
		goto L
	}
K:
	bh = Fn1319(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bh)
	ap = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ap
	cA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cC
	Fn1121(m, b+944, b+560, b+544)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cE
	goto b
A:
	R = base.I32_wrap_i64(aj)
	S = base.I32_wrap_i64(ak)
	if S&-129 != 67 {
		goto M
	}
	if R&-129 == 67 {
		goto N
	}
M:
	if S != R {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aC) == base.I32_trunc_sat_f64_u(aD) {
		goto k
	}
	goto d
N:
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cc
	a1 = 0
	cd = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cd
	ce = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ce
	a2 = Fn2594(m, b+368, b+352)
	a = m.M
	if a2 == a1 {
		goto d
	}
	goto k
m:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = co
	Fn1683(m, l0, b+656, b+640)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
D:
	if al == 0 {
		goto n
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ck
	a7 = Fn2487(m, b+672)
	a = m.M
	if a7 == 0 {
		goto n
	}
	goto m
E:
	if o == 6 {
		goto O
	}
	aG = float64(0)
P:
	B = aG
	goto J
G:
	bd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = *(*int64)(unsafe.Add(a, uint32(T+bd)))
	if h == 0 {
		an = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = an
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = an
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
I:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665051914793123840
	goto o
H:
	cs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ct
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	dS = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dS))
	goto o
O:
	aG = float64(1)
	goto P
p:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cI
	cJ = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cJ
	cK = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cK
	Fn1121(m, b+1008, b+512, b+496)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[33])) = 6
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, _consts[34])) = dT
	dU = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = D + base.I32_trunc_sat_f64_u(dU)
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, _consts[35])) = bq
	if ai == 195 {
		goto Q
	}
	W = 5
R:
	*(*int32)(unsafe.Add(a, _consts[36])) = W
	*(*float64)(unsafe.Add(a, _consts[37])) = base.F64_convert_i32_u(V + 4)
	dV = *(*float64)(unsafe.Add(a, _consts[38]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(dV), int32(2))
	a = m.M
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aq
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	Fn916(m, b+896, b+480)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cM
	bs = Fn2593(m, b+464, 2424, 8)
	a = m.M
	if bs != 0 {
		goto q
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cO
	bt = Fn2593(m, b+448, 2440, 7)
	a = m.M
	if bt != 0 {
		goto q
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cQ
	bu = Fn2593(m, b+432, 64192, 4)
	a = m.M
	if bu == 0 {
		goto S
	}
q:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	cR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cT
	cU = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cU
	Fn1682(m, b+1024, b+416, b+400, b+384)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cW
T:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	goto b
L:
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cG
	bk = Fn2593(m, b+528, 64184, 4)
	a = m.M
	if bk == 0 {
		goto p
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[30]))
	bn = Fn2579(m, bm+26, bl)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bn)
	goto b
Q:
	W = 4
	goto R
S:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cY
	goto T
l:
	bz = 0
	c9 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c9
	bA = 8
	da = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = da
	db = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = db
	dc = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	df = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = df
	dg = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dd
	Fn1121(m, b+944, b+304, b+288)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if o != 33 {
		goto U
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = di
	l = b + 880
	bC = 0
	bD = m.G0
	d = bD - 48
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = *(*float64)(unsafe.Add(a, uint32(b+272)))
	y = X + base.I32_trunc_sat_f64_u(dX)
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if bE == bC {
		goto V
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bF != 0 {
		goto W
	}
V:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = as
f:
	au = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = au
	dj = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dj
	Y = base.I32_wrap_i64(au)
	if Y == 33 {
		goto X
	}
	if Y != 6 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665034322607079424
r:
	m.G0 = d + 48
	dm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dn
	bH = Fn2593(m, b+256, 64280, 8)
	a = m.M
	aI = base.F64_convert_i32_s(bH)
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aI
	av = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = av
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = t
	do = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	dq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	ds = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ds
	Fn1689(m, b+912, b+240, b+224, b+208, b+192)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dy
	Fn1689(m, b+976, b+176, b+160, b+144, b+128)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = dZ
	aw = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(r)+32)) = uint8(aw)
	z = base.I32_wrap_i64(aw)
	if uint32(z) < 3 {
		goto i
	}
	bK = 0
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	if Z == bK {
		goto i
	}
	if uint32(g) < uint32(Z) {
		goto aa
	}
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = int32(uint32(g) >> 5)
	ab = bL + aa&134217472 + aa&224
	dz = *(*int64)(unsafe.Add(a, uint32(ab)))
	dA = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if dz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(dA^-1) == 0 {
		goto i
	}
aa:
	bM = *(*int32)(unsafe.Add(a, _consts[9]))
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(g)>>9)))) = uint8(bN)
i:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dC
	bO = Fn2593(m, b+112, 64072, 8)
	a = m.M
	if bO == 0 {
		goto s
	}
	if z != 33 {
		goto ab
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dE
	n = b + 832
	bP = 0
	bQ = m.G0
	e = bQ - 48
	m.G0 = e
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	d0 = *(*float64)(unsafe.Add(a, uint32(b+96)))
	A = ac + base.I32_trunc_sat_f64_u(d0)
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if bR == bP {
		goto ac
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bS != 0 {
		goto ad
	}
ac:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ax
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ax
g:
	az = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az
	dF = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dF
	ad = base.I32_wrap_i64(az)
	if ad == 33 {
		goto ae
	}
	if ad != 6 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665034322607079424
t:
	m.G0 = e + 48
	dI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dJ
	bU = Fn2593(m, b+80, 64280, 8)
	a = m.M
	C = base.F64_convert_i32_s(bU)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = C
	if base.F64_eq(C, float64(0)) != 0 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, _consts[30]))
	bW = Fn2579(m, bV+25, g)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(bW)
ah:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dP
	goto b
U:
	if o == 6 {
		goto ai
	}
	aH = float64(0)
aj:
	aI = aH
	goto Z
W:
	bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = *(*int64)(unsafe.Add(a, uint32(X+bG)))
	if i == 0 {
		at = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = at
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = at
		goto f
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto f
	}
	if i&4398046511104 != 0 {
		Fn2482(m, d+32, i)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
Y:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665051914793123840
	goto r
X:
	dk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dl
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	dY = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dY))
	goto r
ai:
	aH = float64(1)
	goto aj
s:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	dK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dL
	dM = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dM
	dN = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dN
	Fn1682(m, b+1008, b+64, b+48, b+32)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto ah
ab:
	if z == 6 {
		goto ak
	}
	aJ = float64(0)
al:
	C = aJ
	goto ag
ad:
	bT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = *(*int64)(unsafe.Add(a, uint32(ac+bT)))
	if j == 0 {
		ay = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = ay
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ay
		goto g
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
		goto g
	}
	if j&4398046511104 != 0 {
		Fn2482(m, e+32, j)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
af:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665051914793123840
	goto t
ae:
	dG = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dH
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	d1 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d1))
	goto t
ak:
	aJ = float64(1)
	goto al
}
func Fn1025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, bj, b, ae, R, af, ag, S, A, bk, bl, bm, bn, n, bo, ah int32
	var B, ai, c, g, v, w, aj, d, ak, al, o, bp, bq, br, am, bs int32
	var an, C, bt, bu, ao, p, bv, bw, bx, ap, by, aq, ar, as, at, e int32
	var bz, x, au, q, bA, bB, bC, av, bD, aw, ax, bE, ay, az, T, bF int32
	var bG, aA, aB, U, D, bH, bI, bJ, bK, y, bL, aC, E, aD, z, aE int32
	var r, bM, bN, bO, aF, bP, aG, F, bQ, aH, s, bR, bS, bT, aI, bU int32
	var aJ, aK, bV, aL, bW, aM, bX, G, bY, V, bZ, b0, b1, H, I, b2 int32
	var aN, aO, aP, aQ, b3, b4, W, b5, aR, aS, b6, b7, b8, aT, aU, aV int32
	var b9, aW, J, aX, aY, K, ca, cb, X, cc, L, N, cd, ce, O, cf int32
	var cg, aZ, Y, a0, Z, a1, P, ch, ci int32
	var t, h, a2, cj, ck, cl, a3, cm, cn, i, a4, co, cp, cq, cr, cs int64
	var a5, ct, cu, j, a6, cv, cw, cx, cy, cz, a7, cA, cB, a8, cC, cD int64
	var cE, a9, ba, cF, k, bb, cG, cH, cI, cJ, cK, bc, cL, cM, l, bd int64
	var cN, cO, cP, cQ, cR, be, cS, cT, bf, cU, cV, cW, bg, cX, cY, bh int64
	var cZ int64
	var c0, f, aa, c1, u, ab, Q, c2, bi, ac, c3, c4, c5, c6, c7, c8 float64
	var c9, da, db float64
	_, _ = bu, b1
	ad = 0
	t = 0
	bj = m.G0
	b = bj - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	ae = 8
	R = Fn1018(m, ae, ad)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[17]))))
	S = af * 12
	A = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[18])))
	bk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	if uint32(bk) <= uint32(A) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[18]))) = A + ag
	bl = *(*int32)(unsafe.Add(a, _consts[20]))
	bm = 72
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(A)>>4)))) = uint8(bm)
	n = A
y:
	bo = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ah + n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ae
	ai = n + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(B))) = ad
	base.MemoryFill(m, ah+ai, int32(0), int32(64))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(n)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	c0 = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = c + base.I32_trunc_sat_f64_u(c0)
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v < 1 {
		goto n
	}
	w = c + n
	f = base.F64_convert_i32_s(l1)
	aj = 0
	d = aj
	ak = aj
o:
	aa = base.F64_convert_i32_s(d)
	if -1 < d {
		o = d
		goto z
	}
	if base.F64_gt(aa, float64(0)) != 0 {
		goto A
	}
	al = 0
B:
	o = al
z:
	if 2147483646 < uint32(o) {
		goto p
	}
	if base.F64_ne(aa, base.F64_convert_i32_u(o)) != 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bp) <= uint32(o) {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bq) <= uint32(o) {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+br+o<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
d:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cn
D:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	an = base.I32_trunc_sat_f64_u(c1)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(an)
	C = c + an
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.F64_eq(base.F64_convert_i32_u(bt), f) != 0 {
		goto E
	}
	bu = base.B2i32(-1 < l1)
	if -1 < l1 {
		p = l1
		goto F
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto G
	}
	ao = 0
H:
	p = ao
F:
	if 2147483646 < uint32(p) {
		goto q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(p)) != 0 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bv) <= uint32(p) {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bw) <= uint32(p) {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bx+p<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
f:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cu
J:
	u = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto r
	}
	e = base.I32_trunc_sat_f64_s(u)
K:
	ab = base.F64_convert_i32_s(e)
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if bz == 0 {
		goto L
	}
	Q = float64(0)
	x = 0
M:
	if -1 < x {
		q = x
		goto N
	}
	if base.F64_gt(Q, float64(0)) != 0 {
		goto O
	}
	au = 0
P:
	q = au
N:
	if 2147483646 < uint32(q) {
		goto s
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(q)) != 0 {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bA) <= uint32(q) {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bB) <= uint32(q) {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+bC+q<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
h:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cB
R:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ab
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	cC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	cE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cE
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+376)))
	aw = Fn2607(m, b+160, b+144)
	a = m.M
	if aw != 2 {
		ay = aw
		goto S
	}
	if a9 == 2 {
		goto i
	}
	if a9&4294967167 != 67 {
		goto i
	}
	if e != 0 {
		goto i
	}
	ax = base.I32_trunc_sat_f64_u(c2)
	if ax == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+ax)))
	ay = base.B2i32(bE == 0)
S:
	if ay != 0 {
		goto t
	}
i:
	az = x + 1
	if az < x {
		goto T
	}
	T = az
U:
	bi = base.F64_convert_i32_s(T)
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(bi, base.F64_convert_i32_u(bF)) != 0 {
		Q = bi
		x = T
		goto M
	}
L:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ab
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	cF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cF
	Fn2586(m, b+432, n, b+128)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[17]))))
	U = aA * 12
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	bH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
	if uint32(bH) <= uint32(D) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18]))) = D + aB
	bI = *(*int32)(unsafe.Add(a, _consts[20]))
	bJ = 72
	*(*uint8)(unsafe.Add(a, uint32(bI+int32(uint32(D)>>4)))) = uint8(bJ)
	y = D
W:
	bL = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aC + y
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	aD = y + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	base.MemoryFill(m, aC+aD, int32(0), int32(32))
	if v <= d {
		goto X
	}
	z = d
Y:
	ac = base.F64_convert_i32_s(z)
	if -1 < z {
		r = z
		goto Z
	}
	if base.F64_gt(ac, float64(0)) != 0 {
		goto aa
	}
	aE = 0
ab:
	r = aE
Z:
	if 2147483646 < uint32(r) {
		goto u
	}
	if base.F64_ne(ac, base.F64_convert_i32_u(r)) != 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bM) <= uint32(r) {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bN) <= uint32(r) {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+bO+r<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
k:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cM
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 72
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aG = base.I32_trunc_sat_f64_u(c3)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(aG)
	F = c + aG
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.F64_gt(base.F64_convert_i32_u(bQ), f) == 0 {
		goto b
	}
	if -1 < l1 {
		s = l1
		goto ae
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto af
	}
	aH = 0
ag:
	s = aH
ae:
	if 2147483646 < uint32(s) {
		goto v
	}
	if base.F64_ne(f, base.F64_convert_i32_u(s)) != 0 {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bR) <= uint32(s) {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bS) <= uint32(s) {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bT+s<<3)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
m:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cT
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ab
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	cU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	cW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cW
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+376)))
	aJ = Fn2607(m, b+48, b+32)
	a = m.M
	if aJ != 2 {
		aL = aJ
		goto aj
	}
	if bg == 2 {
		goto b
	}
	if bg&4294967167 != 67 {
		goto b
	}
	if e != 0 {
		goto b
	}
	aK = base.I32_trunc_sat_f64_u(c4)
	if aK == 0 {
		goto ak
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+aK)))
	aL = base.B2i32(bV == 0)
aj:
	if aL == 0 {
		goto b
	}
ak:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cY
	Fn2586(m, b+432, y, b+16)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
b:
	aM = z + 1
	if v != aM {
		z = aM
		goto Y
	}
X:
	bX = 0
	G = Fn1018(m, 9, bX)
	a = m.M
	bY = m.G0
	V = bY - 16
	m.G0 = V
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if bZ&2 != 0 {
		goto al
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = b0
am:
	b9 = 0
	aW = Fn1018(m, 1, b9)
	a = m.M
	c8 = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(aV+aW*24+base.I32_trunc_sat_f64_u(c8))+4)) = e
	J = aW
an:
	m.G0 = V + 16
	aX = c + G*24
	c9 = *(*float64)(unsafe.Add(a, _consts[48]))
	aY = base.I32_trunc_sat_f64_u(c9)
	K = aX + aY
	ca = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ca != -1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = J
ap:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(y)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = cZ
	X = Fn1025(m, b, l1+1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, _consts[48]))
	L = base.I32_trunc_sat_f64_u(da)
	N = aX + L
	cd = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if cd != -1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = X
ar:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = X
	O = c + R*24 + L
	cf = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if cf != -1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = G
at:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = G
t:
	aZ = d + 1
	if aZ < d {
		goto au
	}
	Y = aZ
av:
	if Y < v {
		d = Y
		goto o
	}
	if ak&1 == 0 {
		goto n
	}
aw:
	a0 = 0
	Z = Fn1018(m, a0, a0)
	a = m.M
	db = *(*float64)(unsafe.Add(a, _consts[48]))
	a1 = base.I32_trunc_sat_f64_u(db)
	P = c + R*24 + a1
	ch = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if ch != -1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = Z
ay:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = Z
n:
	m.G0 = b + 448
	return R
x:
	bn = Fn2503(m, ag, 72)
	a = m.M
	n = bn
	goto y
A:
	al = -1
	goto B
c:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	goto d
p:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aa
	cj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	Fn1121(m, b+368, b+256, b+240)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto D
C:
	if h&4398046511104 != 0 {
		am = b + 432
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
a:
	return 0
e:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	goto f
E:
	aq = 1
	ar = d + aq
	if ar < v {
		d = ar
		ak = aq
		goto o
	}
	goto aw
G:
	ao = -1
	goto H
q:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = f
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	co = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	cq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cq
	Fn1121(m, b+432, b+224, b+208)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	goto J
I:
	if i&4398046511104 != 0 {
		ap = b + 432
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
r:
	if base.F64_lt(u, float64(0)) != 0 {
		goto az
	}
	as = 2147483647
aA:
	if base.F64_ne(u, u) != 0 {
		goto aB
	}
	at = as
aC:
	e = at
	goto K
az:
	as = -2147483648
	goto aA
aB:
	at = 0
	goto aC
O:
	au = -1
	goto P
g:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	goto h
s:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Q
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	cv = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	cx = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	Fn1121(m, b+432, b+192, b+176)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cz
	goto R
Q:
	if j&4398046511104 != 0 {
		av = b + 432
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
T:
	T = 2147483647
	goto U
V:
	bK = Fn2503(m, aB, 72)
	a = m.M
	y = bK
	goto W
aa:
	aE = -1
	goto ab
j:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	goto k
u:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	cG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(l0)))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cG
	Fn1121(m, b+432, b+112, b+96)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cK
	goto ad
ac:
	if k&4398046511104 != 0 {
		aF = b + 432
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
af:
	aH = -1
	goto ag
l:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	goto m
v:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = f
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	cN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	cP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	Fn1121(m, b+432, b+80, b+64)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cR
	goto ai
ah:
	if l&4398046511104 != 0 {
		aI = b + 432
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
al:
	b1 = 0
	H = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn1020(m, V, 1)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*int32)(unsafe.Add(a, _consts[49]))
	c5 = *(*float64)(unsafe.Add(a, _consts[50]))
	aN = b2<<3 + base.I32_trunc_sat_f64_u(c5)
	aO = 2147483647
	if uint32(aN) < uint32(aO) {
		goto aD
	}
	aP = aO
aE:
	aQ = I + aP
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[49]))
	W = 1
	*(*int32)(unsafe.Add(a, _consts[49])) = b4 + W
	b5 = *(*int32)(unsafe.Add(a, _consts[47]))
	aR = Fn1178(m, H, W, base.B2i32(b5&144 == b3))
	a = m.M
	if W < aR {
		goto w
	}
	c6 = *(*float64)(unsafe.Add(a, _consts[50]))
	aS = I + base.I32_trunc_sat_f64_u(c6) + H<<3
	b6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if b6 != e {
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if b7 == e {
		goto aF
	}
w:
	b8 = 0
	aT = Fn1018(m, 2, b8)
	a = m.M
	c7 = *(*float64)(unsafe.Add(a, _consts[48]))
	aU = I + aT*24 + base.I32_trunc_sat_f64_u(c7)
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = H
	J = aT
	goto an
aD:
	aP = aN
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[49])) = H
	aV = I
	goto am
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(c+cb*24+aY)+16)) = J
	goto ap
aq:
	ce = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(c+ce*24+L)+16)) = X
	goto ar
as:
	cg = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(c+cg*24+L)+16)) = G
	goto at
au:
	Y = 2147483647
	goto av
ax:
	ci = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(c+ci*24+a1)+16)) = Z
	goto ay
}
func Fn1211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, av, aw, ax, ay, g, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, N, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, O, p, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, q, P, bT, bU, bV int64
	var bW, bX, bY, bZ, Q, R, b0, b1, S, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, T, U, ce, cf int64
	var cg, b, E, V, ch, W, ci, X, cj, ck, r, s, Y, cl, t, u int32
	var j, Z, aa, k, F, ab, ac, G, ad, ae, af, H, cm, cn, co, v int32
	var ag, cp, w, x, l, ah, ai, n, I, aj, ak, J, al, am, an, y int32
	var cq, cr, cs, ao, ap, o, ct, cu, cv, cw, cx, cy, cz, aq, ar, K int32
	var z, cA, cB, cC, cD, A, cE, as, B, at, cF, cG, cH, cI int32
	var cJ, L, cK, C, h, c, cL, D, i, d, cM, e, au, cN float64
	f = 0
	cg = m.G0
	b = cg - 880
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E&-129 == 67 {
		goto b
	}
	if E < 6 {
		goto b
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = 0
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cJ) != V) == V {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ay
	Fn1164(m, b+864, b+720, b+704)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if g == 1 {
		goto e
	}
	if base.I32_wrap_i64(g) != 6 {
		goto s
	}
	W = base.I32_trunc_sat_f64_u(L)
	if W != 62848 {
		X = W
		goto j
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn1034(m, l0, b+96, b+80, b+64)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
f:
	m.G0 = b + 880
	return
b:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aM&4294967167 == 67 {
		goto t
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN&4294967167 != 67 {
		goto u
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aP
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aT
t:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = r + base.I32_trunc_sat_f64_u(cK)
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if Y != -1 {
		H = Y
		goto k
	}
	C = float64(0)
	cl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(r+(cl-t)+-4)))
	if u < 0 {
		c = C
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= j {
		goto w
	}
	k = 1
g:
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < F {
		goto x
	}
	if u < t {
		c = C
		goto c
	}
	h = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(k)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto l
	}
	G = base.I32_trunc_sat_f64_s(h)
y:
	if G < 0 {
		c = C
		goto c
	}
	ad = G
z:
	c = base.F64_convert_i32_u(ad)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto m
	}
	H = base.I32_trunc_sat_f64_s(c)
k:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU&4294967167 != 67 {
		goto A
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aW
B:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a0
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn == 6 {
		goto C
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a1&4294967167 != 67 {
		goto D
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a3
E:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a7
C:
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = r + base.I32_trunc_sat_f64_u(cL)
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag != -1 {
		y = ag
		goto n
	}
	D = float64(0)
	cp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(r+(cp-w)+-4)))
	if x < 0 {
		d = D
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= l {
		goto F
	}
	n = 1
h:
	I = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < I {
		goto G
	}
	if x < w {
		d = D
		goto d
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(n)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto o
	}
	J = base.I32_trunc_sat_f64_s(i)
H:
	if J < 0 {
		d = D
		goto d
	}
	al = J
I:
	d = base.F64_convert_i32_u(al)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	y = base.I32_trunc_sat_f64_s(d)
n:
	if y != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
	e = float64(0)
K:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_s(e)
L:
	if o != -1 {
		goto M
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto f
a:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	aF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn1689(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto f
j:
	if g != 7 {
		goto e
	}
	if X == 0 {
		goto b
	}
	goto e
s:
	if g == 0 {
		goto b
	}
	X = base.I32_trunc_sat_f64_u(L)
	goto j
u:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aR
	Fn982(m, b+864, b+688)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto v
w:
	if !(85 <= uint32(j)) {
		k = 2
		goto g
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto g
	}
	if j == 90 {
		goto N
	}
	Z = 8
O:
	if j == 89 {
		goto P
	}
	aa = Z
Q:
	k = aa
	goto g
N:
	Z = 4
	goto O
P:
	aa = 2
	goto Q
l:
	if base.F64_lt(h, float64(0)) != 0 {
		goto R
	}
	ab = 2147483647
S:
	if base.F64_ne(h, h) != 0 {
		goto T
	}
	ac = ab
U:
	G = ac
	goto y
x:
	if F*k+t <= u {
		ad = F
		goto z
	}
	c = C
	goto c
R:
	ab = -2147483648
	goto S
T:
	ac = 0
	goto U
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto V
	}
	ae = 2147483647
W:
	if base.F64_ne(c, c) != 0 {
		goto X
	}
	af = ae
Y:
	H = af
	goto k
V:
	ae = -2147483648
	goto W
X:
	af = 0
	goto Y
A:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aY
	Fn982(m, b+864, b+672)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto B
D:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a5
	Fn982(m, b+864, b+656)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto E
F:
	if !(85 <= uint32(l)) {
		n = 2
		goto h
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto h
	}
	if l == 90 {
		goto Z
	}
	ah = 8
aa:
	if l == 89 {
		goto ab
	}
	ai = ah
ac:
	n = ai
	goto h
Z:
	ah = 4
	goto aa
ab:
	ai = 2
	goto ac
o:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ad
	}
	aj = 2147483647
ae:
	if base.F64_ne(i, i) != 0 {
		goto af
	}
	ak = aj
ag:
	J = ak
	goto H
G:
	if I*n+w <= x {
		al = I
		goto I
	}
	d = D
	goto d
ad:
	aj = -2147483648
	goto ae
af:
	ak = 0
	goto ag
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ah
	}
	am = 2147483647
ai:
	if base.F64_ne(d, d) != 0 {
		goto aj
	}
	an = am
ak:
	y = an
	goto n
ah:
	am = -2147483648
	goto ai
aj:
	an = 0
	goto ak
J:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cq != 195 {
		goto al
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bd
	Fn1072(m, b+848, b+592, b+576, b+560)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
am:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bl
	cM = *(*float64)(unsafe.Add(a, uint32(b)+800))
	e = cM
	goto K
al:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	Fn1106(m, b+848, b+640, b+624, b+608)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto am
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto an
	}
	ao = 2147483647
ao:
	if base.F64_ne(e, e) != 0 {
		goto ap
	}
	ap = ao
aq:
	o = ap
	goto L
an:
	ao = -2147483648
	goto ao
ap:
	ap = 0
	goto aq
M:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	au = base.F64_convert_i32_s(o)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = au
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ct != 195 {
		goto ar
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	Fn1562(m, b+832, b+496, b+480, b+464)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
as:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = au
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = O
	if cw != 6 {
		goto at
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = p
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bE
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bJ
	Fn2439(m, b+864, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if bK&4294967167 != 67 {
		goto au
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bM
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	Fn1167(m, b+784, b+256, b+240)
	a = m.M
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(o + y)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(H)
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cG != 195 {
		goto av
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b7
	Fn1562(m, b+832, b+176, b+160, b+144)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
r:
	T = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	ce = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn1167(m, l0, b+128, b+112)
	a = m.M
	goto f
ar:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	Fn1111(m, b+832, b+544, b+528, b+512)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto as
at:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	Fn1093(m, b+848, b+448, 36)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_ne(cN, float64(0)) != 0 {
		goto aw
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bS
	goto i
au:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	Fn982(m, b+736, b+272)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto i
aw:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[17]))))
	K = aq * 12
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	if uint32(cA) <= uint32(z) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18]))) = z + ar
	cB = *(*int32)(unsafe.Add(a, _consts[20]))
	cC = 72
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(z)>>4)))) = uint8(cC)
	A = z
ay:
	cE = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	B = as + A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	at = A + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, as+at, int32(0), int32(32))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(A)
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	bX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	Fn1192(m, b+736, b+432, b+416, o, b+400, b+384, b+368)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto i
ax:
	cD = Fn2503(m, ar, 72)
	a = m.M
	A = cD
	goto ay
av:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	Fn1111(m, b+832, b+224, b+208, b+192)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn1226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, A, x, f, X, Y, Z, aa, B, C, D, ab, ac, ad, l, ae int64
	var E, af, ag, ah, g, F, ai, aj, ak, G, al, am, an, ao, n, ap int64
	var aq, H, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, I, aM, aN, aO, aP, aQ, J, aR, aS int64
	var K, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, L, a6 int64
	var a7, a8, a9, ba, N, bb, bc, bd, be, o, O, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var p int64
	var bA, b, bB, y, bC, bD, bE, bF, q, r, bG, P, h, e, bH, bI int32
	var bJ, bK, Q, i, bL, bM, bN, R, bO, bP, bQ, bR, S, s, bS, bT int32
	var bU, bV, bW, T, t, bX, bY, U, z, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6 int32
	var b7, k, u, b8, v, d, b9, ca, V, j, cb, cc, W, w float64
	_ = bK
	c = 0
	bA = m.G0
	b = bA - 992
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bB != 0 {
		goto o
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l3))) = A
o:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	if x != 7 {
		goto p
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b7) == 0 {
		goto h
	}
p:
	y = base.I32_wrap_i64(x)
	if uint32(y+-1) < 2 {
		goto i
	}
	if y == 195 {
		goto i
	}
	if y != 67 {
		goto q
	}
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	Fn1365(m, b+768, b+656, b+640, b+624)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
r:
	B = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	Fn1122(m, b+976, b+608)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bE != 6 {
		goto s
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = k
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = D
	ab = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	ad = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ad
	Fn1220(m, b+976, b+592, b+576)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+976))
	l = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if base.I32_wrap_i64(l) != 72 {
		goto c
	}
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(b)+952)))
	if ae != 72 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = base.I32_trunc_sat_f64_u(u)
	bG = *(*int32)(unsafe.Add(a, uint32(q+r)+12))
	if bG != 0 {
		goto c
	}
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	P = base.I32_trunc_sat_f64_u(b8)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(P)
	v = base.F64_convert_i32_u(r)
	if base.F64_gt(k, float64(0)) == 0 {
		p = E
		w = v
		goto d
	}
	h = q + P
	e = 0
	d = float64(0)
t:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bH) <= uint32(e) {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bI) <= uint32(e) {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int64)(unsafe.Add(a, uint32(q+bJ+e<<3)))
	if af == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = v
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	bK = base.B2i32(-1 < e)
	if -1 < e {
		i = e
		goto u
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto v
	}
	Q = 0
w:
	i = Q
u:
	if 2147483646 < uint32(i) {
		goto j
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bL) <= uint32(i) {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bM) <= uint32(i) {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = *(*int64)(unsafe.Add(a, uint32(q+bN+i<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g
g:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aS
y:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	Fn2439(m, b+896, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if -1 < e {
		t = e
		goto z
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto A
	}
	T = 0
B:
	t = T
z:
	if 2147483646 < uint32(t) {
		goto k
	}
	if base.F64_ne(d, base.F64_convert_i32_u(t)) != 0 {
		goto k
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	Fn2578(m, r, t, b+208)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a5
b:
	U = e + 1
	if U < e {
		goto C
	}
	z = U
D:
	V = base.F64_convert_i32_s(z)
	if base.F64_gt(k, V) != 0 {
		e = z
		d = V
		goto t
	}
	p = 72
	w = v
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 992
	return
E:
	Fn2501(m, 42, 6960)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2501(m, 42, 7032)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if base.F64_gt(k, float64(0)) == 0 {
		p = l
		w = u
		goto d
	}
	j = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = j
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	bb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = N
	bd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
	Fn1123(m, b+976, b+560, b+544)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_eq(cb, float64(0)) != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = j
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = be
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	if o == 0 {
		goto l
	}
	if o != 7 {
		goto H
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(cc) == 0 {
		goto l
	}
H:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = j
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = O
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	bh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bh
	Fn1124(m, b+976, b+528, b+512)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = j
	if base.I32_wrap_i64(o) != 6 {
		goto E
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	Fn2439(m, b+784, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bz
	Fn1125(m, b+976, b+416, b+400, b+384)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
G:
	W = base.F64_add(j, float64(1))
	if base.F64_lt(W, k) != 0 {
		j = W
		goto F
	}
	p = l
	w = u
	goto d
h:
	Fn2501(m, 42, 5200)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aa
	goto r
a:
	return
s:
	Fn2501(m, 42, 6928)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = J
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = d
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	al = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	an = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn1123(m, b+976, b+192, b+176)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_eq(b9, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ao
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n
	if n == 0 {
		goto m
	}
	if n != 7 {
		goto I
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		goto m
	}
I:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aq
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	ar = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	at = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	Fn1121(m, b+976, b+160, b+144)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = d
	if base.I32_wrap_i64(n) != 6 {
		goto J
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	Fn2439(m, b+832, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if -1 < e {
		s = e
		goto K
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto L
	}
	S = 0
M:
	s = S
K:
	if 2147483646 < uint32(s) {
		goto n
	}
	if base.F64_ne(d, base.F64_convert_i32_u(s)) != 0 {
		goto n
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	Fn2578(m, r, s, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aL
	goto b
v:
	Q = -1
	goto w
j:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = d
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	ai = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	ak = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	Fn1121(m, b+864, b+368, b+352)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto y
x:
	if g&4398046511104 != 0 {
		R = b + 976
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
J:
	Fn2501(m, 42, 6960)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2501(m, 42, 7032)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	S = -1
	goto M
n:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = d
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	aM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	Fn1126(m, b+816, b+48, b+32, b+16)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
A:
	T = -1
	goto B
k:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = L
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	Fn1126(m, b+880, b+256, b+240, b+224)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
C:
	z = 2147483647
	goto D
}
func Fn1230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, z, w, e, ab, ac, ad, ae, A, B, o, C, af, ag, ah, p int64
	var D, ai, q, aj, ak, E, al, am, an, ao, F, ap, aq, ar, G, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, H, r, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, f, aT, aU, aV int64
	var aW, I, aX, aY, aZ, J, a0, a1, a2, a3, a4, K, s, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, L, bg, bh, N, t, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, b, bu, x, bv, bw, bx, u, O, by, bz, bA, bB, bC, y, bD int32
	var bE, P, bF, bG, bH, bI, bJ, bK, bL, bM, Q, g, R, S, v, bN int32
	var bO, bP, T, h, bQ, bR, bS, U, bT, bU, bV, bW, bX int32
	var bY, i, bZ, V, W, j, k, X, Y, l, n, b0, Z, b1, c, b2 float64
	var aa float64
	d = 0
	bt = m.G0
	b = bt - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu != 0 {
		goto o
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l3))) = z
o:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto f
	}
	if w != 7 {
		goto p
	}
	bY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bY) == 0 {
		goto f
	}
p:
	x = base.I32_wrap_i64(w)
	if uint32(x+-1) < 2 {
		goto g
	}
	if x == 195 {
		goto g
	}
	if x != 67 {
		goto q
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ac
	Fn1365(m, b+800, b+672, b+656, b+640)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
r:
	A = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	Fn1122(m, b+944, b+624)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bx != 6 {
		goto s
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+944))
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = u + base.I32_trunc_sat_f64_u(bZ)
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(by)
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	C = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	af = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = af
	V = float64(0)
	bz = Fn2605(m, b+608, b+592)
	a = m.M
	if base.F64_ne(i, V) != 0 {
		goto t
	}
	if bz == -1 {
		goto u
	}
t:
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bA)
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	D = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	ai = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	bB = Fn2605(m, b+576, b+560)
	a = m.M
	if bB != -1 {
		l = V
		goto h
	}
	W = float64(0)
	q = 2
	j = W
	k = W
v:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = q
	if 1 < uint64(q+-1) {
		goto w
	}
	X = float64(0)
	y = base.F64_gt(k, X) | base.F64_lt(k, X) ^ 1
i:
	if base.F64_lt(j, i) == 0 {
		goto j
	}
	if y == 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = j
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	al = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	Fn1123(m, b+944, b+48, b+32)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+952))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_eq(Y, float64(0)) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = j
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	ar = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn1124(m, l0, b+16, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
x:
	q = ao
	j = base.F64_add(j, float64(1))
	k = Y
	goto v
b:
	m.G0 = b + 960
	return
y:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 72
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	Q = base.I32_trunc_sat_f64_u(b1)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(Q)
	if base.F64_lt(l, i) == 0 {
		goto b
	}
	g = u + Q
	c = l
z:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	v = base.I32_trunc_sat_f64_s(c)
A:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bN) <= uint32(v) {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bO) <= uint32(v) {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = *(*int64)(unsafe.Add(a, uint32(u+bP+v<<3)))
	if aQ == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	h = base.I32_trunc_sat_f64_u(c)
B:
	if 2147483646 < uint32(h) {
		goto m
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bQ) <= uint32(h) {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bR) <= uint32(h) {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(u+bS+h<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
e:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bh
D:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = t
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	bo = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	Fn2440(m, b+944, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
n:
	aa = base.F64_add(c, float64(1))
	if base.F64_lt(aa, i) != 0 {
		c = aa
		goto z
	}
	goto b
E:
	Fn2501(m, 42, 39128)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2501(m, 42, 39128)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2501(m, 42, 39096)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 5200)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ae
	goto r
a:
	return
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if P == 72 {
		goto y
	}
	if base.F64_lt(l, i) == 0 {
		goto b
	}
	n = l
F:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = n
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = G
	as = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = au
	Fn1123(m, b+944, b+528, b+512)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_eq(b0, float64(0)) != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = n
	if base.B2i32(P|128 == 195) == 0 {
		goto H
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	Fn1086(m, b+832, b+496, b+480)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
I:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = n
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	aH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	aL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	Fn2440(m, b+944, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
G:
	Z = base.F64_add(n, float64(1))
	if base.F64_lt(Z, i) != 0 {
		n = Z
		goto F
	}
	goto b
J:
	if base.F64_eq(k, float64(0)) != 0 {
		goto E
	}
	l = j
	goto h
w:
	if base.B2i32(q == 0) != 0 {
		y = 1
		goto i
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ak
	bC = Fn2487(m, b+544)
	a = m.M
	y = base.B2i32(bC == 0)
	goto i
j:
	goto J
H:
	az = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	Fn1121(m, b+944, b+464, b+448)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aE
	goto I
k:
	if base.F64_lt(c, float64(0)) != 0 {
		goto K
	}
	R = 2147483647
L:
	if base.F64_ne(c, c) != 0 {
		goto M
	}
	S = R
N:
	v = S
	goto A
K:
	R = -2147483648
	goto L
M:
	S = 0
	goto N
d:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = L
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = c
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = I
	aX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	Fn1123(m, b+944, b+208, b+192)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_eq(b2, float64(0)) != 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = J
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	Fn1121(m, b+832, b+176, b+160)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = s
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	bb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	Fn2440(m, b+944, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto n
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto O
	}
	T = 0
P:
	h = T
	goto B
O:
	T = -1
	goto P
m:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	Fn1121(m, b+848, b+336, b+320)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto D
C:
	if f&4398046511104 != 0 {
		U = b + 944
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
}
func Fn1238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, S, T, n, U, bh, bi, bj, bk, bl, bm, w, V, W, bn, bo int64
	var X, Y, bp, bq, br, bs, Z, bt, bu, aa, ab, o, bv, bw, bx, by int64
	var ac, bz, bA, bB, bC, ad, ae, af, bD, bE, bF, ag, ah, ai, aj, bG int64
	var ak, al, am, bH, an, ao, bI, bJ, bK, bL, bM, bN, ap, aq, bO, bP int64
	var bQ, bR, ar int64
	var bS, b, x, as, c, bT, bU, bV, bW, bX, y, bY, bZ, b0, b1, z int32
	var b2, d, b3, b4, at, au, av, aw, b5, b6, b7, b8, b9, ca, cb, cc int32
	var A, ax, B, ay, az, p, cd, aA, aB, C, D, ce, aC, E, aD, aE int32
	var f, g, aF, q, aG, cf, aH, h, F, cg, aI, ch, aJ, aK, ci, aL int32
	var r, cj, G, H, s, aM, aN, ck, t, I, u, cl, aO, i, aP, aQ int32
	var cm, aR, aS, cn, aT, J, co, cp, aU, K, aV, aW, j, aX, cq, cr int32
	var L, N, O, cs, aY, ct, k, cu, aZ, a0, a1, a2, v, cv, P, Q int32
	var cw, a3, a4, cx, a5, a6, cy, a7, a8, cz, a9, ba, bb, cA, cB, cC int32
	var cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, bc, bd, be, bf, cM, bg, cN, l, e, cO float64
	R = 0
	bS = m.G0
	b = bS - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	x = base.I32_wrap_i64(S)
	if x&-129 == 67 {
		goto e
	}
	if x < 6 {
		goto e
	}
	T = S & 4294967295
	cH = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = base.I32_trunc_sat_f64_u(cH)
	if base.B2i32(T == 7)&base.B2i32(as == 0) != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = *(*float64)(unsafe.Add(a, uint32(l3)))
	bT = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cI))))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(bT)
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = U
	bh = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bU = Fn2607(m, b+464, b+448)
	a = m.M
	switch bU {
	case 0, 2:
		goto q
	default:
	}
	Fn2501(m, 42, 43472)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2501(m, 42, 43568)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	m.G0 = b + 688
	return
b:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	Fn1241(m, b+672, b+256)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(cO, float64(0)) != 0 {
		goto r
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	aq = 4676197664163889152
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aq
	bO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bR
	Fn1516(m, b+672, b+240, b+224, b+208, 14)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto c
f:
	Fn2501(m, 42, 37512)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2501(m, 42, 43528)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 43416)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bW = Fn1313(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if T != 7 {
		goto t
	}
	if bW == as {
		goto s
	}
t:
	if x != 33 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4676197664163889152
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y&-129 == 67 {
		goto f
	}
	if y < 6 {
		goto f
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cJ) == 0) != 0 {
		goto f
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	Fn1141(m, b+592, b+192, b+176)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if bZ != 0 {
		goto j
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(cK) != 0 {
		goto j
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b0 = 7
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	z = Fn2481(m, b1, b0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	d = c + z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976972804
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bm)
	b3 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(b3)
	b4 = 514
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(b4)
	at = z + 16
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto v
	}
	av = au
w:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cL
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(z)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if aw != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = -536561674348440
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = -536561674348456
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = 4508513069957124
	V = 4697259256070537216
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = V
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	bn = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn1456(m, b+672, b+80, 1049632, b+64)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
y:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = X
	Y = 4676197664163889152
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Y
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	Fn1239(m, b+672, b+48, b+32, b+16)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(Z+-1) {
		goto z
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+672))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) != 1 {
		goto g
	}
	goto c
a:
	return
u:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bC
	Fn1129(m, b+672, b+432)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 7
	cM = *(*float64)(unsafe.Add(a, uint32(b)+672))
	A = base.I32_trunc_sat_f64_u(cM)
	bg = base.F64_convert_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bg
	ax = 43400
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	ay = B + ax
	if B < 4 {
		C = 374761393
		D = ax
		goto A
	}
	az = 374761393
	p = 43404
B:
	cd = *(*int32)(unsafe.Add(a, uint32(c+p)))
	aA = base.I32_rotl(cd*-1028477379+az, int32(17)) * 668265263
	aB = p + 4
	if aB <= ay {
		az = aA
		p = aB
		goto B
	}
	C = aA
	D = p + 0
A:
	if D == ay {
		E = C
		goto C
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+D)+4))
	aC = -1
	E = base.I32_rotl(ce&int32(int64(aC<<(uint(B<<3)%32))^int64(aC))*-1028477379+C, int32(17)) * 668265263
C:
	if A == 0 {
		goto b
	}
	aD = (int32(uint32(E)>>15) ^ E) * -2048144777
	aE = (int32(uint32(aD)>>13) ^ aD) * -1028477379
	f = int32(uint32(aE)>>16) ^ aE
	g = c + A
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	switch aF {
	case 0:
		goto D
	case 1:
		goto b
	default:
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[21]))
	a0 = aF * 24
	a1 = aZ + a0
	a2 = c + a1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+6)))
	if 11 < uint32(v) {
		goto E
	}
	if v == 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	P = 0
	Q = c + cv + 8
F:
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cw == f {
		goto G
	}
	a3 = P + 1
	if v != a3 {
		P = a3
		Q = Q + 12
		goto F
	}
	goto b
j:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	ab = 4676197664163889152
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ab
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	Fn1240(m, b+544, b+160, b+144, b+128, b+112)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(ac+-1) {
		goto H
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) != 1 {
		goto h
	}
	goto c
v:
	av = at
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aw)
	goto y
g:
	Fn2501(m, 42, 43568)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if Z == 0 {
		goto g
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	b7 = Fn2487(m, b)
	a = m.M
	if b7 != 0 {
		goto c
	}
	goto g
h:
	Fn2501(m, 42, 56984)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if ac == 0 {
		goto h
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	ca = Fn2487(m, b+96)
	a = m.M
	if ca != 0 {
		goto c
	}
	goto h
i:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	ao = 4676197664163889152
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ao
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bL
	Fn1126(m, b+672, b+304, b+288, b+272)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto c
k:
	if bb == 0 {
		goto b
	}
	goto i
l:
	if base.F64_lt(e, float64(0)) != 0 {
		goto I
	}
	a9 = 2147483647
J:
	if base.F64_ne(e, e) != 0 {
		goto K
	}
	ba = a9
L:
	bb = ba
	goto k
D:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bg
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aG&8 != 0 {
		goto M
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = cf * 20
	if aH < 1 {
		goto b
	}
	h = q
N:
	F = c + h
	cg = *(*int32)(unsafe.Add(a, uint32(F)))
	if cg != f {
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if aI == 43400 {
		k = h
		goto d
	}
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(F+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(aI)
	ae = 4676197664163889152
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ad
	bD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bD
	ch = Fn2594(m, b+368, b+352)
	a = m.M
	if ch != 0 {
		k = h
		goto d
	}
O:
	aJ = h + 20
	if aJ < aH+q {
		h = aJ
		goto N
	}
	goto b
d:
	if k == 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-cu), float64(20)), float64(1))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto l
	}
	bb = base.I32_trunc_sat_f64_s(e)
	goto k
M:
	if aG&32 == 0 {
		goto P
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	aK = b + 672
	ci = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	cN = *(*float64)(unsafe.Add(a, uint32(b+416)))
	r = aL + base.I32_trunc_sat_f64_u(cN)
	cj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	G = aL + cj
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+19)))
	s = H & 31
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	aN = int32(1) << (uint(H) % 32)
	if aN < 16 {
		t = ci
		goto m
	}
	if 15 < uint32(s) {
		goto Q
	}
	l = base.F64_convert_i32_u(int32(5) << (uint(s) % 32))
R:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto n
	}
	t = base.I32_trunc_sat_f64_s(l)
m:
	I = int32(int64(G) + int64(int32(20)<<(uint(H)%32)))
	if t == 0 {
		goto S
	}
	base.MemoryFill(m, I, int32(0), t)
S:
	if aM < 1 {
		goto T
	}
	u = 0
U:
	cl = *(*int32)(unsafe.Add(a, uint32(G+u*20)))
	aO = cl
V:
	i = aO & int32(int64(int32(2)<<(uint(s)%32))+int64(int32(-1)))
	if aN < 32769 {
		goto W
	}
	aP = 2
	aQ = I + int32(uint32(i)>>(uint(aP)%32))*20 + i<<(uint(aP)%32)&12
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cm != 0 {
		goto o
	}
	aR = u + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	J = aR
X:
	if J != aM {
		u = J
		goto U
	}
T:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(aK))) = ag
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = ag
	co = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	cp = co & 223
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(cp)
P:
	aU = c + q
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+19)))
	aV = int32(int64(aU) + int64(int32(20)<<(uint(K)%32)))
	aW = f
Y:
	j = aW & int32(int64(int32(2)<<(uint(K)%32))+int64(int32(-1)))
	if int32(1)<<(uint(K)%32) < 32769 {
		goto Z
	}
	aX = 2
	cq = *(*int32)(unsafe.Add(a, uint32(aV+int32(uint32(j)>>(uint(aX)%32))*20+j<<(uint(aX)%32)&12)))
	L = cq
aa:
	if L == 0 {
		goto b
	}
	N = q + -20 + L*20
	O = c + N
	cs = *(*int32)(unsafe.Add(a, uint32(O)))
	if cs != f {
		goto ab
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aY == 43400 {
		k = N
		goto d
	}
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(O)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(aY)
	ai = 4676197664163889152
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ah
	bG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bG
	ct = Fn2594(m, b+400, b+384)
	a = m.M
	if ct != 0 {
		k = N
		goto d
	}
ab:
	aW = j + 1
	goto Y
n:
	ck = Fn2490(m, l)
	a = m.M
	t = ck
	goto m
Q:
	l = base.F64_convert_i32_s(int32(10) << (uint(s) % 32))
	goto R
ac:
	aT = u + 1
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(aT)
	J = aT
	goto X
o:
	aO = i + 1
	goto V
W:
	aS = I + i>>3*20 + i<<1&14
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if cn == 0 {
		goto ac
	}
	goto o
Z:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aV+j>>3*20+j<<1&14))))
	L = cr
	goto aa
p:
	cy = *(*int32)(unsafe.Add(a, uint32(c+a6+a0)+8))
	a7 = c + cy + a5*12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 43400 {
		goto i
	}
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(a7+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(a8)
	al = 4676197664163889152
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ak
	bH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bH
	cz = Fn2594(m, b+336, b+320)
	a = m.M
	if cz == 0 {
		goto b
	}
	goto i
G:
	a5 = P + 1
	a6 = aZ
	goto p
E:
	a4 = Fn1585(m, a1, v, f)
	a = m.M
	if a4 == 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, _consts[21]))
	a5 = a4
	a6 = cx
	goto p
I:
	a9 = -2147483648
	goto J
K:
	ba = 0
	goto L
}
func Fn1243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, az, n, p, B, f, C, aA, aB, D, E, aC, aD, q, F int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, r int64
	var aT, aU, aV, aW, aX, aY, G, H, aZ, a0, I, J, s, a1, a2, a3 int64
	var a4, a5, a6, K, L, a7, a8, a9, N, O, ba, bb, P, Q, bc, bd int64
	var be, R, S, bf, bg, T, U, bh, bi, V, W, bj, bk, X, Y, bl int64
	var bm, Z, bn, bo int64
	var bp, b, t, h, bq, br, bs, aa, bt, bu, bv, ab, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, ac, ad, ae, bF, bG, bH, bI, bJ, af, ag, ah int32
	var bK, bL, bM, bN, ai, aj, ak, bO, al, am, an, bP, u, ao, ap, aq int32
	var ar, bQ, as, at, au, bR, v, bS, bT, bU int32
	var bV, bW, o, w, av, x, y, z, i, A, c, bX, bY, bZ, b0, j float64
	var k, b1, l, aw, ax, ay, g float64
	d = 0
	bp = m.G0
	b = bp - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = t + base.I32_trunc_sat_f64_u(bV)
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bq) < 2 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(br) < 2 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(t+bs)+8))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto r
	}
	w = base.F64_reinterpret_i64(e)
	p = 1
f:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = w
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if bt == 0 {
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bu != 0 {
		goto t
	}
s:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = B
d:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aB
	D = 4675407115303518208
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	Fn1271(m, b+800, b+528, b+512)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+800))
	q = *(*int64)(unsafe.Add(a, uint32(b)+808))
	F = q & 4294967295
	if F != 0 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(av) != 0 {
		goto g
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn1140(m, b+800, b+32, b+16, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	g = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 816
	return
u:
	Fn2501(m, 42, 48840)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2501(m, 42, 48752)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2501(m, 42, 48568)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	Fn1141(m, b+688, b+400, b+384)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	H = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = H
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	Fn1139(m, b+800, b+368, b+352, 378559351)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	I = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	s = *(*int64)(unsafe.Add(a, uint32(b)+808))
	z = *(*float64)(unsafe.Add(a, uint32(b)+800))
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	Fn1090(m, b+784, b+336, b+320)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ae = base.I32_trunc_sat_f64_s(i)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	if 1 < uint64(s+-1) {
		goto y
	}
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto e
	}
	c = A
j:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if bG != 0 {
		goto k
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(bX) != 0 {
		goto k
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	Fn1241(m, b+800, b+48)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_eq(bY, float64(0)) != 0 {
		goto w
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto z
	}
	g = float64(1)
	goto b
c:
	Fn2501(m, 42, 7248)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if e&4398046511104 == 0 {
		goto A
	}
	aa = b + 800
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	az = *(*int64)(unsafe.Add(a, uint32(b)+808))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+800))
	o = bW
	n = az
B:
	if n == 0 {
		goto c
	}
	if n != 7 {
		w = o
		p = n
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto c
	}
	w = o
	p = n
	goto f
A:
	o = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	n = int64(uint64(e)>>43) & 255
	goto B
t:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(t+bv)))
	if f == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+800)) = C
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		ab = b + 800
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
a:
	return
g:
	if F != 6 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	aK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	aM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	Fn2439(m, b+800, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+800))
	r = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = x
	if 1 < uint64(r+-1) {
		goto D
	}
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		g = y
		goto b
	}
	goto h
C:
	Fn2501(m, 42, 48496)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if r == 0 {
		g = float64(0)
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	bz = Fn2487(m, b+416)
	a = m.M
	if bz != 0 {
		goto h
	}
	g = float64(0)
	goto b
i:
	if base.F64_lt(i, float64(0)) != 0 {
		goto E
	}
	ac = 2147483647
F:
	if base.F64_ne(i, i) != 0 {
		goto G
	}
	ad = ac
H:
	ae = ad
	goto x
E:
	ac = -2147483648
	goto F
G:
	ad = 0
	goto H
e:
	c = base.F64_convert_i32_u(ae & 1)
	goto j
y:
	if s == 0 {
		goto e
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	bF = Fn2487(m, b+304)
	a = m.M
	if bF != 0 {
		c = float64(0)
		goto j
	}
	goto e
k:
	K = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	Fn1139(m, b+800, b+288, b+272, 378559351)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	ah = base.I32_trunc_sat_f64_s(c)
I:
	if a9 != 2 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(bZ) != 1 {
		goto m
	}
	if ah&1 != 0 {
		goto v
	}
m:
	N = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	Fn1139(m, b+800, b+256, b+240, 378559351)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	P = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	bc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	be = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	Fn1139(m, b+704, b+224, b+208, 1217607948)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	S = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	Fn1139(m, b+672, b+192, b+176, 1217607948)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	T = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = U
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	Fn1090(m, b+800, b+160, b+144)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto n
	}
	ak = base.I32_trunc_sat_f64_s(j)
J:
	V = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = W
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	Fn1090(m, b+768, b+128, b+112)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto o
	}
	an = base.I32_trunc_sat_f64_s(k)
K:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if bP != 2 {
		ar = 0
		goto L
	}
	u = 0
	if base.I32_trunc_sat_f64_u(b0) != 0 {
		goto M
	}
	ao = (an | ak) & 1
N:
	if be != 2 {
		goto O
	}
	ap = ao
P:
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_trunc_sat_f64_u(b1) != 1 {
		goto Q
	}
	aq = ap
R:
	ar = aq
L:
	X = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Fn1090(m, b+800, b+96, b+80)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto p
	}
	au = base.I32_trunc_sat_f64_s(l)
S:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(Z+-1) {
		goto T
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ax = float64(0)
	v = base.F64_gt(aw, ax) | base.F64_lt(aw, ax) ^ 1
q:
	ay = float64(1)
	if v == 0 {
		g = ay
		goto b
	}
	if ar&au != 0 {
		goto u
	}
	g = ay
	goto b
z:
	Fn2501(m, 42, 48648)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto U
	}
	af = 2147483647
V:
	if base.F64_ne(c, c) != 0 {
		goto W
	}
	ag = af
X:
	ah = ag
	goto I
U:
	af = -2147483648
	goto V
W:
	ag = 0
	goto X
n:
	if base.F64_lt(j, float64(0)) != 0 {
		goto Y
	}
	ai = 2147483647
Z:
	if base.F64_ne(j, j) != 0 {
		goto aa
	}
	aj = ai
ab:
	ak = aj
	goto J
Y:
	ai = -2147483648
	goto Z
aa:
	aj = 0
	goto ab
o:
	if base.F64_lt(k, float64(0)) != 0 {
		goto ac
	}
	al = 2147483647
ad:
	if base.F64_ne(k, k) != 0 {
		goto ae
	}
	am = al
af:
	an = am
	goto K
ac:
	al = -2147483648
	goto ad
ae:
	am = 0
	goto af
M:
	ao = u
	goto N
O:
	ap = u
	goto P
Q:
	aq = u
	goto R
p:
	if base.F64_lt(l, float64(0)) != 0 {
		goto ag
	}
	as = 2147483647
ah:
	if base.F64_ne(l, l) != 0 {
		goto ai
	}
	at = as
aj:
	au = at
	goto S
ag:
	as = -2147483648
	goto ah
ai:
	at = 0
	goto aj
T:
	if base.B2i32(Z == 0) != 0 {
		v = 1
		goto q
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	bR = Fn2487(m, b+64)
	a = m.M
	v = base.B2i32(bR == 0)
	goto q
}
func Fn1249(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, K, e, aP, aQ, aR, aS, aT, Z, aU, aV, aW, aX, f, aa, L int64
	var N, aY, aZ, ab, a0, a1, ac, ad, a2, a3, g, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, ae int64
	var bo, bp, bq, br, af, O, bs, bt, ag, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, h, ah, ai, aj int64
	var i, ak, al, am, bN, bO, bP, bQ, bR, bS int64
	var bT, b, P, Q, bU, t, bV, bW, u, j, v, o, w, an, x, y int32
	var ao, bX, ap, aq, R, z, bY, bZ, b0, b1, k, ar, as, A, at, S int32
	var B, au, C, D, av, b2, aw, ax, T, E, b3, b4, b5, b6, l, ay int32
	var az, F, aA, U, aB, d, G, V, b7, b8, b9, aC, ca, cb, cc, cd int32
	var ce, aD, p, cf, cg, ch, aE, ci, cj, ck, cl, W, cm, aF, H, cn int32
	var co, aG, aH, I, aI, cp, cq, n, aJ, cr, cs, ct, cu, X, Y, q int32
	var J, cv, cw, cx, aK, cy, cz, cA, aL, cB, aM int32
	var cC, cD, cE, cF, cG, cH, aN, aO, s, cI, r float64
	_ = cm
	c = 0
	bT = m.G0
	b = bT - 704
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P&-129 == 67 {
		goto d
	}
	if P < 6 {
		goto d
	}
	cC = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(P == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cC) == 0) != 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto p
	}
	if K != 7 {
		goto A
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cD) == 0 {
		goto p
	}
A:
	Q = base.I32_wrap_i64(K)
	if uint32(Q+-1) < 2 {
		goto q
	}
	if Q == 195 {
		goto q
	}
	if Q != 67 {
		goto B
	}
q:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	Fn1365(m, b+496, b+448, b+432, b+416)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
C:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aT
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	t = base.I32_wrap_i64(Z)
	if t&-129 == 67 {
		goto e
	}
	if t < 6 {
		goto e
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cE) == 0) != 0 {
		goto e
	}
	if t != 33 {
		goto D
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	Fn1008(m, b+688, b+384)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
E:
	u = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+688))
	v = j + base.I32_trunc_sat_f64_u(cF)
	o = *(*int32)(unsafe.Add(a, uint32(v)))
	if u < o {
		goto F
	}
	w = u
G:
	an = 4
	if an < w {
		goto H
	}
	x = an
I:
	if 16777217 <= w {
		goto J
	}
	y = x << 3
	ao = y + 16
	if uint32(ao) < 8193 {
		goto K
	}
	bX = Fn2503(m, ao, 72)
	a = m.M
	k = bX
r:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	A = as + k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	at = k + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(A))) = u
	if y == ar {
		goto L
	}
	base.MemoryFill(m, as+at, int32(0), y)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(k)
	S = 0
	if S < o {
		goto M
	}
	B = S
N:
	au = 4
	if au < B {
		goto O
	}
	C = au
P:
	if 16777217 <= B {
		goto Q
	}
	D = C << 3
	av = D + 16
	if uint32(av) < 8193 {
		goto R
	}
	b2 = Fn2503(m, av, 72)
	a = m.M
	l = b2
s:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	F = az + l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	aA = l + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(F))) = S
	if D == ay {
		goto S
	}
	base.MemoryFill(m, az+aA, int32(0), D)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l)
	if o < 1 {
		goto f
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+656))
	U = j + base.I32_trunc_sat_f64_u(cG)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+664))
	d = u
	G = 0
	V = j
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(b7) <= uint32(G) {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(b8) <= uint32(G) {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = *(*int64)(unsafe.Add(a, uint32(V+b9)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	Fn1141(m, b+576, b+368, b+352)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if cb != 0 {
		goto V
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(cH) == 0 {
		n = d
		goto b
	}
V:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	ac = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	Fn1139(m, b+592, b+336, b+320, -2091850227)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(ad+-1) {
		goto W
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto t
	}
	n = d
b:
	aJ = G + 1
	if o == aJ {
		goto X
	}
	d = n
	G = aJ
	V = V + 8
	goto T
f:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	m.G0 = b + 704
	return
X:
	if n < 1 {
		goto f
	}
	X = j + l
	Y = j + k
	q = 0
	J = j
Y:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bM
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(cv) <= uint32(q) {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(cw) <= uint32(q) {
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	h = *(*int64)(unsafe.Add(a, uint32(J+cx)))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(cy) <= uint32(q) {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(cz) <= uint32(q) {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	i = *(*int64)(unsafe.Add(a, uint32(J+cA)))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
l:
	al = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = am
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn1140(m, b+688, b+32, b+16, b)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aM = q + 1
	if n != aM {
		q = aM
		J = J + 8
		goto Y
	}
	goto f
d:
	Fn2501(m, 42, 31664)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2501(m, 42, 5200)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aS
	goto C
a:
	return
e:
	Fn2501(m, 42, 31696)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	Fn1146(m, b+688, b+400, 3)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto E
F:
	w = o
	goto G
H:
	x = w
	goto I
J:
	Fn2571(m, base.I64_extend_i32_u(x))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+23)>>3))+uint32(_consts[62]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[17]))))
	R = ap * 12
	z = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[18])))
	bY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	if !(uint32(bY) <= uint32(z)) {
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[18]))) = z + aq
		bZ = *(*int32)(unsafe.Add(a, _consts[20]))
		b0 = 72
		*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(z)>>4)))) = uint8(b0)
		k = z
		goto r
	}
	b1 = Fn2503(m, aq, 72)
	a = m.M
	k = b1
	goto r
M:
	B = o
	goto N
O:
	C = B
	goto P
Q:
	Fn2571(m, base.I64_extend_i32_u(C))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+23)>>3))+uint32(_consts[62]))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[17]))))
	T = aw * 12
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18])))
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19])))
	if !(uint32(b3) <= uint32(E)) {
		*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18]))) = E + ax
		b4 = *(*int32)(unsafe.Add(a, _consts[20]))
		b5 = 72
		*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(E)>>4)))) = uint8(b5)
		l = E
		goto s
	}
	b6 = Fn2503(m, ax, 72)
	a = m.M
	l = b6
	goto s
ab:
	Fn2501(m, 42, 31728)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aa
	goto h
U:
	if f&4398046511104 != 0 {
		aC = b + 688
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
m:
	goto ab
t:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if ce != 1 {
		goto ac
	}
	switch aB + -67 {
	case 0:
		goto u
	case 1, 2, 3, 4:
		goto ad
	case 5:
		goto ae
	default:
	}
	if aB == 195 {
		goto u
	}
ad:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	Fn1121(m, b+688, b+192, b+176)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
n:
	af = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	O = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	W = base.I32_wrap_i64(O)
	if W&-129 == 67 {
		goto m
	}
	if W < 6 {
		goto m
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cI) == 0) != 0 {
		goto m
	}
	r = base.F64_convert_i32_s(d)
	cm = base.B2i32(-1 < d)
	if -1 < d {
		H = d
		goto af
	}
	if base.F64_gt(r, float64(0)) != 0 {
		goto ag
	}
	aF = 0
ah:
	H = aF
af:
	if 2147483646 < uint32(H) {
		goto v
	}
	if base.F64_ne(r, base.F64_convert_i32_u(H)) != 0 {
		goto v
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	Fn2578(m, k, H, b+112)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = r
	aG = d + 1
	if -1 < d {
		I = d
		goto aj
	}
	if base.F64_gt(r, float64(0)) != 0 {
		goto ak
	}
	aH = 0
al:
	I = aH
aj:
	if aG < d {
		goto am
	}
	aI = aG
an:
	if 2147483646 < uint32(I) {
		goto w
	}
	if base.F64_ne(r, base.F64_convert_i32_u(I)) != 0 {
		goto w
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	Fn2578(m, l, I, b+48)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bC
ao:
	n = aI
	goto b
W:
	if ad == 0 {
		n = d
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	cd = Fn2487(m, b+304)
	a = m.M
	if cd == 0 {
		n = d
		goto b
	}
	goto t
x:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = br
	goto n
c:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bp
	goto x
o:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ae
	goto c
u:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	Fn1086(m, b+544, b+256, b+240)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto n
ac:
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	Fn1121(m, b+688, b+288, b+272)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bj
	goto n
ae:
	s = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto y
	}
	p = base.I32_trunc_sat_f64_u(s)
ap:
	if 2147483646 < uint32(p) {
		goto z
	}
	if base.F64_ne(s, base.F64_convert_i32_u(p)) != 0 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(cf) <= uint32(p) {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(cg) <= uint32(p) {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+ch+p<<3)))
	if g == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(g) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	goto c
y:
	if base.F64_gt(s, float64(0)) != 0 {
		goto ar
	}
	aD = 0
as:
	p = aD
	goto ap
ar:
	aD = -1
	goto as
z:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	Fn1121(m, b+528, b+224, b+208)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto x
aq:
	if g&4398046511104 != 0 {
		aE = b + 688
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
ag:
	aF = -1
	goto ah
v:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = r
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ag
	bu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	bw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	Fn1126(m, b+688, b+160, b+144, b+128)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto ai
ak:
	aH = -1
	goto al
am:
	aI = 2147483647
	goto an
w:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	Fn1126(m, b+688, b+96, b+80, b+64)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	goto ao
i:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ah
	goto j
Z:
	if h&4398046511104 != 0 {
		aK = b + 688
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
k:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ak
	goto l
aa:
	if i&4398046511104 != 0 {
		aL = b + 688
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
}
func Fn1341(m *base.Module) int32 {
	b := m.M
	var aG, a, e, aH, aI, c, aJ, d, f, g, h, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, i int32
	var j, k, l, n, o, a7, p, q, r, s, a8, a9, t, u, v, w int64
	var ba, bb, x, y, z, A, bc, bd, B, C, D, E, be, bf, F, G int64
	var H, I, bg, bh, J, K, L, N, bi, bj, O, P, Q, R, bk, bl int64
	var S, T, U, V, bm, bn, W, X, Y, Z, bo, bp, aa, ab, ac, ad int64
	var bq, br, ae, af, ag, ah, bs, bt, ai, aj, ak, al, bu, bv, am, an int64
	var ao, ap, bw, bx, aq, ar, as, at, by, bz, au, av, aw, ax, bA, bB int64
	var ay, az, bC, bD, bE, bF, aA, aB, aC, aD, bG, bH, aE, aF, bI, bJ int64
	var bK, bL int64
	_ = a3
	aG = m.G0
	a = aG - 1536
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[63]))
	if e != 0 {
		i = e
		goto b
	}
	aH = *(*int32)(unsafe.Add(b, _consts[0]))
	aI = int32(*(*uint8)(unsafe.Add(b, _consts[64])))
	c = Fn2481(m, aI, 7)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = aH + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474980380672
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[63])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(c)
	j = 4676227350977839104
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = j
	k = 4678906860814729216
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = o
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = k
	Fn1312(m, a+1472, a+896, a+880, a+864, 10)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	p = 4676228450489466880
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = q
	r = 4678907960326356992
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = s
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a9
	Fn1312(m, a+1472, a+848, a+832, a+816, 10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	t = 4676230649512722432
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = u
	v = 4678916756419379200
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = w
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bb
	Fn1312(m, a+1472, a+800, a+784, a+768, 10)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	x = 4676232848535977984
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = y
	z = 4678914557396123648
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = z
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = A
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bd
	Fn1312(m, a+1472, a+752, a+736, a+720, 10)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	B = 4676235047559233536
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = C
	D = 4678912358372868096
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = E
	be = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bf
	Fn1312(m, a+1472, a+704, a+688, a+672, 10)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	F = 4676237246582489088
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = F
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = G
	H = 4678903562279845888
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = H
	I = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = I
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bh
	Fn1312(m, a+1472, a+656, a+640, a+624, 10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	J = 4676150385163894784
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = K
	L = 4678905761303101440
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = L
	N = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = N
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bj
	Fn1312(m, a+1472, a+608, a+592, a+576, 10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	O = 4676152584187150336
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = P
	Q = 4678904661791473664
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = R
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bl
	Fn1312(m, a+1472, a+560, a+544, a+528, 10)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	S = 4676239445605744640
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = T
	U = 4678913457884495872
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = U
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = V
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bn
	Fn1312(m, a+1472, a+512, a+496, a+480, 10)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	W = 4676145987117383680
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = X
	Y = 4678910159349612544
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = Y
	Z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = Z
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bp
	Fn1312(m, a+1472, a+464, a+448, a+432, 10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aa = 4676241644629000192
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ab
	ac = 4678917855931006976
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ad
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = br
	Fn1312(m, a+1472, a+416, a+400, a+384, 10)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ae = 4676154783210405888
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = af
	ag = 4678902462768218112
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ag
	ah = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ah
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bt
	Fn1312(m, a+1472, a+368, a+352, a+336, 10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ai = 4676242744140627968
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aj
	ak = 4678909059837984768
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ak
	al = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = al
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bv
	Fn1312(m, a+1472, a+320, a+304, a+288, 10)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	am = 4676244943163883520
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = an
	ao = 4678911258861240320
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ao
	ap = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ap
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bx
	Fn1312(m, a+1472, a+272, a+256, a+240, 10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aq = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aq
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ar
	as = 4678915656907751424
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = as
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = at
	by = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bz
	Fn1312(m, a+1472, a+224, a+208, a+192, 10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	au = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = au
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = av
	aw = 4678918955442634752
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aw
	ax = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ax
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bB
	Fn1312(m, a+1472, a+176, a+160, a+144, 10)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ay = 4678900263744962560
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ay
	az = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = az
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bD
	bE = *(*int64)(unsafe.Add(b, _consts[65]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bE
	bF = *(*int64)(unsafe.Add(b, _consts[66]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bF
	Fn1312(m, a+1472, a+128, a+112, a+96, 10)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aA = 4676247142187139072
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aA
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aB
	aC = 4678901363256590336
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aC
	aD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aD
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bH
	Fn1312(m, a+1472, a+80, a+64, a+48, 10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = 4625196817309499392
	a2 = *(*int32)(unsafe.Add(b, _consts[67]))
	if a2 != 0 {
		goto e
	}
	a3 = Fn1340(m)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
e:
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aE
	aF = 4678159192907841536
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aF
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bL
	*(*int64)(unsafe.Add(b, uint32(a))) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aE
	Fn1312(m, a+1472, a+32, a+16, a, 10)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(b, _consts[63]))
	i = a6
b:
	m.G0 = a + 1536
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, x, e, y, z, A, B, C, aK, aL, aM, aN, D, aO, aP, E int64
	var F, aQ, aR, G, H, I, J, aS, aT, aU, aV, K, L, N, O, aW int64
	var aX, P, Q, j, aY, R, S, aZ, T, a0, U, V, W, a1, k, X int64
	var a2, a3, a4, Y, Z, aa, a5, ab, a6, a7, a8, a9, ba, bb, bc, ac int64
	var f, ad, ae, af, ag, ah, bd, be, bf, bg, ai, aj, bh, bi, bj, bk int64
	var ak, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, al int64
	var bD, b, i, c, r, s, bE, bF, bG, am, bH, bI, bJ, t, bK, bL int32
	var bM, an, ao, ap, aq, ar, bN, as, at, u, l, bO, bP, bQ, bR, n int32
	var bS, bT, o, au, av, aw, bU, bV, bW, bX, v, w, bY, bZ, b0, ax int32
	var b1, b2, ay, az, p, b3, b4, b5, aA, aB, aC, b6 int32
	var aD, aE, aF, aG, q, b7, b8, b9, ca, aH, cb, aI, aJ, h, cc, cd float64
	var g float64
	d = 0
	bD = m.G0
	b = bD - 832
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(r)
	switch r + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto o
	default:
	}
	if r == 195 {
		goto e
	}
n:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	aK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	Fn1121(m, b+816, b+512, b+496)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aN
f:
	F = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(F+-1) {
		goto p
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		goto d
	}
g:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 832
	return
e:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	aO = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	Fn1086(m, b+768, b+544, b+528)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto f
o:
	s = i + base.I32_trunc_sat_f64_u(aD)
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if bE == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bF != 0 {
		goto r
	}
q:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = x
b:
	z = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	goto f
r:
	bG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+bG)))
	if e == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = y
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		am = b + 816
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
a:
	return
d:
	aG = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aG
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(t)
	if t == 72 {
		goto s
	}
	if t == 0 {
		goto t
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = I
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	aS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	Fn1126(m, b+816, b+448, b+432, b+416)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aV
u:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = q
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aX
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Q
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Q
	aY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	an = Fn2607(m, b+400, b+384)
	a = m.M
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	b8 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	S = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = S
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aZ
	ao = Fn2607(m, b+368, b+352)
	a = m.M
	if ao == 2 {
		goto v
	}
	ap = ao
w:
	if an == 2 {
		goto x
	}
	aq = an
y:
	if ap|aq == 0 {
		goto z
	}
	ar = b + 768
	bN = 2
	as = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[17]))))
	u = as * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	bO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	if uint32(bO) <= uint32(l) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18]))) = l + at
	bP = *(*int32)(unsafe.Add(a, _consts[20]))
	bQ = 7
	*(*uint8)(unsafe.Add(a, uint32(bP+int32(uint32(l)>>4)))) = uint8(bQ)
	n = l
B:
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_convert_i32_u(n)
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	o = bT + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(bN)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bS)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	au = n + 16
	av = 2147483647
	if uint32(au) < uint32(av) {
		goto C
	}
	aw = av
D:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aw
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(b9))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = q
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = T
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ca = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ca
	V = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = V
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	bU = Fn2607(m, b+336, b+320)
	a = m.M
	if bU&-3 != 0 {
		goto E
	}
	aH = float64(39544)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aH
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	X = 4675669898582556672
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a4
	Fn1142(m, b+816, b+304, b+288, b+272, 1807609438)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = q
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cb = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Z
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	bW = Fn2607(m, b+256, b+240)
	a = m.M
	if bW&-3 != 0 {
		goto G
	}
	aI = float64(39576)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aI
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	Fn1126(m, b+704, b+224, b+208, b+192)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bc
z:
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aJ
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(v)
	switch v + -67 {
	case 0:
		goto h
	case 1, 2, 3, 4:
		goto I
	case 5:
		goto J
	default:
	}
	if v == 195 {
		goto h
	}
I:
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	bd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	Fn1121(m, b+816, b+144, b+128)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bg
i:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 72
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ak
	h = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	cc = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ay = base.I32_trunc_sat_f64_u(cc)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ay)
	if ak != 1 {
		goto K
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto j
	}
	p = base.I32_trunc_sat_f64_u(h)
L:
	if 2147483646 < uint32(p) {
		goto k
	}
	if base.F64_ne(h, base.F64_convert_i32_u(p)) != 0 {
		goto k
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	Fn2578(m, ay, p, b+16)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
l:
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	cd = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cd
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	g = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bA
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aC = base.I32_trunc_sat_f64_s(g)
M:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	Fn1455(m, b+816, b, aC)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto g
p:
	if F == 0 {
		goto d
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
	bJ = Fn2487(m, b+480)
	a = m.M
	if bJ != 0 {
		goto g
	}
	goto d
t:
	Fn2501(m, 42, 42936)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	L = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	Fn2578(m, base.I32_trunc_sat_f64_u(aG), 0, b+464)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = N
	goto u
v:
	ap = 0
	goto w
x:
	aq = 0
	goto y
A:
	bR = Fn2503(m, at, 7)
	a = m.M
	n = bR
	goto B
C:
	aw = au
	goto D
E:
	aH = float64(39528)
	goto F
G:
	aI = float64(4392)
	goto H
h:
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	bh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	Fn1086(m, b+816, b+176, b+160)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bk
	goto i
J:
	w = i + base.I32_trunc_sat_f64_u(aJ)
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bY) < 2 {
		goto N
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 1 < uint32(bZ) {
		goto O
	}
N:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ac
c:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ae
	goto i
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+b0)+8))
	if f == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = ad
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = ad
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		ax = b + 816
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
K:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	Fn1126(m, b+816, b+112, b+96, b+80)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto l
j:
	if base.F64_gt(h, float64(0)) != 0 {
		goto P
	}
	az = 0
Q:
	p = az
	goto L
P:
	az = -1
	goto Q
k:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	Fn1126(m, b+752, b+64, b+48, b+32)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto l
m:
	if base.F64_lt(g, float64(0)) != 0 {
		goto R
	}
	aA = 2147483647
S:
	if base.F64_ne(g, g) != 0 {
		goto T
	}
	aB = aA
U:
	aC = aB
	goto M
R:
	aA = -2147483648
	goto S
T:
	aB = 0
	goto U
}
func Fn1666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var co, fu, b, fv, fw, fx, cp, cq, g, o, k, K, L, fy, aq, aN int32
	var cr, fz, fA, fB, aO, fC, fD, cs, ct, aP, fE, fF, aQ, cu, W, aR int32
	var aS, cv, cw, aT, cx, cy, cz, fG, aU, fH, fI, fJ, fK, aV, fL, fM int32
	var cA, cB, aW, fN, fO, aX, cC, X, aY, aZ, cD, cE, ar, a0, fP, fQ int32
	var cF, cG, a1, fR, fS, a2, cH, Y, a3, a4, cI, cJ, as, at, fT, fU int32
	var fV, fW, cK, fX, a5, fY, fZ, Z, B, d, a6, cL, cM, cN, cO, cP int32
	var cQ, cR, a7, a8, au, aa, a9, ba, f0, cS, n, C, e, f, ab, bb int32
	var f1, cT, cU, bc, f2, cV, cW, c, N, ac, f3, O, s, cX, cY, f4 int32
	var f5, f6, bd, f7, f8, cZ, c0, be, f9, ga, bf, c1, ad, bg, bh, c2 int32
	var c3, bi, c4, c5, c6, gb, av, gc, bj, bk, bl, c7, gd, c8, c9, bm int32
	var ge, gf, bn, da, ae, bo, bp, db, dc, gg, gh, bq, br, aw, gi, dd int32
	var de, df, dg, dh, di, ax, gj, gk, gl, gm, gn, x, bs, dj, dk, dl int32
	var dm, dn, ay, do, t, gp, y, dp, dq, dr, ds, bt, q, bu, dt, az int32
	var du, aA, dv, dw, bv, dx, dy, dz, aB, aC, af, gq, P, dA, bw, gr int32
	var bx, dB, dC, z, by, Q, bz, gs, gt, dD, dE, bA, gu, gv, bB, dF int32
	var ag, bC, bD, dG, dH, bE, gw, R, bF, dI, ah, aD, bG, bH, dJ, dK int32
	var dL, gx, dM, gy, dN, dO, aE, dP, dQ, bI, aF, dR, dS, gz, dT, dU int32
	var D, gA, ai, dV, dW, dX, dY, dZ, gB, d0, bJ, gC, bK, d1, S, bL int32
	var aG, bM, gD, gE, d2, d3, bN, gF, gG, bO, d4, aj, bP, bQ, d5, d6 int32
	var bR, gH, bS, d7, d8, d9, aH, bT, gI, gJ, ea, eb, bU, gK, gL, bV int32
	var ec, ak, bW, bX, ed, ee, bY, gM, bZ, gN, gO, ef, eg, b0, gP, gQ int32
	var b1, eh, al, b2, b3, ei, ej, ek, gR, aI, am, aJ, u, r, el, em int32
	var en, gS, gT, h, i, j, gU, gV, b4, b5, b6, b7, eo, ep, E, F int32
	var G, eq, T, an, H, I, er, aK, b8, es, et, gW, eu, ev, ew, gX int32
	var ex, aL, b9, ey, ez, gY, eA, eB, eC, gZ, eD, U, V int32
	var l, g0, ca, eE, eF, eG, eH, g1, g2, g3, cb, eI, eJ, eK, eL, g4 int64
	var cc, eM, eN, eO, eP, g5, g6, g7, cd, eQ, eR, eS, eT, g8, g9, ce int64
	var ao, ha, cf, eU, eV, eW, eX, hb, ap, hc, hd, J, p, v, cg, eY int64
	var eZ, e0, e1, he, hf, hg, e2, e3, ch, e4, A, ci, e5, e6, e7, e8 int64
	var e9, hh, aM, hi, hj, fa, w, hk, cj, fb, fc, fd, fe, hl, ck, ff int64
	var fg, fh, fi, hm, cl, fj, fk, fl, fm, hn, cm, fn, fo, fp, fq, ho int64
	var hp, fr, hq, cn, fs, ft int64
	_, _, _, _ = fw, f1, f2, f3
	co = 0
	fu = m.G0
	b = fu - 320
	m.G0 = b
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fv != 0 {
		goto T
	}
	fw = Fn1655(m, l0)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fx == 0 {
		eD = b
		goto U
	}
T:
	cp = b + 32
	cq = cp | 10
	g = l1
	o = l2
	k = 0
	l = 0
	K = co
	L = co
d:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch fy {
	case 0:
		U = b
		V = k
		goto g
	default:
	case 9, 10, 11, 12, 13, 32:
		goto V
	case 37:
		goto W
	}
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(fH - fI)
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fJ
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fK != 37 {
		goto Y
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aV == fL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV + 1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	ar = fM
aa:
	if uint32(ar+-9) < 5 {
		goto q
	}
	if ar == 32 {
		goto q
	}
	as = g + 1
	at = ar
r:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if at == fT {
		goto ab
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g5 < 0 {
		goto ac
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fU + -1
ac:
	if -1 < at {
		U = b
		V = k
		goto g
	}
	if k != 0 {
		U = b
		V = k
		goto g
	}
	eD = b
U:
	U = eD
	V = -1
g:
	m.G0 = U + 320
	return V
h:
	if an == 0 {
		U = b
		V = T
		goto g
	}
	if H == 0 {
		goto s
	}
	fs = *(*int64)(unsafe.Add(a, uint32(H+-8)))
	er = int32(1) << (uint(base.I32_wrap_i64(fs)) % 32)
	aK = H - er
	b8 = int32(int64(base.I32_wrap_i64(int64(uint64(fs)>>5))) + int64(er))
	if 32768 < uint32(b8+4) {
		goto ad
	}
	es = 32 - base.I32_clz(b8+3)
	et = es & 65535 << 2
	gW = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(aK+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(es)&65535)%64))+-4))) = gW
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[68]))) = aK
ae:
	if I == 0 {
		goto t
	}
	ft = *(*int64)(unsafe.Add(a, uint32(I+-8)))
	ex = int32(1) << (uint(base.I32_wrap_i64(ft)) % 32)
	aL = I - ex
	b9 = int32(int64(base.I32_wrap_i64(int64(uint64(ft)>>5))) + int64(ex))
	if 32768 < uint32(b9+4) {
		goto af
	}
	ey = 32 - base.I32_clz(b9+3)
	ez = ey & 65535 << 2
	gY = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(aL+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ey)&65535)%64))+-4))) = gY
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[68]))) = aL
ag:
	U = b
	V = T
	goto g
e:
	if k != 0 {
		goto ah
	}
	eq = -1
ai:
	T = eq
	an = E
	H = F
	I = G
	goto h
u:
	ep = 0
	E = 1
	F = ep
	G = ep
	goto e
v:
	E = n
	F = eo
	G = z
	goto e
aj:
	eo = 0
	goto v
n:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a6+-48)&255) <= 9 {
		goto ak
	}
	au = Z
	aa = 0
	a9 = a6
al:
	if a9&255 == 109 {
		goto am
	}
	cS = a9
	n = 0
	C = au
	e = K
	f = L
an:
	ab = C + 1
	switch cS&255 + -65 {
	case 0, 2, 4, 5, 6, 18, 23, 26, 32, 34, 35, 36, 37, 38, 40, 45, 46, 47, 50, 52, 55:
		goto ao
	default:
		E = n
		F = e
		G = f
		goto e
	case 11:
		goto ap
	case 39:
		goto aq
	case 41:
		c = ab
		N = 3
		goto f
	case 43:
		goto ar
	case 51, 57:
		goto as
	}
at:
	cK = aU + -48
	if 9 < uint32(cK) {
		goto w
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if fX != 36 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = o
	if 49 < uint32(aU) {
		goto au
	}
	a5 = o
av:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a5 + 4
	fY = *(*int32)(unsafe.Add(a, uint32(a5)))
	Z = g + 3
	B = o
	d = fY
	goto n
aw:
	Z = g + 2
	B = o
	d = 0
	goto n
W:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	switch aU + -37 {
	case 0:
		goto X
	default:
		goto at
	case 5:
		goto aw
	}
V:
	aq = g
x:
	aN = aq + 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32(cr+-9) < 5 {
		aq = aN
		goto x
	}
	if cr == 32 {
		aq = aN
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(fz - fA)
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fB
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aO == fC {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO + 1
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aT = fD
ay:
	if uint32(aT+-9) < 5 {
		goto y
	}
	if aT == 32 {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g1 < 0 {
		cz = cx
		goto az
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cy
	cz = cy
az:
	g2 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = aq + 1
	l = g2 + l + base.I64_extend_i32_s(cz-fG)
	goto d
ax:
	g0 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ca = g0 + base.I64_extend_i32_s(cs-ct)
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eE == 0 {
		goto aA
	}
	if eE <= ca {
		aQ = cs
		cu = ct
		goto aB
	}
aA:
	aP = Fn1656(m, l0)
	a = m.M
	if -1 < aP {
		goto aC
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aQ = fE
	cu = fF
aB:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ca + base.I64_extend_i32_s(cu-aQ)
	cw = -1
aD:
	aT = cw
	goto ay
aC:
	eF = ca + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eG == 0 {
		aS = aR
		goto z
	}
	eH = eG - eF
	if base.I64_extend_i32_s(aR-W) <= eH {
		aS = aR
		goto z
	}
	aS = W + base.I32_wrap_i64(eH)
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aS
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eF + base.I64_extend_i32_s(cv-W)
	if uint32(cv) < uint32(W) {
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(W+-1))) = uint8(aP)
aE:
	cw = aP
	goto aD
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if a0 == fP {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0 + 1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	as = g
	at = fQ
	goto r
Z:
	g3 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cb = g3 + base.I64_extend_i32_s(cA-cB)
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eI == 0 {
		goto aG
	}
	if eI <= cb {
		aX = cA
		cC = cB
		goto aH
	}
aG:
	aW = Fn1656(m, l0)
	a = m.M
	if -1 < aW {
		goto aI
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = fN
	cC = fO
aH:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cb + base.I64_extend_i32_s(cC-aX)
	cE = -1
aJ:
	ar = cE
	goto aa
aI:
	eJ = cb + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eK == 0 {
		aZ = aY
		goto A
	}
	eL = eK - eJ
	if base.I64_extend_i32_s(aY-X) <= eL {
		aZ = aY
		goto A
	}
	aZ = X + base.I32_wrap_i64(eL)
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aZ
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eJ + base.I64_extend_i32_s(cD-X)
	if uint32(cD) < uint32(X) {
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(X+-1))) = uint8(aW)
aK:
	cE = aW
	goto aJ
aF:
	g4 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cc = g4 + base.I64_extend_i32_s(cF-cG)
	eM = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eM == 0 {
		goto aL
	}
	if eM <= cc {
		a2 = cF
		cH = cG
		goto aM
	}
aL:
	a1 = Fn1656(m, l0)
	a = m.M
	if -1 < a1 {
		goto aN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a2 = fR
	cH = fS
aM:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cc + base.I64_extend_i32_s(cH-a2)
	cJ = -1
aO:
	as = g
	at = cJ
	goto r
aN:
	eN = cc + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eO == 0 {
		a4 = a3
		goto B
	}
	eP = eO - eN
	if base.I64_extend_i32_s(a3-Y) <= eP {
		a4 = a3
		goto B
	}
	a4 = Y + base.I32_wrap_i64(eP)
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a4
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eN + base.I64_extend_i32_s(cI-Y)
	if uint32(cI) < uint32(Y) {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(Y+-1))) = uint8(a1)
aP:
	cJ = a1
	goto aO
ab:
	g6 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = as + 1
	l = g6 + l + base.I64_extend_i32_s(fV-fW)
	goto d
w:
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = g + 1
	B = o + 4
	d = fZ
	goto n
au:
	a5 = o + cK<<2 + -4
	goto av
ak:
	cL = Z
	cM = 0
	cN = a6
aQ:
	cO = 10
	cP = 255
	cQ = -48
	cR = cM*cO + cN&cP + cQ
	a7 = cL + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if uint32((a8+cQ)&cP) < uint32(cO) {
		cL = a7
		cM = cR
		cN = a8
		goto aQ
	}
	au = a7
	aa = cR
	a9 = a8
	goto al
am:
	ba = 0
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	cS = f0
	n = base.B2i32(d != ba)
	C = au + 1
	e = ba
	f = ba
	goto an
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f3 = base.B2i32(ac&47 == 3)
	if ac&47 == 3 {
		goto aR
	}
	O = N
aS:
	if ac&47 == 3 {
		goto aT
	}
	s = ac
aU:
	switch s + -91 {
	case 0:
		ce = l
		av = aa
		goto C
	default:
	case 8:
		goto aV
	case 19:
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(f4 - f5)
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f6
D:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bd == f7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd + 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	bi = f8
aY:
	if uint32(bi+-9) < 5 {
		goto D
	}
	if bi == 32 {
		goto D
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g8 < 0 {
		c6 = c4
		goto aZ
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c5
	c6 = c5
aZ:
	g9 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ce = g9 + l + base.I64_extend_i32_s(c6-gb)
	av = aa
C:
	ao = base.I64_extend_i32_s(av)
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ao
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(gc - bj)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao == 0 {
		bl = bk
		goto E
	}
	if base.I64_extend_i32_s(bk-bj) <= ao {
		bl = bk
		goto E
	}
	bl = bj + base.I32_wrap_i64(ao)
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bl
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c7 == gd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c7 + 1
a1:
	hb = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if hb < 0 {
		goto a2
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gg + -1
a2:
	switch s + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto a3
	default:
		h = e
		i = f
		j = c
	case 23, 47, 55:
		ax = 16
		goto j
	case 26, 34, 50:
		goto a4
	case 35, 52:
		goto a5
	case 40:
		goto a6
	case 46:
		goto a7
	}
a:
	hq = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b4 = k + base.B2i32(d != 0)
	cn = hq + ce + base.I64_extend_i32_s(gU-gV)
	b5 = h
	b6 = i
	b7 = j
F:
	g = b7 + 1
	o = B
	k = b4
	l = cn
	K = b5
	L = b6
	goto d
ao:
	c = C
	N = 0
	goto f
ap:
	c = ab
	N = 2
	goto f
as:
	c = ab
	N = 1
	goto f
ar:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	f2 = base.B2i32(bc == 108)
	if bc == 108 {
		goto a8
	}
	cV = ab
a9:
	if bc == 108 {
		goto ba
	}
	cW = 1
bb:
	c = cV
	N = cW
	goto f
aq:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	f1 = base.B2i32(bb == 104)
	if bb == 104 {
		goto bc
	}
	cT = ab
bd:
	if bb == 104 {
		goto be
	}
	cU = -1
bf:
	c = cT
	N = cU
	goto f
bc:
	cT = C + 2
	goto bd
be:
	cU = -2
	goto bf
a8:
	cV = C + 2
	goto a9
ba:
	cW = 3
	goto bb
aR:
	O = 1
	goto aS
aW:
	if d == 0 {
		b4 = k
		cn = l
		b5 = e
		b6 = f
		b7 = c
		goto F
	}
	switch O + 2 {
	case 0:
		goto bg
	case 1:
		goto bh
	case 2, 3:
		goto bi
	default:
		b4 = k
		cn = l
		b5 = e
		b6 = f
		b7 = c
		goto F
	case 5:
		goto bj
	}
aV:
	cX = 1
	if cX < aa {
		goto bk
	}
	cY = cX
bl:
	ce = l
	av = cY
	goto C
aT:
	s = ac | 32
	goto aU
bk:
	cY = aa
	goto bl
bj:
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bi:
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bh:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bg:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
aX:
	g7 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cd = g7 + base.I64_extend_i32_s(cZ-c0)
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eQ == 0 {
		goto bm
	}
	if eQ <= cd {
		bf = cZ
		c1 = c0
		goto bn
	}
bm:
	be = Fn1656(m, l0)
	a = m.M
	if -1 < be {
		goto bo
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = f9
	c1 = ga
bn:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cd + base.I64_extend_i32_s(c1-bf)
	c3 = -1
bp:
	bi = c3
	goto aY
bo:
	eR = cd + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eS == 0 {
		bh = bg
		goto G
	}
	eT = eS - eR
	if base.I64_extend_i32_s(bg-ad) <= eT {
		bh = bg
		goto G
	}
	bh = ad + base.I32_wrap_i64(eT)
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bh
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eR + base.I64_extend_i32_s(c2-ad)
	if uint32(c2) < uint32(ad) {
		goto bq
	}
	*(*uint8)(unsafe.Add(a, uint32(ad+-1))) = uint8(be)
bq:
	c3 = be
	goto bp
a0:
	ha = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cf = ha + base.I64_extend_i32_s(c8-c9)
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eU == 0 {
		goto br
	}
	if eU <= cf {
		bn = c8
		da = c9
		goto bs
	}
br:
	bm = Fn1656(m, l0)
	a = m.M
	if -1 < bm {
		goto bt
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = ge
	da = gf
bs:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cf + base.I64_extend_i32_s(da-bn)
	dc = -1
bu:
	if dc < 0 {
		E = n
		F = e
		G = f
		goto e
	}
	goto a1
bt:
	eV = cf + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eW = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eW == 0 {
		bp = bo
		goto H
	}
	eX = eW - eV
	if base.I64_extend_i32_s(bo-ae) <= eX {
		bp = bo
		goto H
	}
	bp = ae + base.I32_wrap_i64(eX)
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bp
	db = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eV + base.I64_extend_i32_s(db-ae)
	if uint32(db) < uint32(ae) {
		goto bv
	}
	*(*uint8)(unsafe.Add(a, uint32(ae+-1))) = uint8(bm)
bv:
	dc = bm
	goto bu
o:
	gq = base.B2i32(s != 99)
	if s != 99 {
		goto bw
	}
	P = av + 1
bx:
	if O != 1 {
		goto by
	}
	if n == 0 {
		dB = d
		goto bz
	}
	dA = P << 2
	bw = Fn904(m, dA+16, 4)
	a = m.M
	if bw == 0 {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = base.I64_extend_i32_u(dA)<<5 | 4
	bx = bw + 16
bB:
	if bx == 0 {
		goto u
	}
	dB = bx
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	dC = 0
	z = dB
	by = P
bC:
	Q = dC
p:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bz == gs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz + 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bE = gt
bE:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bE+1))))
	if gw == 0 {
		goto bF
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bE)
	R = b + 28
	bF = b + 27
	dI = b + 304
	if dI != 0 {
		goto bG
	}
	ah = 16998920
bH:
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bF != 0 {
		goto bI
	}
	if aD != 0 {
		goto k
	}
	D = 0
i:
	if D == -2 {
		goto p
	}
	if D == -1 {
		goto aj
	}
	if z == 0 {
		ai = Q
		goto bJ
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(z+Q<<2))) = gA
	ai = Q + 1
bJ:
	if n == 0 {
		Q = ai
		goto p
	}
	if ai != by {
		Q = ai
		goto p
	}
	dV = 1
	dW = by<<(uint(dV)%32) | dV
	dX = Fn906(m, z, dW<<2)
	a = m.M
	if dX != 0 {
		dC = ai
		z = dX
		by = dW
		goto bC
	}
	E = 1
	F = 0
	G = z
	goto e
I:
	q = dd
	bu = ds
J:
	switch bu {
	case 0:
		goto bK
	default:
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if az == 45 {
		goto bL
	}
	if az == 0 {
		E = n
		F = e
		G = f
		goto e
	}
	if az != 93 {
		aB = q
		aC = az
		goto l
	}
	af = q
	goto o
bM:
	ds = 1
	bt = aw ^ 1
	goto I
a3:
	Fn1661(m, b, l0, O, 0)
	a = m.M
	hd = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hd == 0-base.I64_extend_i32_s(gl-gm) {
		T = k
		an = n
		H = e
		I = f
		goto h
	}
	if d == 0 {
		h = e
		i = f
		j = c
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	switch O {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2:
		goto bP
	default:
		h = e
		i = f
		j = c
		goto a
	}
j:
	ap = Fn1660(m, l0, ax, 0, -1)
	a = m.M
	hc = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hc == 0-base.I64_extend_i32_s(gj-gk) {
		T = k
		an = n
		H = e
		I = f
		goto h
	}
	if s != 112 {
		goto K
	}
	if d == 0 {
		goto K
	}
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(ap)
	h = e
	i = f
	j = c
	goto a
a6:
	ax = 0
	goto j
a5:
	ax = 10
	goto j
a7:
	ax = 8
	goto j
a4:
	switch s + -99 {
	case 0, 16:
		goto bQ
	default:
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aw = base.B2i32(br == 94)
	base.MemoryFill(m, b+32, aw, int32(257))
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(gi)
	if br == 94 {
		goto bR
	}
	dd = c + 1
bS:
	if br == 94 {
		goto bT
	}
	de = 1
bU:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c+de))))
	if df == 45 {
		goto bV
	}
	if df == 93 {
		goto bW
	}
	goto bM
bQ:
	base.MemoryFill(m, b+32, int32(255), int32(257))
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(gh)
	if s != 115 {
		af = c
		goto o
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(cq))) = bq
	*(*uint8)(unsafe.Add(a, uint32(cq)+4)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(bq)
	af = c
	goto o
bR:
	dd = c + 2
	goto bS
L:
	ds = 0
	bt = di
	goto I
bW:
	dh = aw ^ 1
	*(*uint8)(unsafe.Add(a, uint32(b)+126)) = uint8(dh)
	di = dh
	goto L
bV:
	dg = aw ^ 1
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(dg)
	di = dg
	goto L
bT:
	de = 2
	goto bU
K:
	if d == 0 {
		h = e
		i = f
		j = c
		goto a
	}
	switch O + 2 {
	case 0:
		goto bX
	case 1:
		goto bY
	case 2, 3:
		goto bZ
	default:
		h = e
		i = f
		j = c
		goto a
	case 5:
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	h = e
	i = f
	j = c
	goto a
bZ:
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(ap)
	h = e
	i = f
	j = c
	goto a
bY:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ap)
	h = e
	i = f
	j = c
	goto a
bX:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ap)
	h = e
	i = f
	j = c
	goto a
bP:
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	h = e
	i = f
	j = c
	goto a
bO:
	gp = m.G0
	y = gp - 32
	m.G0 = y
	A = J & 9223372036854775807
	if uint64(A+-4899634919602388992) <= uint64(A+-4323737117252386816) {
		goto b0
	}
	ci = int64(uint64(p)>>60) | A<<4
	e5 = p & 1152921504606846975
	if uint64(e5) <= 576460752303423488 {
		goto b1
	}
	w = ci + 4611686018427387905
b:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_reinterpret_i64(w | J&int64(-9223372036854775807-1))
	h = e
	i = f
	j = c
	goto a
bN:
	gn = m.G0
	x = gn - 32
	m.G0 = x
	v = J & 9223372036854775807
	if uint64(v+-4647433340469641216) <= uint64(v+-4575938696385134592) {
		goto b2
	}
	bs = base.I32_wrap_i64(int64(uint64(v) >> 25))
	cg = v & 33554431
	eY = 16777216
	if cg == eY {
		goto b3
	}
	dj = base.B2i32(uint64(eY) < uint64(cg))
b4:
	if dj == 0 {
		goto b5
	}
	t = bs + 1073741825
c:
	m.G0 = x + 32
	*(*float32)(unsafe.Add(a, uint32(d))) = base.F32_reinterpret_i32(t | base.I32_wrap_i64(int64(uint64(J)>>32))&-2147483648)
	h = e
	i = f
	j = c
	goto a
b2:
	eZ = 9223090561878065152
	if v == eZ {
		goto b6
	}
	dl = base.B2i32(uint64(eZ) < uint64(v))
b7:
	if dl != 0 {
		goto b8
	}
	if uint64(v) <= 4647433340469641215 {
		goto b9
	}
	t = 2139095040
	goto c
b5:
	dk = bs + 1073741824
	if p|(cg^16777216) != 0 {
		t = dk
		goto c
	}
	t = dk + bs&1
	goto c
b3:
	dj = base.B2i32(p != 0)
	goto b4
b8:
	t = base.I32_wrap_i64(int64(uint64(v)>>25))&4194303 | 2143289344
	goto c
b6:
	dl = base.B2i32(p != 0)
	goto b7
b9:
	dm = base.I32_wrap_i64(int64(uint64(v) >> 48))
	dn = 16257 - dm
	if !(uint32(dn) <= 112) {
		t = 0
		goto c
	}
	e0 = J&281474976710655 | 281474976710656
	Fn2670(m, x+16, p, e0, (dm+-1)&127)
	a = m.M
	Fn2669(m, x, p, e0, dn)
	a = m.M
	e1 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ay = base.I32_wrap_i64(int64(uint64(e1) >> 25))
	he = *(*int64)(unsafe.Add(a, uint32(x)))
	hf = *(*int64)(unsafe.Add(a, uint32(x)+16))
	hg = *(*int64)(unsafe.Add(a, uint32(x)+24))
	e2 = 0
	e3 = he | base.I64_extend_i32_u(base.B2i32(hf|hg != e2))
	ch = e1 & 33554431
	e4 = 16777216
	if ch == e4 {
		goto ca
	}
	do = base.B2i32(uint64(ch) < uint64(e4))
cb:
	if do == 0 {
		t = ay + 1
		goto c
	}
	if e3|(ch^16777216) != 0 {
		t = ay
		goto c
	}
	t = ay&1 + ay
	goto c
ca:
	do = base.B2i32(e3 == e2)
	goto cb
b0:
	e7 = 9223090561878065152
	if A == e7 {
		goto cc
	}
	dp = base.B2i32(uint64(e7) < uint64(A))
cd:
	if dp != 0 {
		goto ce
	}
	if uint64(A) <= 4899634919602388991 {
		goto cf
	}
	w = 9218868437227405312
	goto b
b1:
	e6 = ci + 4611686018427387904
	if e5 != 576460752303423488 {
		w = e6
		goto b
	}
	w = e6 + ci&1
	goto b
ce:
	w = (int64(uint64(p)>>60)|A<<4)&2251799813685247 | 9221120237041090560
	goto b
cc:
	dp = base.B2i32(p != 0)
	goto cd
cf:
	dq = base.I32_wrap_i64(int64(uint64(A) >> 48))
	dr = 15361 - dq
	if !(uint32(dr) <= 112) {
		w = 0
		goto b
	}
	e8 = J&281474976710655 | 281474976710656
	Fn2670(m, y+16, p, e8, (dq+-1)&127)
	a = m.M
	Fn2669(m, y, p, e8, dr)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(y)))
	hh = *(*int64)(unsafe.Add(a, uint32(y)+8))
	aM = int64(uint64(e9)>>60) | hh<<4
	hi = *(*int64)(unsafe.Add(a, uint32(y)+16))
	hj = *(*int64)(unsafe.Add(a, uint32(y)+24))
	fa = e9&1152921504606846975 | base.I64_extend_i32_u(base.B2i32(hi|hj != 0))
	if !(uint64(fa) < 576460752303423489) {
		w = aM + 1
		goto b
	}
	if fa != 576460752303423488 {
		w = aM
		goto b
	}
	w = aM&1 + aM
	goto b
bK:
	dt = 1
	q = q + dt
	bu = dt
	goto J
l:
	*(*uint8)(unsafe.Add(a, uint32(b+32+aC)+1)) = uint8(bt)
	q = aB
	bu = 0
	goto J
bL:
	du = 45
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aA == 0 {
		aB = q
		aC = du
		goto l
	}
	if aA == 93 {
		aB = q
		aC = du
		goto l
	}
	dv = q + 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(q+-1))))
	if uint32(dw) < uint32(aA) {
		goto cg
	}
	dz = aA
ch:
	aB = dv
	aC = dz
	goto l
cg:
	bv = dw
ci:
	*(*uint8)(unsafe.Add(a, uint32(cp|1+bv))) = uint8(bt)
	dx = bv + 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if uint32(dx) < uint32(dy) {
		bv = dx
		goto ci
	}
	dz = dy
	goto ch
bw:
	P = 31
	goto bx
m:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ho = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ho < 0 {
		en = el
		goto cj
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = em
	en = em
cj:
	hp = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fr = hp + base.I64_extend_i32_s(en-gS)
	if fr == 0 {
		T = k
		an = n
		H = u
		I = r
		goto h
	}
	if gq|base.B2i32(fr == ao) == 0 {
		T = k
		an = n
		H = u
		I = r
		goto h
	}
	if n == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
ck:
	if s == 99 {
		h = u
		i = r
		j = af
		goto a
	}
	if r == 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(r+am<<2))) = 0
cl:
	if u != 0 {
		goto cm
	}
	h = 0
	i = r
	j = af
	goto a
by:
	if n == 0 {
		goto cn
	}
	bJ = Fn904(m, P+16, 4)
	a = m.M
	if bJ == 0 {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = base.I64_extend_i32_u(P)<<5 | 4
	bK = bJ + 16
cp:
	if bK == 0 {
		goto u
	}
	d1 = 0
	S = bK
	bL = P
cq:
	aG = d1
cr:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bM == gD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bM + 1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	bR = gE
ct:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bR+1))))
	if gH != 0 {
		goto cu
	}
	am = aG
	aJ = S
	u = S
	r = 0
	goto m
bA:
	gr = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = 48
	bx = gr
	goto bB
bF:
	dY = 0
	dZ = b + 304
	if dZ != 0 {
		goto cv
	}
	d0 = 1
cw:
	if d0 != 0 {
		am = Q
		aJ = z
		u = dY
		r = z
		goto m
	}
	eo = dY
	goto v
bD:
	hk = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cj = hk + base.I64_extend_i32_s(dD-dE)
	fb = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fb == 0 {
		goto cx
	}
	if fb <= cj {
		bB = dD
		dF = dE
		goto cy
	}
cx:
	bA = Fn1656(m, l0)
	a = m.M
	if -1 < bA {
		goto cz
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bB = gu
	dF = gv
cy:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cj + base.I64_extend_i32_s(dF-bB)
	dH = -1
cA:
	bE = dH
	goto bE
cz:
	fc = cj + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fd = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fd == 0 {
		bD = bC
		goto M
	}
	fe = fd - fc
	if base.I64_extend_i32_s(bC-ag) <= fe {
		bD = bC
		goto M
	}
	bD = ag + base.I32_wrap_i64(fe)
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bD
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fc + base.I64_extend_i32_s(dG-ag)
	if uint32(dG) < uint32(ag) {
		goto cB
	}
	*(*uint8)(unsafe.Add(a, uint32(ag+-1))) = uint8(bA)
cB:
	dH = bA
	goto cA
bG:
	ah = dI
	goto bH
N:
	*(*int32)(unsafe.Add(a, uint32(ah))) = dU
	D = -2
	goto i
O:
	D = dT
	goto i
k:
	gz = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = 25
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	dT = -1
	goto O
bI:
	if aD == 0 {
		goto cC
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	dO = int32(uint32(dN) >> 3)
	if 7 < uint32(dO+-16|(aD>>26+dO)) {
		goto k
	}
	aE = 0
	dP = aD
	dQ = dN
	bI = b + 28
cD:
	aF = dQ&255 + -128 | dP<<6
	if aF < 0 {
		goto cE
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = dR
	if R == dR {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF
cF:
	D = 1 - aE
	goto i
cC:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	bH = base.I32_extend8_s(bG)
	if bH < 0 {
		goto cG
	}
	if R == 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
cH:
	D = base.B2i32(bH != 0)
	goto i
cG:
	dJ = *(*int32)(unsafe.Add(a, _consts[70]))
	if dJ != 0 {
		dL = dJ
		goto cI
	}
	dK = 16998892
	*(*int32)(unsafe.Add(a, _consts[70])) = dK
	dL = dK
cI:
	gx = *(*int32)(unsafe.Add(a, uint32(dL)))
	if gx != 0 {
		goto cJ
	}
	if R == 0 {
		dT = 1
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bH & 57343
	D = 1
	goto i
cJ:
	dM = bG + -194
	if 50 < uint32(dM) {
		goto k
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dM<<2)+uint32(_consts[71])))
	dU = gy
	goto N
cE:
	if aE == 0 {
		dU = aF
		goto N
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	if dS < -64 {
		aE = aE + -1
		dP = aF
		dQ = dS
		bI = bI + 1
		goto cD
	}
	goto k
cv:
	gB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = base.B2i32(gB == 0)
	goto cw
cn:
	if d == 0 {
		goto P
	}
	aH = 0
cK:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bT == gI {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bT + 1
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	bY = gJ
cM:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bY+1))))
	if gM != 0 {
		goto cN
	}
	am = aH
	aJ = d
	u = d
	r = 0
	goto m
co:
	gC = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = 48
	bK = gC
	goto cp
cO:
	E = 1
	F = S
	G = 0
	goto e
cP:
	d7 = 1
	d8 = bL<<(uint(d7)%32) | d7
	d9 = Fn906(m, S, d8)
	a = m.M
	if d9 != 0 {
		d1 = bS
		S = d9
		bL = d8
		goto cq
	}
	goto cO
cs:
	hl = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ck = hl + base.I64_extend_i32_s(d2-d3)
	ff = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ff == 0 {
		goto cQ
	}
	if ff <= ck {
		bO = d2
		d4 = d3
		goto cR
	}
cQ:
	bN = Fn1656(m, l0)
	a = m.M
	if -1 < bN {
		goto cS
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bO = gF
	d4 = gG
cR:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bO
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ck + base.I64_extend_i32_s(d4-bO)
	d6 = -1
cT:
	bR = d6
	goto ct
cS:
	fg = ck + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fh == 0 {
		bQ = bP
		goto Q
	}
	fi = fh - fg
	if base.I64_extend_i32_s(bP-aj) <= fi {
		bQ = bP
		goto Q
	}
	bQ = aj + base.I32_wrap_i64(fi)
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bQ
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fg + base.I64_extend_i32_s(d5-aj)
	if uint32(d5) < uint32(aj) {
		goto cU
	}
	*(*uint8)(unsafe.Add(a, uint32(aj+-1))) = uint8(bN)
cU:
	d6 = bN
	goto cT
cu:
	*(*uint8)(unsafe.Add(a, uint32(S+aG))) = uint8(bR)
	bS = aG + 1
	if bL != bS {
		aG = bS
		goto cr
	}
	goto cP
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bZ == gN {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ + 1
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	ek = gO
cW:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+ek+1))))
	if gR != 0 {
		goto P
	}
	aI = 0
	am = aI
	aJ = aI
	u = aI
	r = aI
	goto m
cL:
	hm = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cl = hm + base.I64_extend_i32_s(ea-eb)
	fj = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fj == 0 {
		goto cX
	}
	if fj <= cl {
		bV = ea
		ec = eb
		goto cY
	}
cX:
	bU = Fn1656(m, l0)
	a = m.M
	if -1 < bU {
		goto cZ
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bV = gK
	ec = gL
cY:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bV
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cl + base.I64_extend_i32_s(ec-bV)
	ee = -1
c0:
	bY = ee
	goto cM
cZ:
	fk = cl + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fl = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fl == 0 {
		bX = bW
		goto R
	}
	fm = fl - fk
	if base.I64_extend_i32_s(bW-ak) <= fm {
		bX = bW
		goto R
	}
	bX = ak + base.I32_wrap_i64(fm)
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bX
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fk + base.I64_extend_i32_s(ed-ak)
	if uint32(ed) < uint32(ak) {
		goto c1
	}
	*(*uint8)(unsafe.Add(a, uint32(ak+-1))) = uint8(bU)
c1:
	ee = bU
	goto c0
cN:
	*(*uint8)(unsafe.Add(a, uint32(d+aH))) = uint8(bY)
	aH = aH + 1
	goto cK
cV:
	hn = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cm = hn + base.I64_extend_i32_s(ef-eg)
	fn = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fn == 0 {
		goto c2
	}
	if fn <= cm {
		b1 = ef
		eh = eg
		goto c3
	}
c2:
	b0 = Fn1656(m, l0)
	a = m.M
	if -1 < b0 {
		goto c4
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b1 = gP
	eh = gQ
c3:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b1
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cm + base.I64_extend_i32_s(eh-b1)
	ej = -1
c5:
	ek = ej
	goto cW
c4:
	fo = cm + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fp = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fp == 0 {
		b3 = b2
		goto S
	}
	fq = fp - fo
	if base.I64_extend_i32_s(b2-al) <= fq {
		b3 = b2
		goto S
	}
	b3 = al + base.I32_wrap_i64(fq)
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b3
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fo + base.I64_extend_i32_s(ei-al)
	if uint32(ei) < uint32(al) {
		goto c6
	}
	*(*uint8)(unsafe.Add(a, uint32(al+-1))) = uint8(b0)
c6:
	ej = b0
	goto c5
cm:
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(u+am))) = uint8(gT)
	h = u
	i = r
	j = af
	goto a
ah:
	eq = k
	goto ai
s:
	goto ae
ad:
	eu = 16
	ev = 32 - base.I32_clz(int32(uint32(b8+65543)>>(uint(eu)%32))+-1)
	ew = ev & 65535 << 2
	gX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(aK+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ev)&65535)%64))<<(uint(eu)%32)+-4))) = gX
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[72]))) = aK
	goto s
t:
	goto ag
af:
	eA = 16
	eB = 32 - base.I32_clz(int32(uint32(b9+65543)>>(uint(eA)%32))+-1)
	eC = eB & 65535 << 2
	gZ = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(aL+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eB)&65535)%64))<<(uint(eA)%32)+-4))) = gZ
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[72]))) = aL
	goto t
}

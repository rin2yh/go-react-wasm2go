package p35

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p34"
	"math"
	"unsafe"
)

func Fn74(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, l int64
	var bc, bd, be, bf, v, bg, bh, w, bi, bj, bk, bl, bm, bn, bo, bp int64
	var F, G, bq, br, bs, bt, n, q, bu, bv, H, I, bw, bx, by, bz int64
	var bA, J, bB, bC, bD, bE, bF, K, bG, bH, bI, bJ, bK, bL, x, bM int64
	var bN, L, N, bO, bP, O, bQ, bR, bS, P, bT, bU, bV, Q, bW, bX int64
	var R, S, bY, bZ, T, b0, b1, b2, U, b3, b4, b5, b6, b7, V, b8 int64
	var W, X, b9, ca, Y, cb, cc, cd, Z, ce, cf, cg, aa int64
	var ch, b, ci, cj, ab, ac, ad, ck, cl, cm, cn, co, cp, ae, af, ag int32
	var cq, ah, cr, cs, ai, aj, ct, r, cu, cv, cw, cx, ak, al, am, cy int32
	var cz, an, ao, ap, cA, cB, cC, cD, cE, aq, ar, as, cF, cG, cH, cI int32
	var cJ, cK, at, au, av, cL, cM, d, aw, cN, ax, cO, ay, az, cP, cQ int32
	var cR, cS, cT, cU, aA, aB, aC, cV, cW int32
	var e, aD, y, aE, cX, cY, f, aF, s, t, aG, aH, aI, aJ, o, p float64
	var u, aK, g, aL, z, aM, h, aN, A, aO, cZ, B, aP, i, aQ, C float64
	var aR, aS, aT, j, aU, D, aV, c0, c1, k, aW, E, aX float64
	c = 0
	ch = m.G0
	b = ch - 928
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aZ
	Fn2612(m, b+880, b+656, 88000, 1377224)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if a0 == 1 {
		ab = b + 880
		goto p
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a2
	Fn1001(m, b+912, b+640)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ab = b + 912
p:
	e = *(*float64)(unsafe.Add(a, uint32(ab)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
r:
	if ad&32 == 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ck != 7 {
		goto i
	}
	cX = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cX) != 0 {
		goto i
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	Fn75(m, b+864, b+448, b+432)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	cY = *(*float64)(unsafe.Add(a, uint32(b)+864))
	u = cY
	q = a7
s:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q
	if 1 < uint64(q+-1) {
		goto t
	}
	aK = float64(0)
	if base.F64_gt(u, aK)|base.F64_lt(u, aK) == 1 {
		goto j
	}
d:
	cS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cS == 0 {
		goto u
	}
	W = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = X
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Fn1139(m, b+912, b+64, b+48, -1554927784)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Y
	cb = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cb
	if Y == 1 {
		aA = b + 816
		goto v
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	Fn1001(m, b+896, b+32)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aA = b + 896
v:
	k = *(*float64)(unsafe.Add(a, uint32(aA)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
x:
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(aC & -16777217)
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1531(m, b+912, b+16, 32800, b, 1378232, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
b:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 928
	return
a:
	return
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ac = 0
		goto y
	}
	aD = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aD)), e)
	if base.F64_lt(y, float64(0)) != 0 {
		goto z
	}
	aE = y
A:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
y:
	ad = ac
	goto r
z:
	aE = base.F64_add(y, aD)
	goto A
u:
	Fn2501(m, 42, 67560)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bb
	Fn75(m, b+912, b+624, b+608)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+912))
	l = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	if 1 < uint64(l+-1) {
		goto B
	}
	aF = float64(0)
	if base.F64_gt(f, aF)|base.F64_lt(f, aF) == 1 {
		goto k
	}
	p = f
	n = l
e:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = p
	u = p
	q = n
	goto s
k:
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bf
	Fn2612(m, b+912, b+576, 88248, 1377584)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+912))
	v = *(*int64)(unsafe.Add(a, uint32(b)+920))
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bh
	Fn2612(m, b+912, b+560, 88248, 1377656)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+912))
	w = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = t
	if v != 1 {
		goto C
	}
	ae = base.B2i32(w != 1) | base.F64_ne(s, t)
	if ae == 0 {
		goto f
	}
	o = base.F64_convert_i32_u(ae)
c:
	p = o
	n = 2
	goto e
B:
	if l == 0 {
		p = f
		n = 0
		goto e
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bd
	cn = Fn2487(m, b+592)
	a = m.M
	if cn == 0 {
		p = f
		n = l
		goto e
	}
	goto k
f:
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bn
	Fn2612(m, b+848, b+512, 97664, 1377728)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	Fn2612(m, b+832, b+496, 97664, 1377800)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+848))
	F = *(*int64)(unsafe.Add(a, uint32(b)+840))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	G = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if G != 1 {
		goto D
	}
	r = base.B2i32(F != 1) | base.F64_ne(aI, aJ)
g:
	o = base.F64_convert_i32_u(r)
	goto c
C:
	af = base.I32_wrap_i64(w)
	ag = base.I32_wrap_i64(v)
	if ag&-129 != 67 {
		goto E
	}
	if af&-129 == 67 {
		goto F
	}
E:
	if ag == af {
		goto G
	}
	o = float64(1)
	goto c
F:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bl
	ah = Fn2594(m, b+544, b+528)
	a = m.M
	if ah != 0 {
		goto f
	}
	if ah != 0 {
		goto H
	}
	aH = float64(1)
I:
	o = aH
	goto c
G:
	cq = base.B2i32(base.I32_trunc_sat_f64_u(s) != base.I32_trunc_sat_f64_u(t))
	if cq == 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(s) != base.I32_trunc_sat_f64_u(t) {
		goto J
	}
	aG = float64(0)
K:
	o = aG
	goto c
J:
	aG = float64(1)
	goto K
H:
	aH = float64(0)
	goto I
D:
	ai = base.I32_wrap_i64(F)
	aj = base.I32_wrap_i64(G)
	if aj&-129 != 67 {
		goto L
	}
	if ai&-129 == 67 {
		bq = *(*int64)(unsafe.Add(a, uint32(b)+856))
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = bq
		br = *(*int64)(unsafe.Add(a, uint32(b)+848))
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = br
		bs = *(*int64)(unsafe.Add(a, uint32(b)+832))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
		bt = *(*int64)(unsafe.Add(a, uint32(b)+840))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
		ct = Fn2594(m, b+480, b+464)
		a = m.M
		r = base.B2i32(ct == 0)
		goto g
	}
L:
	if aj != ai {
		r = 1
		goto g
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(aI) != base.I32_trunc_sat_f64_u(aJ))
	goto g
j:
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cv == 0 {
		goto M
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = H
	I = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = I
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	Fn1139(m, b+816, b+400, b+384, -1554927784)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if by == 1 {
		ak = b + 816
		goto N
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	Fn1001(m, b+896, b+368)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ak = b + 896
N:
	g = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
P:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(am | 16777216)
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	Fn1531(m, b+912, b+352, 32800, b+336, 1377872, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bF
	K = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if K == 1 {
		an = l6
		goto Q
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bH
	Fn1001(m, b+912, b+320)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	an = b + 912
Q:
	h = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
S:
	if K != 1 {
		goto b
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_ne(cZ, base.F64_convert_i32_u(ap&335544128)) != 0 {
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bJ
	Fn2612(m, b+864, b+304, 87856, 1377944)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bL
	Fn2612(m, b+912, b+288, 107224, 1378016)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+912))
	x = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = B
	if 1 < uint64(x+-1) {
		goto T
	}
	aP = float64(0)
	if base.F64_gt(B, aP)|base.F64_lt(B, aP) == 1 {
		goto l
	}
m:
	Fn76(m, b+912, l1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(Q+-1) {
		goto U
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto n
	}
o:
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	d = cM + l1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3376)))
	*(*uint8)(unsafe.Add(a, uint32(d)+2432)) = uint8(aw)
	c0 = *(*float64)(unsafe.Add(a, uint32(d)+3368))
	*(*float64)(unsafe.Add(a, uint32(d)+2424)) = c0
	if uint32(aw) < 3 {
		goto h
	}
	cN = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if ax == cN {
		goto h
	}
	if uint32(l1) < uint32(ax) {
		goto V
	}
	cO = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = int32(uint32(l1) >> 5)
	az = cO + ay&134217472 + ay&224
	b6 = *(*int64)(unsafe.Add(a, uint32(az)))
	b7 = *(*int64)(unsafe.Add(a, uint32(az)+16))
	if b6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(b7^-1) == 0 {
		goto h
	}
V:
	cP = *(*int32)(unsafe.Add(a, _consts[3]))
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(cP+int32(uint32(l1)>>9)))) = uint8(cQ)
h:
	c1 = *(*float64)(unsafe.Add(a, uint32(d)+3512))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = c1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	Fn2499(m, b+80)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if q == 0 {
		goto d
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bv
	cu = Fn2487(m, b+416)
	a = m.M
	if cu == 0 {
		goto d
	}
	goto j
M:
	Fn2501(m, 42, 67560)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		al = 0
		goto W
	}
	aL = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aL)), g)
	if base.F64_lt(z, float64(0)) != 0 {
		goto X
	}
	aM = z
Y:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aM))
W:
	am = al
	goto P
X:
	aM = base.F64_add(z, aL)
	goto Y
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		ao = 0
		goto Z
	}
	aN = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aN)), h)
	if base.F64_lt(A, float64(0)) != 0 {
		goto aa
	}
	aO = A
ab:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aO))
Z:
	ap = ao
	goto S
aa:
	aO = base.F64_add(A, aN)
	goto ab
l:
	L = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = N
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	Fn1139(m, b+912, b+256, b+240, -1554927784)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = O
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bQ
	if O == 1 {
		aq = b + 816
		goto ac
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	Fn1001(m, b+896, b+224)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aq = b + 896
ac:
	i = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto ad
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
ae:
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(as | 8192)
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Fn1531(m, b+912, b+208, 32800, b+192, 1378088, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
T:
	if x == 0 {
		goto m
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bN
	cC = Fn2487(m, b+272)
	a = m.M
	if cC == 0 {
		goto m
	}
	goto l
ad:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ar = 0
		goto af
	}
	aQ = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aQ)), i)
	if base.F64_lt(C, float64(0)) != 0 {
		goto ag
	}
	aR = C
ah:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
af:
	as = ar
	goto ae
ag:
	aR = base.F64_add(C, aQ)
	goto ah
n:
	R = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = S
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	Fn1139(m, b+912, b+160, b+144, -1554927784)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b0
	if T == 1 {
		at = b + 816
		goto ai
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b2
	Fn1001(m, b+896, b+128)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	at = b + 896
ai:
	j = *(*float64)(unsafe.Add(a, uint32(at)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
ak:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(av | 8192)
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	Fn1531(m, b+912, b+112, 32800, b+96, 1378160, 1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
U:
	if Q == 0 {
		goto o
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bX
	cI = Fn2487(m, b+176)
	a = m.M
	if cI == 0 {
		goto o
	}
	goto n
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		au = 0
		goto al
	}
	aU = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aU)), j)
	if base.F64_lt(D, float64(0)) != 0 {
		goto am
	}
	aV = D
an:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
al:
	av = au
	goto ak
am:
	aV = base.F64_add(D, aU)
	goto an
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aB = 0
		goto ao
	}
	aW = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aW)), k)
	if base.F64_lt(E, float64(0)) != 0 {
		goto ap
	}
	aX = E
aq:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
ao:
	aC = aB
	goto x
ap:
	aX = base.F64_add(E, aW)
	goto aq
}
func Fn94(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, F, G, az, aA, H, I, aB, aC, J, K, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, L, aL, aM, aN, aO, o, aP, N, aQ, aR, aS, aT, O int64
	var P, aU, aV, aW, aX, aY, aZ, a0, Q, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, R, S, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, T, i, bx, by, bz int64
	var bA, bB, bC, bD, p, bE, g, bF, bG, U, V, bH, bI, bJ, bK, W int64
	var bL, bM, X, bN, bO, Y, Z, aa, ab, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, ac, ad, bX, bY, bZ, b0, b1, b2, b3, b4, b5, ae, af, ag, b6 int64
	var b7, b8, b9, e, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, b, ah, d, q, cj, ck, cl, cm, cn, r, s, t, co, cp, cq int32
	var cr, ai, aj, cs, ct, u, v, w, cu, j, ak, cv, cw, cx, cy, cz int32
	var cA, x, y, z, cB, cC, cD, cE, cF, al, am, cG, cH, cI, cJ, cK int32
	var cL, cM, k, cN, l, an, cO, cP, cQ, A, B, C int32
	var n, ao, cR, ap, aq, ar, as, cS, cT, D, at, cU, E, au, cV, cW float64
	var cX, cY, h, cZ, av, aw, c0, ax, ay, c1, c2, f, c3 float64
	_ = cj
	c = 0
	ci = m.G0
	b = ci - 1184
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	n = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	d = ah + l2
	ao = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))))
	cj = base.B2i32(q != 1)
	if q != 1 {
		goto r
	}
	if base.F64_eq(ao, float64(0)) != 0 {
		goto h
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = n
	if q != 1 {
		goto s
	}
	if base.F64_eq(ao, float64(5)) != 0 {
		goto h
	}
s:
	ck = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ck == 0 {
		goto t
	}
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = G
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn1531(m, b+1136, b+80, 90752, b+64, 1143656, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = I
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn1531(m, b+1120, b+48, 90768, b+32, 1143728, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn == 0 {
		goto u
	}
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = J
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	r = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto i
	}
	if s&2147483519 == 67 {
		goto i
	}
	cR = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cR) != 0) != 0 {
		t = r
		goto v
	}
i:
	t = b
v:
	aF = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
c:
	m.G0 = b + 1184
	return
d:
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2592)))
	cT = *(*float64)(unsafe.Add(a, uint32(d)+2584))
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	D = *(*float64)(unsafe.Add(a, uint32(d)+2392))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = D
	at = *(*float64)(unsafe.Add(a, uint32(l5)))
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if Q != 1 {
		goto w
	}
	if j != 1 {
		goto e
	}
	if base.F64_ne(at, D) != 0 {
		goto e
	}
j:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a6
x:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ba
	Fn2612(m, b+1168, b+656, 90520, 1261304)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	cx = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	E = base.F64_convert_i32_u(base.B2i32(cx != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cU) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = E
	au = float64(0)
	if base.F64_gt(E, au)|base.F64_lt(E, au) != 0 {
		goto y
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bc
	Fn2612(m, b+1040, b+640, 90544, 1261376)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(base.B2i32(bd != 1) | base.F64_ne(cV, float64(-1)))
y:
	be = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bj
	Fn410(m, b+1088, l2, b+624, b+608, b+592)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if bk != 1 {
		goto k
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.F64_ne(cW, float64(0)) != 0 {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cA == 0 {
		goto z
	}
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bm
	x = b + 576
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y < 6 {
		goto l
	}
	if y&2147483519 == 67 {
		goto l
	}
	cX = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cX) != 0) != 0 {
		z = x
		goto A
	}
l:
	z = b + 560
A:
	bn = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto c
t:
	Fn2501(m, 42, 67560)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aI
	Fn2612(m, b+1152, b+800, 90752, 1143800)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aK
	Fn88(m, b+944, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(L+-1) {
		goto B
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto m
	}
	goto d
a:
	return
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
m:
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aO
	Fn2612(m, b+1168, b+768, 90752, 1261232)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = o
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aP
	N = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	as = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if o != 1 {
		goto C
	}
	if N != 1 {
		goto f
	}
	if base.F64_eq(as, ar) != 0 {
		goto d
	}
f:
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ct == 0 {
		goto D
	}
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = O
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aV
	u = b + 720
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto n
	}
	if v&2147483519 == 67 {
		goto n
	}
	cS = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cS) != 0) != 0 {
		w = u
		goto E
	}
n:
	w = b + 704
E:
	aW = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto c
B:
	if L == 0 {
		goto d
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aM
	cq = Fn2487(m, b+784)
	a = m.M
	if cq == 0 {
		goto d
	}
	goto m
C:
	ai = base.I32_wrap_i64(N)
	aj = base.I32_wrap_i64(o)
	if aj&-129 != 67 {
		goto F
	}
	if ai&-129 == 67 {
		goto G
	}
F:
	if aj != ai {
		goto f
	}
	if base.I32_trunc_sat_f64_u(as) == base.I32_trunc_sat_f64_u(ar) {
		goto d
	}
	goto f
G:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aT
	cs = Fn2594(m, b+752, b+736)
	a = m.M
	if cs != 0 {
		goto d
	}
	goto f
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 0
	goto x
w:
	ak = base.I32_wrap_i64(Q)
	if ak&-129 != 67 {
		goto H
	}
	if j&127 == 67 {
		goto I
	}
H:
	if ak != j {
		goto e
	}
	if base.I32_trunc_sat_f64_u(at) == base.I32_trunc_sat_f64_u(D) {
		goto j
	}
	goto e
I:
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	cv = Fn2594(m, b+688, b+672)
	a = m.M
	if cv == 0 {
		goto e
	}
	goto j
k:
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	Fn79(m, b+1168, l2, b+544, b+528, b+512)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = n
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bw
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2336)))
	cY = *(*float64)(unsafe.Add(a, uint32(d)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cY
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	Fn1693(m, b+1072, b+496, b+480)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bB
	Fn93(m, b+1168, l2, b+464, b+448)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bD
	Fn2612(m, b+1168, b+432, 90752, 1261448)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = p
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bE
	h = float64(0)
	g = 7
	if p == 0 {
		f = h
		e = g
		goto b
	}
	if p != 7 {
		goto J
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(cZ) == 0 {
		f = h
		e = g
		goto b
	}
J:
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bG
	Fn2612(m, b+1136, b+416, 90752, 1261520)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	U = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	V = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if V != 1 {
		goto K
	}
	if U != 1 {
		f = h
		e = g
		goto b
	}
	if base.F64_eq(av, aw) != 0 {
		goto g
	}
	f = h
	e = g
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = f
	cQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cQ == 0 {
		goto L
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cd
	A = b + 112
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B < 6 {
		goto o
	}
	if B&2147483519 == 67 {
		goto o
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(c3) != 0) != 0 {
		C = A
		goto M
	}
o:
	C = b + 96
M:
	ce = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
g:
	W = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	c0 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c0
	if W != 6 {
		goto N
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	Fn1507(m, b+880, b+288)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(X+-1) {
		goto O
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto p
	}
q:
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	k = Fn2481(m, cM, 72)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	l = ah + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	an = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b5
	Fn2575(m, k, an, b+176)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(k)
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	Fn1138(m, b+1056, b+160, b+144, b+128)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
P:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	f = c2
	e = b9
	goto b
K:
	al = base.I32_wrap_i64(U)
	am = base.I32_wrap_i64(V)
	if am&-129 != 67 {
		goto Q
	}
	if al&-129 == 67 {
		goto R
	}
Q:
	if am != al {
		f = h
		e = g
		goto b
	}
	if base.I32_trunc_sat_f64_u(av) == base.I32_trunc_sat_f64_u(aw) {
		goto g
	}
	f = h
	e = g
	goto b
R:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bK
	cG = Fn2594(m, b+400, b+384)
	a = m.M
	if cG == 0 {
		f = h
		e = g
		goto b
	}
	goto g
N:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bW
	Fn2612(m, b+1008, b+368, 69336, 1475144)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ac
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b2
	Fn1689(m, b+1168, b+352, b+336, b+320, b+304)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	f = c1
	e = b3
	goto b
p:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Fn2612(m, b+1024, b+256, 69336, 1261592)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aa
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	Fn1689(m, b+1056, b+240, b+224, b+208, b+192)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto P
O:
	if X == 0 {
		goto q
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	cH = Fn2487(m, b+272)
	a = m.M
	if cH == 0 {
		goto q
	}
	goto p
L:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
	goto c
}
func Fn107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, af, ag, g, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, r, aN, aO, s, aP, aQ, aR, aS, aT, aU, z, f int64
	var A, B, aV, aW, aX, aY, aZ, a0, a1, C, D, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, E, be, bf, bg, bh, bi, bj, bk, F int64
	var bl, bm, G, bn, H, I, bo, bp, J, K, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, L, N, bN, bO, bP, bQ, O, P, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg int64
	var ch, b, ci, t, k, cj, Q, n, R, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, S, T, cw, o, h, cx, cy, c, U, u, cz int32
	var cA, cB, V, cC, cD, W, X, p, Y, cE, cF, cG, cH, l, i, cI int32
	var e, Z, aa, cJ, q, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, v, dc, dd int32
	var j, w, de, ab, x, df, dg, ac, ad, y, ae, dh, di, dj, dk, dl float64
	var dm, dn, do float64
	d = 0
	ch = m.G0
	b = ch - 1120
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ag
	Fn2612(m, b+1104, b+880, 68448, 1125440)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	j = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = j
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	k = t + l1
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = t + cj
	w = *(*float64)(unsafe.Add(a, uint32(Q)+136))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = w
	if g != 1 {
		goto n
	}
	if n != 1 {
		goto c
	}
	if base.F64_ne(j, w) != 0 {
		goto c
	}
h:
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = am
	Fn2612(m, b+976, b+832, 67544, 1125800)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ao
	Fn2612(m, b+960, b+816, 69488, 1125872)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aq
	Fn2612(m, b+928, b+800, 68296, 1125944)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	av = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = at
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aA
	Fn26(m, b+1104, l1, b+784, b+768, b+752, b+736, b+720)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aE
	Fn2612(m, b+1104, b+704, 67544, 1118384)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aG
	Fn2612(m, b+1088, b+688, 68440, 1118456)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aI
	cr = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if cr != 0 {
		goto i
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(de) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
i:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if cs == 0 {
		goto o
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	Fn1531(m, b+1072, b+672, 68440, b+656, 1118528, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	v = l2
p:
	cf = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	m.G0 = b + 1120
	return
a:
	return
q:
	Fn2501(m, 42, 67560)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2501(m, 42, 67560)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(r) != 7 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(ab) == 0 {
		goto b
	}
s:
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aO
	Fn2612(m, b+1104, b+640, 87872, 1126016)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	s = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = x
	if s != 1 {
		goto t
	}
	if g != 1 {
		goto d
	}
	if base.F64_ne(x, j) != 0 {
		goto d
	}
f:
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	Fn2612(m, b+1104, b+448, 67544, 1126232)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = F
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	Fn100(m, b+1104, cL, b+432, b+416)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = G
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bn
	if base.I32_wrap_i64(G) == 0 {
		goto u
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = I
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	Fn1531(m, b+1104, b+400, 30856, b+384, 1118096, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = J
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = br
	Fn1531(m, b+1104, b+368, 87808, b+352, 1118168, 1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	Fn2612(m, b+1104, b+336, 67544, 1118384)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	Fn2612(m, b+1088, b+320, 68440, 1118456)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bz
	cR = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if cR != 0 {
		goto j
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(dm) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
j:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if cS == 0 {
		goto v
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	Fn1531(m, b+1072, b+304, 68440, b+288, 1118528, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cU == 0 {
		goto w
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bH
	Fn1531(m, b+1104, b+272, 4488, b+256, 1126304, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
x:
	v = l3
	goto p
n:
	R = base.I32_wrap_i64(g)
	if R&-129 != 67 {
		goto y
	}
	if n&127 == 67 {
		goto z
	}
y:
	if R != n {
		goto c
	}
	if base.I32_trunc_sat_f64_u(j) == base.I32_trunc_sat_f64_u(w) {
		goto h
	}
	goto c
z:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ak
	ck = Fn2594(m, b+864, b+848)
	a = m.M
	if ck == 0 {
		goto c
	}
	goto h
o:
	Fn2501(m, 42, 67560)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bJ
	Fn2612(m, b+1104, b+240, 68448, 1126376)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bK
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dn
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bM
	Fn2612(m, b+1104, b+224, 68296, 1126448)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = L
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bO
	Fn2612(m, b+960, b+208, 67544, 1126520)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	Fn2612(m, b+944, b+192, 88000, 1126592)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = O
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b0
	Fn757(m, l3, c3, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	Fn2612(m, b+1104, b+80, 67544, 1118384)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	Fn2612(m, b+1088, b+64, 68440, 1118456)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b6
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if c7 != 0 {
		goto k
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(do) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
k:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if c8 == 0 {
		goto r
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
	Fn1531(m, b+1072, b+48, 68440, b+32, 1118528, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if da == 0 {
		goto q
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ce
	Fn1531(m, b+1104, b+16, 4488, b, 1126664, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto x
d:
	o = base.I32_wrap_i64(g)
	if o != 33 {
		goto A
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aU
	h = b + 912
	cx = 0
	cy = m.G0
	c = cy - 48
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	df = *(*float64)(unsafe.Add(a, uint32(b+592)))
	u = U + base.I32_trunc_sat_f64_u(df)
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	if cz == cx {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if cA != 0 {
		goto C
	}
B:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
e:
	B = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	aV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aV
	V = base.I32_wrap_i64(B)
	if V == 33 {
		goto D
	}
	if V != 6 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665034322607079424
l:
	m.G0 = c + 48
	aY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aZ
	cC = Fn2593(m, b+576, 7576, 6)
	a = m.M
	ac = base.F64_convert_i32_s(cC)
F:
	if base.F64_eq(ac, float64(0)) != 0 {
		goto b
	}
	if o != 7 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto b
	}
G:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a1
	Fn2612(m, b+1008, b+560, 68240, 1126088)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ad = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ad
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(W)
	C = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = C
	X = t + W
	y = *(*float64)(unsafe.Add(a, uint32(X)+344))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(X)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = base.I64_extend_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = y
	ae = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	D = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if D != 1 {
		goto H
	}
	if p != 1 {
		goto b
	}
	if base.F64_ne(ae, y) != 0 {
		goto b
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ad
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a7
	Fn105(m, b+992, cF, b+512)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a9
	Fn2612(m, b+976, b+496, 68448, 1126160)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bd
	l = b + 480
	i = b + 464
	cI = m.G0
	e = cI - 32
	m.G0 = e
	E = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if E != 1 {
		goto I
	}
	be = *(*int64)(unsafe.Add(a, uint32(i)+8))
	dh = *(*float64)(unsafe.Add(a, uint32(l)))
	di = *(*float64)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(be == 1) & base.F64_eq(dh, di)
g:
	m.G0 = e + 32
	if q == 0 {
		goto b
	}
	goto f
t:
	S = base.I32_wrap_i64(g)
	T = base.I32_wrap_i64(s)
	if T&-129 != 67 {
		goto J
	}
	if S&-129 == 67 {
		goto K
	}
J:
	if T != S {
		goto d
	}
	if base.I32_trunc_sat_f64_u(x) != base.I32_trunc_sat_f64_u(j) {
		goto d
	}
	goto f
K:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aS
	cw = Fn2594(m, b+624, b+608)
	a = m.M
	if cw != 0 {
		goto f
	}
	goto d
A:
	ac = base.F64_convert_i32_u(base.B2i32(2 < uint32(o&-5)) & base.B2i32(o&-129 != 67))
	goto F
C:
	cB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = *(*int64)(unsafe.Add(a, uint32(U+cB)))
	if f == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
		goto e
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto e
	}
	if f&4398046511104 != 0 {
		Fn2482(m, c+32, f)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
E:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665051914793123840
	goto l
D:
	aW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aX
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	dg = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dg))
	goto l
H:
	Y = base.I32_wrap_i64(D)
	if Y&-129 != 67 {
		goto L
	}
	if p&127 == 67 {
		goto M
	}
L:
	if Y != p {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ae) != base.I32_trunc_sat_f64_u(y) {
		goto b
	}
	goto m
M:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a5
	cE = Fn2594(m, b+544, b+528)
	a = m.M
	if cE == 0 {
		goto b
	}
	goto m
I:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = base.I32_wrap_i64(E)
	if aa&-129 != 67 {
		goto N
	}
	if Z&-129 == 67 {
		bf = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = bf
		bg = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = bg
		bh = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(e))) = bh
		bi = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bi
		cJ = Fn2594(m, e+16, e)
		a = m.M
		q = cJ
		goto g
	}
N:
	if aa != Z {
		q = 0
		goto g
	}
	dj = *(*float64)(unsafe.Add(a, uint32(l)))
	dk = *(*float64)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(base.I32_trunc_sat_f64_u(dj) == base.I32_trunc_sat_f64_u(dk))
	goto g
w:
	Fn2501(m, 42, 67560)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2501(m, 42, 67560)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2501(m, 42, 67560)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, W, bu, X, bv, bw, bx, by, Y, bz, Z, aa, ab, j, ac, ad int64
	var ae, af, bA, bB, bC, bD, bE, bF, bG, bH, ag, ah, bI, H, ai, aj int64
	var bJ, I, ak, al, bK, bL, am, bM, bN, bO, bP, an, ao, bQ, bR, ap int64
	var bS, bT, bU, aq, ar, bV, bW, bX, bY, bZ, b0, b1, b2, as, k, at int64
	var au, b3, b4, b5, b6, b7, av, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var aw, l, ax, ay, az, aA, ch, ci, cj, ck, cl, cm, cn, co, aB, aC int64
	var cp, J, aD, aE, cq, K, aF, aG, cr, cs, ct, aH, cu, cv, cw, aI int64
	var cx, cy, cz, aJ, cA, cB, cC, cD, cE, cF, cG, cH, cI, aK int64
	var cJ, b, n, d, cK, cL, cM, aL, cN, cO, aM, aN, r, L, cP, f int32
	var aO, cQ, aP, N, cR, cS, cT, cU, cV, cW, cX, aQ, cY, aR, aS, O int32
	var v, cZ, c0, c1, c2, w, c3, c4, x, aT, aU, aV, c5, c6, c7, c8 int32
	var c9, da, db, aW, dc, aX, aY, P, y, dd, de, df, dg, z, dh, di int32
	var A, aZ, a0, a1, h, dj, dk, a2, dl, dm, dn, do, dp, dq, Q, o int32
	var dr, ds, e, a3, R, dt, du, dv, a4, dw, dx, dy, dz, a5, a6, s int32
	var S, dA, g, a7, dB, a8, T, dC, dD, dE, dF, dG, dH, dI, a9, dJ int32
	var ba, bb, U, B, dK, dL, dM, dN, C, dO, dP, D, bc, bd, be, dQ int32
	var dR, dS, dT, dU, dV, dW, bf, dX, bg, bh, V, E, dY, dZ, d0, d1 int32
	var F, d2, d3, G, bi, bj, bk, i, d4, d5, bl, d6, d7, d8, d9, ea int32
	var eb, ec int32
	var ed, bm, bn, ee, ef, p, q, eg, eh, bo, bp, ei, ej, ek, el, em float64
	var en, eo, ep, eq, bq, br, er, t, u, es, et, bs, bt, eu, ev, ew float64
	var ex, ey, ez, eA float64
	c = 0
	cJ = m.G0
	b = cJ - 1056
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
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = n + l1
	W = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ed = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = W
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bu
	Fn2612(m, b+1024, b+608, 82200, 1176200)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(X+-1) {
		goto s
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) == 1 {
		goto f
	}
g:
	eo = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eo
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = base.I64_extend_i32_u(Q)
	if Q != 33 {
		goto t
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b2
	o = b + 672
	dr = 0
	ds = m.G0
	e = ds - 48
	m.G0 = e
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ep = *(*float64)(unsafe.Add(a, uint32(b+320)))
	R = a3 + base.I32_trunc_sat_f64_u(ep)
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if dt == dr {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if du != 0 {
		goto v
	}
u:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = as
b:
	au = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = au
	b3 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b3
	a4 = base.I32_wrap_i64(au)
	if a4 == 33 {
		goto w
	}
	if a4 != 6 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665034322607079424
h:
	m.G0 = e + 48
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b7
	dw = Fn2593(m, b+304, 7560, 8)
	a = m.M
	br = base.F64_convert_i32_s(dw)
y:
	if base.F64_eq(br, float64(0)) != 0 {
		goto c
	}
	er = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = er
	av = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b8
	Fn2612(m, b+928, b+288, 82456, 1177640)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cc
	Fn1693(m, b+752, b+272, b+256)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cd
	ce = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ce
	Fn2612(m, b+912, b+240, 95944, 1177712)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+40))
	u = *(*float64)(unsafe.Add(a, uint32(d)+24))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cg
	s = b + 656
	S = b + 224
	dA = m.G0
	g = dA - 48
	m.G0 = g
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if a7 == 6 {
		goto z
	}
	if a7 != 33 {
		goto A
	}
	dB = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	es = *(*float64)(unsafe.Add(a, uint32(S)))
	T = a8 + base.I32_trunc_sat_f64_u(es)
	dC = *(*int32)(unsafe.Add(a, uint32(T)))
	if dC == dB {
		goto B
	}
	dD = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dD != 0 {
		goto C
	}
B:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aw
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aw
d:
	ay = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(g))) = az
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ay
	Fn1221(m, s, g)
	a = m.M
i:
	m.G0 = g + 48
	aA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(aA+-1) {
		goto D
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+656))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto j
	}
k:
	Fn2501(m, 42, 68104)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eb == 0 {
		goto E
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cI
F:
	m.G0 = b + 1056
	return
f:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = n + cM
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[11]))))
	if cN != 1 {
		goto G
	}
	ee = *(*float64)(unsafe.Add(a, uint32(aL)+uint32(_consts[12])))
	if base.F64_eq(ee, float64(0)) != 0 {
		goto c
	}
G:
	bx = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = by
	Fn2612(m, b+752, b+576, 95944, 1176272)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(l1)
	Y = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Y
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	p = *(*float64)(unsafe.Add(a, uint32(d)+24))
	q = *(*float64)(unsafe.Add(a, uint32(d)+40))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = p
	Z = base.I64_extend_i32_u(aN)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	aa = base.I64_extend_i32_u(aM)
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aa
	r = b + 736
	L = b + 560
	cP = m.G0
	f = cP - 48
	m.G0 = f
	aO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if aO == 6 {
		goto H
	}
	if aO != 33 {
		goto I
	}
	cQ = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	eg = *(*float64)(unsafe.Add(a, uint32(L)))
	N = aP + base.I32_trunc_sat_f64_u(eg)
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	if cR == cQ {
		goto J
	}
	cS = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if cS != 0 {
		goto K
	}
J:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ab
e:
	ad = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(f))) = ae
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ad
	Fn1221(m, r, f)
	a = m.M
l:
	m.G0 = f + 48
	af = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(af+-1) {
		goto L
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+736))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto m
	}
n:
	Fn2501(m, 42, 68104)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if X == 0 {
		goto g
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bw
	cL = Fn2487(m, b+592)
	a = m.M
	if cL == 0 {
		goto g
	}
	goto f
H:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	eh = *(*float64)(unsafe.Add(a, uint32(L)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+base.I32_trunc_sat_f64_u(eh))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[13]))))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(int32(uint32(cW)>>4) & 1)
	goto l
I:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto l
K:
	cT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j = *(*int64)(unsafe.Add(a, uint32(aP+cT)))
	if j == 0 {
		ac = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = ac
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = ac
		goto e
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = j
		goto e
	}
	if j&4398046511104 != 0 {
		Fn2482(m, f+32, j)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
m:
	aQ = b + 896
	cY = 4
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[15]))))
	O = aR * 12
	v = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16])))
	cZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[17])))
	if uint32(cZ) <= uint32(v) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16]))) = v + aS
	c0 = *(*int32)(unsafe.Add(a, _consts[18]))
	c1 = 7
	*(*uint8)(unsafe.Add(a, uint32(c0+int32(uint32(v)>>4)))) = uint8(c1)
	w = v
N:
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_convert_i32_u(w)
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	x = c4 + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(cY)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(c3)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	aT = w + 16
	aU = 2147483647
	if uint32(aT) < uint32(aU) {
		goto O
	}
	aV = aU
P:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aV
	bC = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bD
	Fn2612(m, b+880, b+528, 328, 1176344)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bH
	Fn1148(m, b+752, b+512, b+496)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	switch aM + -1 {
	case 0:
		goto Q
	default:
	case 3:
		goto R
	}
S:
	H = aa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
o:
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = H
	switch aN + -1 {
	case 0:
		goto T
	default:
	case 3:
		goto U
	}
V:
	I = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
p:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = I
	ak = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = al
	bK = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	Fn1718(m, b+992, b+480, b+464, b+448, 2, b+720)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	am = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	ei = *(*float64)(unsafe.Add(a, uint32(d)+56))
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	ej = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = ei
	bN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bP
	Fn2612(m, b+752, b+432, 73904, 1177568)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = an
	ek = *(*float64)(unsafe.Add(a, uint32(d)+72))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	aW = b + 864
	dc = 4
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[15]))))
	P = aX * 12
	y = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[16])))
	dd = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[17])))
	if uint32(dd) <= uint32(y) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[16]))) = y + aY
	de = *(*int32)(unsafe.Add(a, _consts[18]))
	df = 7
	*(*uint8)(unsafe.Add(a, uint32(de+int32(uint32(y)>>4)))) = uint8(df)
	z = y
X:
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_convert_i32_u(z)
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	A = di + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(dc)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(dh)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	aZ = z + 16
	a0 = 2147483647
	if uint32(aZ) < uint32(a0) {
		goto Y
	}
	a1 = a0
Z:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a1
	el = *(*float64)(unsafe.Add(a, uint32(b)+864))
	h = n + base.I32_trunc_sat_f64_u(el)
	em = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = em
	dj = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dj)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bQ)
	en = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = en
	bR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(db)
	dk = 4
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(dk)
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = ek
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	if a2 != 0 {
		goto aa
	}
	dl = Fn2581(m, 96224)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(dl)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ap
	bS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bU
	Fn1456(m, b+752, b+416, 1062368, b+400)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
ab:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aq
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	Fn158(m, b+752, do, b+384, b+368, b+352, b+336)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto c
L:
	if af == 0 {
		goto n
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bB
	cX = Fn2487(m, b+544)
	a = m.M
	if cX == 0 {
		goto n
	}
	goto m
M:
	c2 = Fn2503(m, aS, 7)
	a = m.M
	w = c2
	goto N
O:
	aV = aT
	goto P
R:
	if base.F64_ge(p, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto S
	}
ac:
	bI = Fn2603(m, p)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	H = bI
	goto o
Q:
	ag = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(ag) {
		goto ad
	}
	ah = ag
ae:
	H = ah
	goto o
ad:
	ah = 9221120237041090560
	goto ae
U:
	if base.F64_ge(q, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto V
	}
af:
	bJ = Fn2603(m, q)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	I = bJ
	goto p
T:
	ai = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(ai) {
		goto ag
	}
	aj = ai
ah:
	I = aj
	goto p
ag:
	aj = 9221120237041090560
	goto ah
W:
	dg = Fn2503(m, aY, 7)
	a = m.M
	z = dg
	goto X
Y:
	a1 = aZ
	goto Z
aa:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(a2)
	goto ab
t:
	if Q == 6 {
		goto ai
	}
	bq = float64(0)
aj:
	br = bq
	goto y
v:
	dv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	k = *(*int64)(unsafe.Add(a, uint32(a3+dv)))
	if k == 0 {
		at = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = at
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = at
		goto b
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = k
		goto b
	}
	if k&4398046511104 != 0 {
		Fn2482(m, e+32, k)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665051914793123840
	goto h
w:
	b4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b5
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	eq = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eq))
	goto h
ai:
	bq = float64(1)
	goto aj
z:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	et = *(*float64)(unsafe.Add(a, uint32(S)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+base.I32_trunc_sat_f64_u(et))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[13]))))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(int32(uint32(dH)>>4) & 1)
	goto i
A:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto i
C:
	dE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	l = *(*int64)(unsafe.Add(a, uint32(a8+dE)))
	if l == 0 {
		ax = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = ax
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = ax
		goto d
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = l
		goto d
	}
	if l&4398046511104 != 0 {
		Fn2482(m, g+32, l)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto d
j:
	a9 = b + 848
	dJ = 4
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[15]))))
	U = ba * 12
	B = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[16])))
	dK = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[17])))
	if uint32(dK) <= uint32(B) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[16]))) = B + bb
	dL = *(*int32)(unsafe.Add(a, _consts[18]))
	dM = 7
	*(*uint8)(unsafe.Add(a, uint32(dL+int32(uint32(B)>>4)))) = uint8(dM)
	C = B
al:
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a9))) = base.F64_convert_i32_u(C)
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	D = dP + C
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(dJ)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(dO)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 65536
	bc = C + 16
	bd = 2147483647
	if uint32(bc) < uint32(bd) {
		goto am
	}
	be = bd
an:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = be
	cj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	Fn2612(m, b+832, b+192, 328, 1177784)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	Fn1148(m, b+752, b+176, b+160)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	switch a5 + -1 {
	case 0:
		goto ao
	default:
	case 3:
		goto ap
	}
aq:
	J = base.I64_extend_i32_u(a5)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
q:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	switch a6 + -1 {
	case 0:
		goto ar
	default:
	case 3:
		goto as
	}
at:
	K = base.I64_extend_i32_u(a6)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
r:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	aF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	cr = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	Fn1718(m, b+992, b+144, b+128, b+112, 2, b+640)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	eu = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = eu
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ct
	ev = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ev
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	cu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	ew = *(*float64)(unsafe.Add(a, uint32(b)+992))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	Fn2612(m, b+752, b+96, 73904, 1177856)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+752))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	ey = *(*float64)(unsafe.Add(a, uint32(d)+72))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	bf = b + 784
	dX = 4
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[15]))))
	V = bg * 12
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[16])))
	dY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[17])))
	if uint32(dY) <= uint32(E) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[16]))) = E + bh
	dZ = *(*int32)(unsafe.Add(a, _consts[18]))
	d0 = 7
	*(*uint8)(unsafe.Add(a, uint32(dZ+int32(uint32(E)>>4)))) = uint8(d0)
	F = E
av:
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bf))) = base.F64_convert_i32_u(F)
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = d3 + F
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(dX)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(d2)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 65536
	bi = F + 16
	bj = 2147483647
	if uint32(bi) < uint32(bj) {
		goto aw
	}
	bk = bj
ax:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bk
	ez = *(*float64)(unsafe.Add(a, uint32(b)+784))
	i = n + base.I32_trunc_sat_f64_u(ez)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(cw)
	d4 = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(d4)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cv)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(dW)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = ew
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = ex
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = ey
	d5 = 4
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(d5)
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20])))
	if bl != 0 {
		goto ay
	}
	d6 = Fn2581(m, 96272)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(d6)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	cx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	Fn1456(m, b+752, b+80, 1062440, b+64)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
az:
	eA = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = eA
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aJ
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	cA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = cG
	Fn158(m, b+752, d9, b+48, b+32, b+16, b)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto c
D:
	if aA == 0 {
		goto k
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ci
	dI = Fn2487(m, b+208)
	a = m.M
	if dI == 0 {
		goto k
	}
	goto j
ak:
	dN = Fn2503(m, bb, 7)
	a = m.M
	C = dN
	goto al
am:
	be = bc
	goto an
ap:
	if base.F64_ge(u, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto aq
	}
aA:
	cp = Fn2603(m, u)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	J = cp
	goto q
ao:
	aB = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(aB) {
		goto aB
	}
	aC = aB
aC:
	J = aC
	goto q
aB:
	aC = 9221120237041090560
	goto aC
as:
	if base.F64_ge(t, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto at
	}
aD:
	cq = Fn2603(m, t)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	K = cq
	goto r
ar:
	aD = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(aD) {
		goto aE
	}
	aE = aD
aF:
	K = aE
	goto r
aE:
	aE = 9221120237041090560
	goto aF
au:
	d1 = Fn2503(m, bh, 7)
	a = m.M
	F = d1
	goto av
aw:
	bk = bi
	goto ax
ay:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(bl)
	goto az
E:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto F
}
func Fn226(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, k, l, aa, ab, ac, ad, ae, n, af, ag, ah, ai, aj, o, p int64
	var q, ak, al, am, an, ao, ap, aq, ar, r, s, as, at, t, u, au int64
	var av, v, w, aw, ax, x, y, ay, az, z, A, aA, aB, B, C, aC int64
	var aD, D, E, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, F, G, a4 int64
	var a5, H, I, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, J int64
	var by, bz, bA, bB, bC, bD, bE, bF, K, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ int64
	var bR, b, bS, bT, bU, L, N, O, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, P, cw, Q int32
	var R, i, f, cx, cy, cz, cA, g, cB, cC, h, S, T, U, V, d int32
	var cD, W, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var e, X, j, Y, Z, cR, cS, cT, cU float64
	c = 0
	bR = m.G0
	b = bR - 1360
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bS == 0 {
		goto d
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = k
	l = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = l
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	Fn1139(m, b+1328, b+880, b+864, -1554927784)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if ac == 1 {
		L = b + 1328
		goto e
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ae
	Fn1001(m, b+1072, b+848)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	L = b + 1072
e:
	e = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
g:
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(O & 1206910978)
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	Fn1531(m, b+1104, b+832, 32800, b+816, 1393352, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	Fn2612(m, b+1104, b+800, 87824, 1393424)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = o
	Z = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = Z
	if base.I32_wrap_i64(o) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(Z) != 0 {
		goto b
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = q
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	Fn1531(m, b+1104, b+272, 88024, b+256, 1393496, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	Fn1531(m, b+1312, b+240, 88040, b+224, 1393568, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = s
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	Fn1531(m, b+1104, b+208, 87840, b+192, 1393640, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = u
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	Fn1531(m, b+1296, b+176, 88008, b+160, 1393712, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = w
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	Fn1531(m, b+1280, b+144, 87976, b+128, 1393784, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = y
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	Fn1531(m, b+1104, b+112, 87936, b+96, 1393856, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = A
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn1531(m, b+1264, b+80, 87960, b+64, 1393928, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = C
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn1531(m, b+1248, b+48, 87920, b+32, 1394000, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = E
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	Fn1531(m, b+1104, b+16, 87856, b, 1394072, 1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
h:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	m.G0 = b + 1360
	return
i:
	Fn2501(m, 42, 67560)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2501(m, 42, 67560)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2501(m, 42, 67560)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2501(m, 42, 67560)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2501(m, 42, 67560)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2501(m, 42, 67560)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2501(m, 42, 67560)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2501(m, 42, 67560)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2501(m, 42, 67560)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		N = 0
		goto q
	}
	X = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), X)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto r
	}
	Y = j
s:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
q:
	O = N
	goto g
r:
	Y = base.F64_add(j, X)
	goto s
b:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aJ
	Fn2612(m, b+1312, b+784, 88024, 1394144)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if b7 == 0 {
		goto p
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aN
	Fn1531(m, b+1104, b+768, 88024, b+752, 1394216, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aR
	Fn2612(m, b+1280, b+736, 88040, 1394288)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if ca == 0 {
		goto o
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aV
	Fn1531(m, b+1104, b+720, 88040, b+704, 1394360, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aZ
	Fn2612(m, b+1248, b+688, 87840, 1394432)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if cd == 0 {
		goto n
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a3
	Fn1531(m, b+1104, b+672, 87840, b+656, 1394504, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = G
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = G
	Fn1531(m, b+1104, b+640, 88008, b+624, 1394576, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = I
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	Fn1531(m, b+1104, b+608, 87792, b+592, 1394648, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a9
	Fn2612(m, b+1232, b+576, 87976, 1394720)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto m
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bd
	Fn1531(m, b+1104, b+560, 87976, b+544, 1394792, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	Fn2612(m, b+1216, b+528, 87936, 1394864)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto l
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bj
	Fn1531(m, b+1104, b+512, 87936, b+496, 1394936, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bl
	Fn2612(m, b+1200, b+480, 87960, 1395008)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		goto k
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	Fn1531(m, b+1104, b+464, 87960, b+448, 1395080, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = br
	Fn2612(m, b+1184, b+432, 68448, 1395152)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		goto j
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bv
	Fn1531(m, b+1104, b+416, 68448, b+400, 1395224, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bx
	Fn2612(m, b+1168, b+384, 87920, 1395296)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = J
	by = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l2))) = by
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if base.I32_wrap_i64(J) != 7 {
		goto c
	}
	cR = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cR) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = 0
t:
	if bz == 0 {
		goto i
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bO
	Fn1531(m, b+1104, b+304, 87920, b+288, 1395512, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto h
c:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bB
	Fn2612(m, b+1104, b+368, 88040, 1395368)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	Fn2612(m, b+1104, b+352, 88056, 1395440)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	P = b + 1136
	cw = 2
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[15]))))
	i = Q * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	if uint32(cx) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16]))) = f + R
	cy = *(*int32)(unsafe.Add(a, _consts[18]))
	cz = 7
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(f)>>4)))) = uint8(cz)
	g = f
v:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_convert_i32_u(g)
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	h = cC + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(cw)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cB)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	S = g + 16
	T = 2147483647
	if uint32(S) < uint32(T) {
		goto w
	}
	U = T
x:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	d = V + base.I32_trunc_sat_f64_u(cU)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bF)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = cT
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cS
	cD = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cD)
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[22])))
	if W != 0 {
		goto y
	}
	cE = Fn2581(m, 109664)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(cE)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	Fn1456(m, b+1104, b+336, 1071512, b+320)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
z:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bK
	goto t
u:
	cA = Fn2503(m, R, 7)
	a = m.M
	g = cA
	goto v
w:
	U = S
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(W)
	goto z
}
func Fn268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, cr, ao, cs, ct, cu, cv, ap, aq, cw, cx, cy, cz, cA, ar, cB int64
	var cC, cD, cE, as, at, cF, cG, cH, cI, cJ, au, cK, cL, cM, cN, av int64
	var aw, cO, cP, cQ, cR, ax, cS, cT, ay, az, u, aA, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, aB, aC, c2, c3, c4, c5, aD, v, c6, c7, c8, aE int64
	var c9, da, db, q, L, o, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, N, O, P, Q, aQ, aR, R, S, w, T, aS, U, aT, x, aU int64
	var dc, aV, y, dd, de, df, dg, dh, di, z, dj, dk, dl, dm, dn, do int64
	var dp, aW, A, dq, dr, ds, dt, aX int64
	var du, b, dv, c, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, aY, dG int32
	var aZ, a0, dH, dI, B, a1, dJ, dK, a2, dL, a3, a4, a5, a6, dM, C int32
	var dN, dO, a7, dP, a8, D, V, a9, ba, bb, E, bc, bd, be, bf, W int32
	var F, G, bg, bh, X, bi, bj, H, bk, bl, bm, bn, bo, dQ, bp, bq int32
	var br, bs, dR, dS, bt, bu, bv, g, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, bw, bx, by, bz, bA, bB, bC int32
	var ea, eb, ec, bD, bE, h, ed, ee, ef, eg, eh, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, es, et, bF, bG, bH, bI, bJ, bK, eu, ev, bL int32
	var ew, bM, bN, ex, ey int32
	var ez, eA, Y, bO, eB, eC, eD, bP, eE, eF, eG, bQ, eH, eI, Z, bR float64
	var eJ, eK, eL, j, d, bS, aa, bT, bU, bV, ab, bW, eM, eN, e, eO float64
	var i, I, bX, bY, r, bZ, f, b0, b1, ac, b2, b3, b4, ad, b5, b6 float64
	var ae, b7, b8, af, b9, eP, k, eQ, p, ca, ag, cb, J, eR, l, cc float64
	var ah, cd, s, ce, ai, cf, cg, aj, ch, eS, eT, ci, ak, cj, K, eU float64
	var n, ck, al, cl, cm, am, cn, co, an, cp, cq float64
	t = 0
	du = m.G0
	b = du - 736
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	c = dv + l1
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cr
	ez = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ez
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	eA = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = eA
	Y = base.F64_convert_i32_u(l1)
	if ao != 1 {
		goto n
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ct
o:
	bO = *(*float64)(unsafe.Add(a, uint32(b)+688))
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(dx)
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = base.F64_add(bO, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bO
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	eB = *(*float64)(unsafe.Add(a, uint32(c)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Y
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1904)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aq
	cw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	cz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cz
	Fn1685(m, b+608, b+496, b+480, b+464)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cA
	eC = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = eC
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	eD = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = eD
	if ar != 1 {
		goto p
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cC
q:
	bP = *(*float64)(unsafe.Add(a, uint32(b)+608))
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(dA)
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = base.F64_add(bP, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bP
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = as
	eE = *(*float64)(unsafe.Add(a, uint32(c)+1912))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = eE
	at = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1920)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = at
	cF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	cI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cI
	Fn1685(m, b+608, b+432, b+416, b+400)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cJ
	eF = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = eF
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = au
	eG = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = eG
	if au != 1 {
		goto r
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cL
s:
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(dD)
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = base.F64_add(bQ, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bQ
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = av
	eH = *(*float64)(unsafe.Add(a, uint32(c)+1928))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Y
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1936)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aw
	cO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	cR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cR
	Fn1685(m, b+608, b+368, b+352, b+336)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	eI = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+1928)) = eI
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1936)) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto c
	}
	dF = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	if aY == dF {
		goto c
	}
	if uint32(l1) < uint32(aY) {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, _consts[2]))
	aZ = int32(uint32(l1) >> 5)
	a0 = dG + aZ&134217472 + aZ&224
	cS = *(*int64)(unsafe.Add(a, uint32(a0)))
	cT = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	if cS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cT^-1) == 0 {
		goto c
	}
t:
	dH = *(*int32)(unsafe.Add(a, _consts[3]))
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(dH+int32(uint32(l1)>>9)))) = uint8(dI)
c:
	Z = *(*float64)(unsafe.Add(a, uint32(c)+1912))
	*(*float64)(unsafe.Add(a, uint32(l2))) = Z
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1920)))
	ay = 255
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(B) & ay
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1904)))
	az = int64(*(*uint8)(unsafe.Add(a, uint32(c)+640)))
	bR = *(*float64)(unsafe.Add(a, uint32(c)+1896))
	eJ = *(*float64)(unsafe.Add(a, uint32(c)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = eJ
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bR
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = az
	aA = base.I64_extend_i32_u(a1) & ay
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	cU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cV
	Fn1682(m, b+704, b+320, b+304, b+288)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if cW == 1 {
		a2 = b + 704
		goto u
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cY
	Fn1001(m, b+608, b+272)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	a2 = b + 608
u:
	eK = *(*float64)(unsafe.Add(a, uint32(a2)))
	if a1&255 == 1 {
		j = bR
		goto v
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c0
	Fn1001(m, b+608, b+256)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+608))
	j = eL
v:
	d = base.F64_add(base.F64_sub(float64(32), eK), float64(-1))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
x:
	bU = base.F64_abs(d)
	if base.F64_lt(bU, float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
z:
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if c1 != 1 {
		goto A
	}
	eM = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(eM, float64(1))
B:
	C = a4 & base.I32_rotl(int32(-2), a6)
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+640)))
	eN = *(*float64)(unsafe.Add(a, uint32(c)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aD
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c8
	Fn1682(m, b+608, b+208, b+192, b+176)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aE
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c9
	if aE == 1 {
		a7 = b + 704
		goto C
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = db
	Fn1001(m, b+608, b+160)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	a7 = b + 608
C:
	e = base.F64_convert_i32_s(C)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	eO = *(*float64)(unsafe.Add(a, uint32(a7)))
	i = base.F64_add(d, base.F64_sub(float64(32), eO))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = i
	if base.F64_gt(i, float64(30)) == 0 {
		goto D
	}
	if base.F64_gt(d, float64(0)) == 0 {
		goto d
	}
	if base.F64_le(d, float64(2.147483647e+09)) == 0 {
		goto d
	}
	if base.F64_ne(d, base.F64_trunc(d)) != 0 {
		goto d
	}
	dP = base.I32_rem_s(base.I32_trunc_sat_f64_s(d), int32(5))
	bZ = base.F64_convert_i32_s(dP)
E:
	f = base.F64_sub(d, bZ)
	b0 = base.F64_abs(e)
	if base.F64_lt(b0, float64(9.223372036854776e+18)) != 0 {
		bl = C
		goto F
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		bk = 0
		goto G
	}
	b1 = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), b1)), e)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto H
	}
	b2 = ac
I:
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b2))
G:
	bl = bk
F:
	b3 = base.F64_abs(f)
	if base.F64_lt(b3, float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
K:
	bo = -1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(bl & int32(int64(bo<<(uint(bn)%32))^int64(bo)))
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	aU = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	dc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dc
	Fn1408(m, b+624, b+128, b+112)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if base.F64_lt(b0, float64(9.223372036854776e+18)) != 0 {
		bq = C
		goto L
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		bp = 0
		goto M
	}
	b6 = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), b6)), e)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto N
	}
	b7 = ae
O:
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b7))
M:
	bq = bp
L:
	if base.F64_lt(b3, float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = Y
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+640)))
	eP = *(*float64)(unsafe.Add(a, uint32(c)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = eP
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	dd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	k = base.F64_sub(d, f)
	Fn1682(m, b+688, b+96, b+80, b+64)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if dg == 1 {
		bt = b + 688
		goto R
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = di
	Fn1001(m, b+608, b+48)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bt = b + 608
R:
	eQ = *(*float64)(unsafe.Add(a, uint32(bt)))
	p = base.F64_add(k, base.F64_sub(float64(32), eQ))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
T:
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if z&-129 != 67 {
		goto U
	}
	g = base.I32_trunc_sat_f64_u(J)
	dT = *(*int32)(unsafe.Add(a, _consts[23]))
	if dT != g {
		goto V
	}
	dU = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = dU
V:
	dV = *(*int32)(unsafe.Add(a, _consts[25]))
	if dV != g {
		goto W
	}
	dW = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = dW
W:
	dX = *(*int32)(unsafe.Add(a, _consts[27]))
	if dX != g {
		goto X
	}
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = dY
X:
	dZ = *(*int32)(unsafe.Add(a, _consts[29]))
	if dZ != g {
		goto Y
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = d0
Y:
	d1 = *(*int32)(unsafe.Add(a, _consts[31]))
	if d1 != g {
		goto Z
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = d2
Z:
	d3 = *(*int32)(unsafe.Add(a, _consts[33]))
	if d3 != g {
		goto aa
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = d4
aa:
	d5 = *(*int32)(unsafe.Add(a, _consts[35]))
	if d5 != g {
		goto ab
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = d6
ab:
	d7 = *(*int32)(unsafe.Add(a, _consts[37]))
	if d7 != g {
		goto ac
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = d8
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = J
ad:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	Fn1001(m, b+608, b+32)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+608))
	l = eR
ae:
	bw = bq >> (uint(bs) % 32)
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	by = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ag:
	s = base.F64_convert_i32_s(bw)
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto ah
	}
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ai:
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) != 0 {
		bC = bw
		goto aj
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		bB = 0
		goto ak
	}
	cg = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cg)), s)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto al
	}
	ch = aj
am:
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ch))
ak:
	bC = bB
aj:
	ea = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1904)) = uint8(ea)
	*(*float64)(unsafe.Add(a, uint32(c)+1896)) = base.F64_convert_i32_s(int32(int64(by<<(uint(bA)%32))|int64(int32(1)<<(uint(bv)%32))) | bC)
	dl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if dl != 1 {
		goto f
	}
	if B&255 != 1 {
		goto f
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+624))
	eb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1920)) = uint8(eb)
	*(*float64)(unsafe.Add(a, uint32(c)+1912)) = base.F64_add(eS, Z)
e:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	m.G0 = b + 736
	return
n:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cv
	Fn989(m, b+688, b+512)
	a = m.M
	dw = m.ExcPending
	if dw == 0 {
		goto o
	}
a:
	return
p:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cE
	Fn989(m, b+608, b+448)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto q
r:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cN
	Fn989(m, b+608, b+384)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto s
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		a3 = 0
		goto an
	}
	bS = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bS)), j)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto ao
	}
	bT = aa
ap:
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bT))
an:
	a4 = a3
	goto x
ao:
	bT = base.F64_add(aa, bS)
	goto ap
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		a5 = 0
		goto aq
	}
	bV = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), bV)), d)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto ar
	}
	bW = ab
as:
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
aq:
	a6 = a5
	goto z
ar:
	bW = base.F64_add(ab, bV)
	goto as
A:
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aB
	aC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aC
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c2
	Fn1004(m, b+608, b+240, b+224)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l4))) = c5
	goto B
g:
	ev = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	if bL == ev {
		goto h
	}
	if uint32(l1) < uint32(bL) {
		goto at
	}
	ew = *(*int32)(unsafe.Add(a, _consts[2]))
	bM = int32(uint32(l1) >> 5)
	bN = ew + bM&134217472 + bM&224
	ds = *(*int64)(unsafe.Add(a, uint32(bN)))
	dt = *(*int64)(unsafe.Add(a, uint32(bN)+16))
	if ds&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(dt^-1) == 0 {
		goto h
	}
at:
	ex = *(*int32)(unsafe.Add(a, _consts[3]))
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(ex+int32(uint32(l1)>>9)))) = uint8(ey)
h:
	goto e
D:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
av:
	K = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if A&-129 != 67 {
		goto aw
	}
	h = base.I32_trunc_sat_f64_u(K)
	ed = *(*int32)(unsafe.Add(a, _consts[23]))
	if ed != h {
		goto ax
	}
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = ee
ax:
	ef = *(*int32)(unsafe.Add(a, _consts[25]))
	if ef != h {
		goto ay
	}
	eg = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = eg
ay:
	eh = *(*int32)(unsafe.Add(a, _consts[27]))
	if eh != h {
		goto az
	}
	ei = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = ei
az:
	ej = *(*int32)(unsafe.Add(a, _consts[29]))
	if ej != h {
		goto aA
	}
	ek = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = ek
aA:
	el = *(*int32)(unsafe.Add(a, _consts[31]))
	if el != h {
		goto aB
	}
	em = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = em
aB:
	en = *(*int32)(unsafe.Add(a, _consts[33]))
	if en != h {
		goto aC
	}
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = eo
aC:
	ep = *(*int32)(unsafe.Add(a, _consts[35]))
	if ep != h {
		goto aD
	}
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = eq
aD:
	er = *(*int32)(unsafe.Add(a, _consts[37]))
	if er != h {
		goto aE
	}
	es = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = es
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = K
aF:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dr
	Fn1001(m, b+608, b+144)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+608))
	n = eU
aG:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	bG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aI:
	if base.F64_lt(bU, float64(9.223372036854776e+18)) == 0 {
		goto aJ
	}
	bI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
aK:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		bK = C
		goto aL
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		bJ = 0
		goto aM
	}
	co = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), co)), e)
	if base.F64_lt(an, float64(0)) != 0 {
		goto aN
	}
	cp = an
aO:
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cp))
aM:
	bK = bJ
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	cq = base.F64_convert_i32_s(int32(int64(bG<<(uint(bI)%32))|int64(int32(1)<<(uint(bE)%32))) | bK)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cq
	*(*uint8)(unsafe.Add(a, uint32(c)+1920)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+1912)) = Z
	eu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1904)) = uint8(eu)
	*(*float64)(unsafe.Add(a, uint32(c)+1896)) = cq
	if uint32(B&255) < 3 {
		goto e
	}
	goto g
d:
	I = float64(5)
	q = base.I64_reinterpret_f64(I)
	L = q << 1
	if L == 0 {
		goto i
	}
	if base.F64_ne(I, I) != 0 {
		goto i
	}
	o = base.I64_reinterpret_f64(d)
	a8 = 2047
	D = base.I32_wrap_i64(int64(uint64(o)>>52)) & a8
	if D != a8 {
		goto aP
	}
i:
	bX = base.F64_mul(d, I)
	r = base.F64_div(bX, bX)
b:
	bZ = r
	goto E
aP:
	aF = o << 1
	if uint64(L) < uint64(aF) {
		goto aQ
	}
	if aF == L {
		goto aR
	}
	bY = d
aS:
	r = bY
	goto b
aQ:
	V = base.I32_wrap_i64(int64(uint64(q)>>52)) & 2047
	if D != 0 {
		goto aT
	}
	a9 = 0
	aG = o << 12
	if aG < 0 {
		E = a9
		goto aU
	}
	aH = aG
	ba = a9
aV:
	bb = ba + -1
	aI = aH << 1
	if -1 < aI {
		aH = aI
		ba = bb
		goto aV
	}
	E = bb
aU:
	aJ = o << (uint(base.I64_extend_i32_u(1-E)) % 64)
	if V != 0 {
		aL = aJ
		bc = E
		goto j
	}
	aM = aJ
	bd = E
aW:
	aN = q << 12
	if 0 <= aN {
		goto aX
	}
	W = 0
aY:
	N = q << (uint(base.I64_extend_i32_u(1-W)) % 64)
	O = aM
	F = bd
	G = W
aZ:
	if F <= G {
		R = O
		X = F
		goto k
	}
	P = O
	bg = F
a0:
	Q = P - N
	if Q <= -1 {
		aQ = P
		goto l
	}
	if Q != 0 {
		aQ = Q
		goto l
	}
	r = base.F64_mul(d, float64(0))
	goto b
aR:
	bY = base.F64_mul(d, float64(0))
	goto aS
j:
	N = q&4503599627370495 | 4503599627370496
	O = aL
	F = bc
	G = V
	goto aZ
aT:
	aK = o&4503599627370495 | 4503599627370496
	if V == 0 {
		aM = aK
		bd = D
		goto aW
	}
	aL = aK
	bc = D
	goto j
aX:
	aO = aN
	be = 0
a1:
	bf = be + -1
	aP = aO << 1
	if -1 < aP {
		aO = aP
		be = bf
		goto a1
	}
	W = bf
	goto aY
k:
	S = R - N
	if S <= -1 {
		w = R
		goto m
	}
	if S != 0 {
		w = S
		goto m
	}
	r = base.F64_mul(d, float64(0))
	goto b
a2:
	R = aR
	X = G
	goto k
l:
	aR = aQ << 1
	bh = bg + -1
	if G < bh {
		P = aR
		bg = bh
		goto a0
	}
	goto a2
m:
	if 4503599627370495 < uint64(w) {
		U = w
		H = X
		goto a3
	}
	T = w
	bi = X
a4:
	bj = bi + -1
	aS = T << 1
	if uint64(T) < 2251799813685248 {
		T = aS
		bi = bj
		goto a4
	}
	U = aS
	H = bj
a3:
	if H <= 0 {
		goto a5
	}
	aT = U + -4503599627370496 | base.I64_extend_i32_u(H)<<52
a6:
	r = base.F64_reinterpret_i64(aT | o&int64(-9223372036854775807-1))
	goto b
a5:
	aT = int64(uint64(U) >> (uint(base.I64_extend_i32_u(1-H)) % 64))
	goto a6
H:
	b2 = base.F64_add(ac, b1)
	goto I
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		bm = 0
		goto a7
	}
	b4 = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), b4)), f)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto a8
	}
	b5 = ad
a9:
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b5))
a7:
	bn = bm
	goto K
a8:
	b5 = base.F64_add(ad, b4)
	goto a9
N:
	b7 = base.F64_add(ae, b6)
	goto O
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		br = 0
		goto ba
	}
	b8 = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), b8)), f)
	if base.F64_lt(af, float64(0)) != 0 {
		goto bb
	}
	b9 = af
bc:
	br = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b9))
ba:
	bs = br
	goto Q
bb:
	b9 = base.F64_add(af, b8)
	goto bc
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bu = 0
		goto bd
	}
	ca = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), ca)), p)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto be
	}
	cb = ag
bf:
	bu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cb))
bd:
	bv = bu
	goto T
be:
	cb = base.F64_add(ag, ca)
	goto bf
U:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	if z == 1 {
		l = J
		goto ae
	}
	goto ad
af:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bx = 0
		goto bg
	}
	cc = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cc)), l)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto bh
	}
	cd = ah
bi:
	bx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cd))
bg:
	by = bx
	goto ag
bh:
	cd = base.F64_add(ah, cc)
	goto bi
ah:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		bz = 0
		goto bj
	}
	ce = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), ce)), k)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto bk
	}
	cf = ai
bl:
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cf))
bj:
	bA = bz
	goto ai
bk:
	cf = base.F64_add(ai, ce)
	goto bl
al:
	ch = base.F64_add(aj, cg)
	goto am
f:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dp
	Fn1501(m, b+720, b+16, b)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(c)+1920)) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(c)+1912)) = eT
	if 3 <= uint32(base.I32_wrap_i64(aW)) {
		goto g
	}
	goto e
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		bD = 0
		goto bm
	}
	ci = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ci)), i)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto bn
	}
	cj = ak
bo:
	bD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cj))
bm:
	bE = bD
	goto av
bn:
	cj = base.F64_add(ak, ci)
	goto bo
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = A
	if A == 1 {
		n = K
		goto aG
	}
	goto aF
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		bF = 0
		goto bp
	}
	ck = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), ck)), n)
	if base.F64_lt(al, float64(0)) != 0 {
		goto bq
	}
	cl = al
br:
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
bp:
	bG = bF
	goto aI
bq:
	cl = base.F64_add(al, ck)
	goto br
aJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		bH = 0
		goto bs
	}
	cm = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), cm)), d)
	if base.F64_lt(am, float64(0)) != 0 {
		goto bt
	}
	cn = am
bu:
	bH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
bs:
	bI = bH
	goto aK
bt:
	cn = base.F64_add(am, cm)
	goto bu
aN:
	cp = base.F64_add(an, co)
	goto aO
}
func Fn311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, K, aO, L, aP, aQ, N, aR, aS, O, h, P, Q, aT, aU, aV int64
	var aW, aX, aY, aZ, R, a0, a1, a2, S, i, T, U, a3, a4, a5, a6 int64
	var a7, z, a8, a9, ba, bb, bc, bd, be, V, W, bf, bg, bh, bi, bj int64
	var A, X, bk, bl, Y, Z, bm, bn, bo, bp, bq, br, aa, ab, bs, bt int64
	var bu, bv, bw, bx, by, ac, bz, bA, bB, bC, bD, j, bE, B, ad, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, r, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, ae, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, C, s, ci, cj, ck, cl, cm, cn int64
	var co, af int64
	var cp, b, l, e, cq, cr, ag, cs, ah, ai, ct, cu, D, n, cv, cw int32
	var c, aj, E, cx, cy, cz, ak, cA, cB, al, o, cC, cD, d, am, F int32
	var cE, cF, cG, an, cH, cI, cJ, cK, cL, cM, cN, G, p, cO, cP, cQ int32
	var ao, ap, H, t, cR, cS, cT, cU, q, cV, aq, u, ar, as, cW, at int32
	var cX, au, av, cY, cZ, v, c0, c1, c2, c3, c4, c5, aw, k, c6, c7 int32
	var c8, ax, c9, da, db, dc, dd, ay, de, df, dg, w, dh, x, az, di int32
	var dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, I, ds, y, aA, dt, du, aB, aC, aD, aE, dv, aF float64
	var dw, dx, aG, aH, aI, aJ, dy, aK, aL, dz, g, dA, dB, aM, dC, J float64
	var dD, aN float64
	_ = c1
	f = 0
	cp = m.G0
	b = cp - 944
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	e = l + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2336)))
	do = *(*float64)(unsafe.Add(a, uint32(e)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	aO = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	Fn1693(m, b+896, b+688, b+672)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(e)+2312)) = dp
	L = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(e)+2320)) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto f
	}
	cr = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if ag == cr {
		goto f
	}
	if uint32(l1) < uint32(ag) {
		goto w
	}
	cs = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = int32(uint32(l1) >> 5)
	ai = cs + ah&134217472 + ah&224
	aP = *(*int64)(unsafe.Add(a, uint32(ai)))
	aQ = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if aP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aQ^-1) == 0 {
		goto f
	}
w:
	ct = *(*int32)(unsafe.Add(a, _consts[3]))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(l1)>>9)))) = uint8(cu)
f:
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	D = base.I32_wrap_i64(N)
	if D != 33 {
		goto x
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aS
	n = b + 784
	cv = 0
	cw = m.G0
	c = cw - 48
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	dq = *(*float64)(unsafe.Add(a, uint32(b+656)))
	E = aj + base.I32_trunc_sat_f64_u(dq)
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	if cx == cv {
		goto y
	}
	cy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if cy != 0 {
		goto z
	}
y:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = O
b:
	Q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	aT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT
	ak = base.I32_wrap_i64(Q)
	if ak == 33 {
		goto A
	}
	if ak != 6 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665034322607079424
l:
	m.G0 = c + 48
	aW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aX
	cA = Fn2593(m, b+640, 7576, 6)
	a = m.M
	I = base.F64_convert_i32_s(cA)
C:
	if base.F64_eq(I, float64(0)) != 0 {
		y = I
		goto D
	}
	ds = *(*float64)(unsafe.Add(a, uint32(l5)))
	y = base.F64_convert_i32_u(base.B2i32(N&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ds) != 0))
D:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = y
	aA = float64(0)
	if base.F64_gt(y, aA)|base.F64_lt(y, aA) != 1 {
		goto E
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aZ
	Fn2612(m, b+928, b+624, 31232, 1111112)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = R
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a0
	al = base.I32_wrap_i64(R)
	if al != 33 {
		goto F
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a2
	o = b + 768
	cC = 0
	cD = m.G0
	d = cD - 48
	m.G0 = d
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = *(*float64)(unsafe.Add(a, uint32(b+608)))
	F = am + base.I32_trunc_sat_f64_u(dt)
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if cE == cC {
		goto G
	}
	cF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if cF != 0 {
		goto H
	}
G:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = S
c:
	U = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a3
	an = base.I32_wrap_i64(U)
	if an == 33 {
		goto I
	}
	if an != 6 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665034322607079424
m:
	m.G0 = d + 48
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a7
	cH = Fn2593(m, b+592, 7560, 8)
	a = m.M
	aC = base.F64_convert_i32_s(cH)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aC
E:
	z = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = z
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a8
	if 1 < uint64(z+-1) {
		goto L
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto n
	}
g:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2304)))
	if cK != 7 {
		goto M
	}
	dv = *(*float64)(unsafe.Add(a, uint32(e)+2296))
	if base.I32_trunc_sat_f64_u(dv) == 0 {
		goto o
	}
M:
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2352)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = V
	aF = *(*float64)(unsafe.Add(a, uint32(e)+2344))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aF
	if V != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(aF) == 0 {
		goto o
	}
h:
	W = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2304)))
	dw = *(*float64)(unsafe.Add(a, uint32(e)+2296))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = W
	bf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	bh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bh
	Fn308(m, b+928, b+528, b+512)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bj
	Fn2612(m, b+928, b+496, 4208, 1111616)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	X = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	dx = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_wrap_i64(A) != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(dx) != 0 {
		goto h
	}
o:
	aG = base.F64_convert_i32_u(l1)
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bl
	Fn2612(m, b+928, b+480, 69320, 1111688)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Y
	aH = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aH
	G = base.I32_trunc_sat_f64_u(aH)
	p = base.I32_wrap_i64(Y)
	if p != 7 {
		goto N
	}
	if G == 0 {
		goto i
	}
N:
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2352)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Z
	aI = *(*float64)(unsafe.Add(a, uint32(e)+2344))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aI
	if Z != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto O
	}
j:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	Fn308(m, b+928, b+464, b+448)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = br
	Fn2612(m, b+928, b+432, 4208, 1111760)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aa
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aJ
	if base.I32_wrap_i64(aa) != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(aJ) != 0 {
		goto j
	}
O:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2256)))
	if cQ != 1 {
		goto P
	}
	dy = *(*float64)(unsafe.Add(a, uint32(e)+2248))
	if base.F64_eq(dy, float64(0)) != 0 {
		goto i
	}
P:
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2304)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ab
	aK = *(*float64)(unsafe.Add(a, uint32(e)+2296))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aK
	if ab != 7 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(aK) != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aG
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[15]))))
	H = ao * 12
	t = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16])))
	cR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17])))
	if uint32(cR) <= uint32(t) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16]))) = t + ap
	cS = *(*int32)(unsafe.Add(a, _consts[18]))
	cT = 72
	*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(t)>>4)))) = uint8(cT)
	q = t
R:
	cV = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	u = aq + q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 4
	ar = q + 16
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	base.MemoryFill(m, aq+ar, int32(0), int32(32))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(l+q))) = as
	aL = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aL
	*(*float64)(unsafe.Add(a, uint32(e)+2296)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	cW = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+2304)) = uint8(cW)
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	if at == as {
		goto q
	}
	if uint32(l1) < uint32(at) {
		goto S
	}
	cX = *(*int32)(unsafe.Add(a, _consts[2]))
	au = int32(uint32(l1) >> 5)
	av = cX + au&134217472 + au&224
	bs = *(*int64)(unsafe.Add(a, uint32(av)))
	bt = *(*int64)(unsafe.Add(a, uint32(av)+16))
	if bs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bt^-1) == 0 {
		goto q
	}
S:
	cY = *(*int32)(unsafe.Add(a, _consts[3]))
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(cY+int32(uint32(l1)>>9)))) = uint8(cZ)
q:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bv
p:
	dz = *(*float64)(unsafe.Add(a, uint32(b)+864))
	v = l + G
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+872)))
	c1 = base.B2i32(p != 72)
	g = float64(0)
k:
	if p != 72 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(c2)
U:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = g
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ac
	bz = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if bz != ac {
		goto V
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.F64_lt(g, dA) != 0 {
		goto r
	}
i:
	aN = *(*float64)(unsafe.Add(a, uint32(e)+2360))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2368)))
	if C != 7 {
		goto W
	}
	if base.I32_trunc_sat_f64_u(aN) == 0 {
		goto X
	}
W:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = C
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	ci = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	Fn1689(m, b+928, b+48, b+32, b+16, b)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
X:
	dn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dn == 0 {
		goto Y
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
Z:
	m.G0 = b + 944
	return
a:
	return
x:
	I = base.F64_convert_i32_u(base.B2i32(2 < uint32(D&-5)) & base.B2i32(D&-129 != 67))
	goto C
z:
	cz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h = *(*int64)(unsafe.Add(a, uint32(aj+cz)))
	if h == 0 {
		P = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = P
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		Fn2482(m, c+32, h)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665051914793123840
	goto l
A:
	aU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aV
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	dr = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dr))
	goto l
F:
	if al == 6 {
		goto aa
	}
	aB = float64(0)
ab:
	aC = aB
	goto K
H:
	cG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = *(*int64)(unsafe.Add(a, uint32(am+cG)))
	if i == 0 {
		T = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = T
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = T
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn2482(m, d+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
J:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665051914793123840
	goto m
I:
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a5
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	du = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(du))
	goto m
aa:
	aB = float64(1)
	goto ab
n:
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = be
	Fn685(m, b+928, l1, b+560, b+544)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto g
L:
	if z == 0 {
		goto g
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	cI = Fn2487(m, b+576)
	a = m.M
	if cI == 0 {
		goto g
	}
	goto n
Q:
	cU = Fn2503(m, ap, 72)
	a = m.M
	q = cU
	goto R
T:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = by
	Fn1690(m, b+912, b+416)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto U
r:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = g
	if p != 72 {
		goto ac
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto s
	}
	k = base.I32_trunc_sat_f64_u(g)
ad:
	if 2147483646 < uint32(k) {
		goto t
	}
	if base.F64_ne(g, base.F64_convert_i32_u(k)) != 0 {
		goto t
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(c6) <= uint32(k) {
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(c7) <= uint32(k) {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = *(*int64)(unsafe.Add(a, uint32(l+c8+k<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto ae
	}
	r = 1
	J = base.F64_reinterpret_i64(j)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = r
	bT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	bV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	Fn1696(m, b+736, b+256, b+240)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 2
	bW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	dD = *(*float64)(unsafe.Add(a, uint32(b)+736))
	ay = base.B2i32(bW == 1) & base.F64_eq(dD, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(ay)
	if ay != 1 {
		goto v
	}
	if bw != 72 {
		goto af
	}
	de = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(dz))+12))
	if de == 0 {
		goto ag
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bY
	Fn2612(m, b+832, b+160, 68512, 1111832)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	Fn1682(m, b+928, b+144, b+128, b+112)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	g = base.F64_add(g, float64(1))
	goto k
V:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	c4 = Fn2606(m, b+400, b+384)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 != -1 {
		goto i
	}
	goto r
e:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	dC = *(*float64)(unsafe.Add(a, uint32(b)+928))
	r = bS
	J = dC
	goto u
ac:
	if p&-129 != 67 {
		goto ah
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bN
	Fn1086(m, b+928, b+336, b+320)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto e
s:
	if base.F64_gt(g, float64(0)) != 0 {
		goto ai
	}
	aw = 0
aj:
	k = aw
	goto ad
ai:
	aw = -1
	goto aj
t:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bJ
	Fn1683(m, b+928, b+304, b+288)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto e
d:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(G)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	bF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bF
	Fn1583(m, b+928, b+272, k)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto e
ae:
	if j&4398046511104 == 0 {
		goto ak
	}
	ax = b + 928
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	dB = *(*float64)(unsafe.Add(a, uint32(b)+928))
	B = bE
	aM = dB
al:
	if base.I32_wrap_i64(B) != 0 {
		r = B
		J = aM
		goto u
	}
	goto d
ak:
	B = int64(uint64(j)>>43) & 255
	aM = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto al
ah:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	Fn1683(m, b+928, b+368, b+352)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto e
v:
	g = base.F64_add(g, float64(1))
	goto k
af:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cb
	Fn2612(m, b+816, b+224, 68512, 1468304)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ch
	Fn1682(m, b+928, b+208, b+192, b+176)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto v
ag:
	w = Fn2481(m, c0, 72)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	x = l + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + 16
	az = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b6
	Fn2575(m, w, az, b+96)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(w)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	Fn1136(m, b+928, b+80, b+64)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	g = base.F64_add(g, float64(1))
	goto k
Y:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto Z
}
func Fn339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, Y, Z, bz, bA, aa, bB, bC, bD, bE, ab, o, ac, ad, bF, bG int64
	var bH, bI, bJ, bK, bL, ae, p, af, ag, bM, bN, bO, bP, bQ, y, ah int64
	var bR, bS, bT, ai, aj, bU, bV, bW, bX, q, bY, K, ak, bZ, b0, al int64
	var b1, b2, L, r, am, an, b3, b4, l, b5, b6, ao, b7, b8, ap, b9 int64
	var ca, aq, ar, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, as, cl, cm int64
	var cn, co, cp, cq, cr, at, au, cs, ct, cu, cv, N, cw, cx, av, cy int64
	var cz, cA, cB, cC, cD, cE, z, aw, cF, cG, cH, cI, cJ, ax, cK, cL int64
	var cM, cN, ay, cO, cP, cQ, A, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var az, s, aA, c0, c1, c2, c3, c4, c5 int64
	var c6, b, i, aB, aC, O, B, c7, c8, c9, da, g, db, C, aD, aE int32
	var dc, aF, dd, aG, aH, de, n, t, df, aI, dg, aJ, aK, dh, di, dj int32
	var u, dk, dl, c, aL, P, dm, dn, do, aM, dp, v, dq, dr, d, aN int32
	var Q, ds, dt, du, aO, dv, dw, aP, dx, dy, dz, dA, dB, aQ, R, f int32
	var aR, dC, dD, aS, dE, dF, S, dG, dH, dI, aT, dJ, j, D, dK, aU int32
	var dL, aV, aW, dM, dN, dO, aX, dP, dQ, dR, dS, dT, dU, dV, aY, dW int32
	var dX, aZ, a0, a1, T, E, dY, dZ, d0, d1, w, d2, a2, d3, a3, d4 int32
	var a4, d5, d6, a5, a6, d7, a7, a8, a9, d8, d9, F, ba, ea, bb, bc int32
	var U, G, eb, ec, ed, ee, H, ef, eg, I, bd, be, bf, x, eh, ei int32
	var bg, ej, ek, el, em, en, eo, h, bh, V, ep, eq, er, es, et int32
	var eu, bi, bj, ev, ew, bk, ex, ey, bl, bm, ez, eA, eB, bn, eC, bo float64
	var W, eD, bp, bq, k, eE, br, bs, eF, X, bt, bu, eG, eH, bv, bw float64
	var bx, by, eI, J, eJ, eK, eL float64
	_, _ = en, es
	e = 0
	c6 = m.G0
	b = c6 - 1040
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[15]))))
	O = aB * 12
	B = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16])))
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[17])))
	if uint32(c7) <= uint32(B) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16]))) = B + aC
	c8 = *(*int32)(unsafe.Add(a, _consts[18]))
	c9 = 37
	*(*uint8)(unsafe.Add(a, uint32(c8+int32(uint32(B)>>4)))) = uint8(c9)
	g = B
A:
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(db+g))) = l1
	C = g + 32
	aD = 0
B:
	aE = 0
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = dc + C
	*(*uint8)(unsafe.Add(a, uint32(aF+-16))) = uint8(aE)
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(aF+-24))) = Y
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = dd + C
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(aG+-8))) = Y
	aH = aD + 2
	if 2 != aH {
		C = C + 32
		aD = aH
		goto B
	}
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(de+g)+4)) = 2
	n = i + g
	eu = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = eu
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(Z)
	t = base.I32_wrap_i64(Z)
	if uint32(t) < 3 {
		goto i
	}
	df = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if aI == df {
		goto i
	}
	if uint32(g) < uint32(aI) {
		goto C
	}
	dg = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = int32(uint32(g) >> 5)
	aK = dg + aJ&134217472 + aJ&224
	bz = *(*int64)(unsafe.Add(a, uint32(aK)))
	bA = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(bA^-1) == 0 {
		goto i
	}
C:
	dh = *(*int32)(unsafe.Add(a, _consts[3]))
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(dh+int32(uint32(g)>>9)))) = uint8(di)
i:
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aa+-1) {
		goto D
	}
	bi = *(*float64)(unsafe.Add(a, uint32(l3)))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) == 1 {
		goto q
	}
j:
	if t != 33 {
		goto E
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bL
	v = b + 832
	dq = 0
	dr = m.G0
	d = dr - 48
	m.G0 = d
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	ex = *(*float64)(unsafe.Add(a, uint32(b+656)))
	Q = aN + base.I32_trunc_sat_f64_u(ex)
	ds = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ds == dq {
		goto F
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if dt != 0 {
		goto G
	}
F:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ae
c:
	ag = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ag
	bM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bM
	aO = base.I32_wrap_i64(ag)
	if aO == 33 {
		goto H
	}
	if aO != 6 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665034322607079424
r:
	m.G0 = d + 48
	bP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bQ
	dv = Fn2593(m, b+640, 7560, 8)
	a = m.M
	bm = base.F64_convert_i32_s(dv)
J:
	if base.F64_eq(bm, float64(0)) != 0 {
		goto k
	}
K:
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = i + dw
	ez = *(*float64)(unsafe.Add(a, uint32(aP)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ez
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = y
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bT
	Fn1682(m, b+992, b+624, b+608, b+592)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ai
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1000)))
	if aj == 72 {
		goto L
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bV
	Fn1512(m, b+976, b+576)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bX
	Fn2582(m, b+560)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
L:
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[40]))
	eA = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aQ = base.I32_trunc_sat_f64_u(eA)
	R = i + aQ
	f = dA
b:
	if aj != 72 {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if aR <= f {
		goto l
	}
	if uint32(aR) <= uint32(f) {
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(dC) <= uint32(f) {
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	q = *(*int64)(unsafe.Add(a, uint32(i+dD+f<<3)))
	if q == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(q) {
		goto N
	}
	l = 1
	j = f + 1
	k = base.F64_reinterpret_i64(q)
e:
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = k
	D = base.I32_wrap_i64(l)
	if uint32(D) < 3 {
		goto m
	}
	dK = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	if aU == dK {
		goto m
	}
	if uint32(g) < uint32(aU) {
		goto O
	}
	dL = *(*int32)(unsafe.Add(a, _consts[2]))
	aV = int32(uint32(g) >> 5)
	aW = dL + aV&134217472 + aV&224
	b5 = *(*int64)(unsafe.Add(a, uint32(aW)))
	b6 = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	if b5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(b6^-1) == 0 {
		goto m
	}
O:
	dM = *(*int32)(unsafe.Add(a, _consts[3]))
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(dM+int32(uint32(g)>>9)))) = uint8(dN)
m:
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	aX = i + dO
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ao
	eE = *(*float64)(unsafe.Add(a, uint32(aX)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = eE
	if ao != 6 {
		goto P
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
	Fn1507(m, b+768, b+400)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(ap+-1) {
		goto Q
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto s
	}
t:
	at = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cs
	Fn1682(m, b+1024, b+288, b+272, b+256)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
u:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	X = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = N
	if 1 < uint64(N+-1) {
		goto R
	}
	bt = float64(0)
	if base.F64_gt(X, bt)|base.F64_lt(X, bt) == 1 {
		f = j
		goto b
	}
v:
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bu = *(*float64)(unsafe.Add(a, uint32(l4)))
	if l != 1 {
		goto S
	}
	if av != 1 {
		goto f
	}
	if base.F64_eq(k, bu) != 0 {
		f = j
		goto b
	}
f:
	dX = *(*int32)(unsafe.Add(a, uint32(n)))
	aZ = i + dX
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cC
	eG = *(*float64)(unsafe.Add(a, uint32(aZ)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eG
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cE
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<1)+uint32(_consts[15]))))
	T = a0 * 12
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[16])))
	dY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[17])))
	if uint32(dY) <= uint32(E) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[16]))) = E + a1
	dZ = *(*int32)(unsafe.Add(a, _consts[18]))
	d0 = 37
	*(*uint8)(unsafe.Add(a, uint32(dZ+int32(uint32(E)>>4)))) = uint8(d0)
	w = E
U:
	d2 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d2+w))) = g
	a2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = d3 + w + a2
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a3)+16)) = uint8(a2)
	d4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d4+w)+4)) = 1
	a4 = i + w
	*(*uint8)(unsafe.Add(a, uint32(a4)+16)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(a4)+8)) = k
	d5 = Fn2579(m, dB+5, w)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = i + a5
	eH = *(*float64)(unsafe.Add(a, uint32(a6)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(a5)
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(a6)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	cF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	Fn1689(m, l5, b+192, b+176, b+160, b+144)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ax+-1) {
		goto V
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l5)))
	bw = float64(0)
	a7 = base.F64_gt(bv, bw) | base.F64_lt(bv, bw)
	if a7 != 0 {
		goto w
	}
	if a7 != 0 {
		goto W
	}
	bx = float64(1)
X:
	J = bx
	F = 2
n:
	ba = b + 864
	ea = 2
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[15]))))
	U = bb * 12
	G = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[16])))
	eb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[17])))
	if uint32(eb) <= uint32(G) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[16]))) = G + bc
	ec = *(*int32)(unsafe.Add(a, _consts[18]))
	ed = 7
	*(*uint8)(unsafe.Add(a, uint32(ec+int32(uint32(G)>>4)))) = uint8(ed)
	H = G
Z:
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_convert_i32_u(H)
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	I = eg + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(ea)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(ef)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	bd = H + 16
	be = 2147483647
	if uint32(bd) < uint32(be) {
		goto aa
	}
	bf = be
ab:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bf
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	x = i + base.I32_trunc_sat_f64_u(eJ)
	eh = 6
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(eh)
	*(*uint8)(unsafe.Add(a, uint32(x)+17)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(x)+32)) = J
	*(*float64)(unsafe.Add(a, uint32(x)+24)) = base.F64_convert_i32_u(d5)
	ei = 2
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ei)
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	if bg != 0 {
		goto ac
	}
	ej = Fn2581(m, 67048)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(ej)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	cO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	Fn1456(m, b+1024, b+96, 1052288, b+80)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
ad:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = A
	cR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cY
	Fn2439(m, b+1024, b+64, b+48, b+32, b+16, b)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	f = j
	goto b
z:
	da = Fn2503(m, aC, 37)
	a = m.M
	g = da
	goto A
k:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	m.G0 = b + 1040
	return
q:
	if t != 33 {
		goto ae
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bE
	u = b + 848
	dk = 0
	dl = m.G0
	c = dl - 48
	m.G0 = c
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	ev = *(*float64)(unsafe.Add(a, uint32(b+688)))
	P = aL + base.I32_trunc_sat_f64_u(ev)
	dm = *(*int32)(unsafe.Add(a, uint32(P)))
	if dm == dk {
		goto af
	}
	dn = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if dn != 0 {
		goto ag
	}
af:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab
g:
	ad = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	bF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bF
	aM = base.I32_wrap_i64(ad)
	if aM == 33 {
		goto ah
	}
	if aM != 6 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665034322607079424
x:
	m.G0 = c + 48
	bI = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bJ
	dp = Fn2593(m, b+672, 7576, 6)
	a = m.M
	bk = base.F64_convert_i32_s(dp)
aj:
	if base.F64_ne(bk, float64(0)) != 0 {
		goto K
	}
	goto j
D:
	if aa == 0 {
		goto j
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bC
	dj = Fn2487(m, b+704)
	a = m.M
	if dj == 0 {
		goto j
	}
	goto q
ae:
	bk = base.F64_convert_i32_u(base.B2i32(2 < uint32(t&-5)) & base.B2i32(t&-129 != 67))
	goto aj
ag:
	do = *(*int32)(unsafe.Add(a, uint32(P)+4))
	o = *(*int64)(unsafe.Add(a, uint32(aL+do)))
	if o == 0 {
		ac = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ac
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
		goto g
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
		goto g
	}
	if o&4398046511104 != 0 {
		Fn2482(m, c+32, o)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto g
ai:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665051914793123840
	goto x
ah:
	bG = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bH
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	ew = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ew))
	goto x
E:
	if t == 6 {
		goto ak
	}
	bl = float64(0)
al:
	bm = bl
	goto J
G:
	du = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aN+du)))
	if p == 0 {
		af = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = af
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = af
		goto c
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
		goto c
	}
	if p&4398046511104 != 0 {
		Fn2482(m, d+32, p)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto c
I:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665051914793123840
	goto r
H:
	bN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bO
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	ey = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ey))
	goto r
ak:
	bl = float64(1)
	goto al
a:
	return
l:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if cZ != 0 {
		goto am
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(eK) == 0 {
		goto k
	}
am:
	en = 0
	eo = m.G0
	h = eo - 16
	m.G0 = h
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	eL = *(*float64)(unsafe.Add(a, _consts[43]))
	V = bh + base.I32_trunc_sat_f64_u(eL)
	ep = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(ep) < 5 {
		goto an
	}
	eq = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if 4 < uint32(eq) {
		goto ao
	}
an:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(h))) = az
h:
	es = 0
	c0 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, _consts[44])) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, _consts[43])) = c1
	m.G0 = h + 16
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c3
	Fn983(m, b+1024, b+512)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto k
M:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b2
	Fn1088(m, b+1024, b+544)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	W = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	eD = *(*float64)(unsafe.Add(a, uint32(b)+976))
	S = i + base.I32_trunc_sat_f64_u(eD)
	dG = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(dG) < 3 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(dH) <= 2 {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(S)+4))
	r = *(*int64)(unsafe.Add(a, uint32(i+dI)+16))
	if r == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(r) {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
p:
	an = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(an+-1) {
		goto aq
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+784))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) != 1 {
		l = L
		j = f
		k = W
		goto e
	}
	goto l
y:
	l = al
	j = f + 1
	k = bo
	goto e
d:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aQ)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bZ
	Fn1583(m, b+1024, b+496, f)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	al = b0
	bo = eC
	goto y
N:
	if q&4398046511104 == 0 {
		goto ar
	}
	aS = b + 1024
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	K = bY
	bn = eB
as:
	if base.I32_wrap_i64(K) != 0 {
		al = K
		bo = bn
		goto y
	}
	goto d
ar:
	K = int64(uint64(q)>>43) & 255
	bn = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto as
o:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = am
	goto p
ap:
	if r&4398046511104 != 0 {
		aT = b + 784
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto p
aq:
	if an == 0 {
		l = L
		j = f
		k = W
		goto e
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b4
	dJ = Fn2487(m, b+528)
	a = m.M
	if dJ != 0 {
		goto l
	}
	l = L
	j = f
	k = W
	goto e
P:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ck
	Fn2612(m, b+1024, b+480, 67040, 1466576)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eF
	as = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	cl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	Fn1689(m, b+1024, b+464, b+448, b+432, b+416)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto u
s:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	Fn2612(m, b+912, b+368, 67040, 1074536)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cf
	Fn1689(m, b+1024, b+352, b+336, b+320, b+304)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto u
Q:
	if ap == 0 {
		goto t
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ca
	dP = Fn2487(m, b+384)
	a = m.M
	if dP == 0 {
		goto t
	}
	goto s
R:
	if N == 0 {
		goto v
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cx
	dV = Fn2487(m, b+240)
	a = m.M
	if dV != 0 {
		f = j
		goto b
	}
	goto v
S:
	aY = base.I32_wrap_i64(av)
	if D&-129 != 67 {
		goto at
	}
	if aY&-129 == 67 {
		goto au
	}
at:
	if D != aY {
		goto f
	}
	if base.I32_trunc_sat_f64_u(k) == base.I32_trunc_sat_f64_u(bu) {
		f = j
		goto b
	}
	goto f
au:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cB
	dW = Fn2594(m, b+224, b+208)
	a = m.M
	if dW != 0 {
		f = j
		goto b
	}
	goto f
T:
	d1 = Fn2503(m, a1, 37)
	a = m.M
	w = d1
	goto U
w:
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cN
	Fn2612(m, b+1024, b+112, 6248, 1074608)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	J = eI
	F = d9
	goto n
V:
	a8 = 2
	if base.B2i32(ax == 0) == 0 {
		goto av
	}
	J = float64(1)
	F = a8
	goto n
W:
	bx = float64(0)
	goto X
av:
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cL
	a9 = Fn2487(m, b+128)
	a = m.M
	if a9 != 0 {
		goto w
	}
	if a9 != 0 {
		goto aw
	}
	by = float64(1)
ax:
	J = by
	F = a8
	goto n
aw:
	by = float64(0)
	goto ax
Y:
	ee = Fn2503(m, bc, 7)
	a = m.M
	H = ee
	goto Z
aa:
	bf = bd
	goto ab
ac:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(bg)
	goto ad
ao:
	er = *(*int32)(unsafe.Add(a, uint32(V)+4))
	s = *(*int64)(unsafe.Add(a, uint32(bh+er)+32))
	if s == 0 {
		aA = 0
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = aA
		*(*int64)(unsafe.Add(a, uint32(h))) = aA
		goto h
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(h))) = s
		goto h
	}
	if s&4398046511104 != 0 {
		Fn2482(m, h, s)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto h
}
func Fn389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, w, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, x, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, q, aT, aU, aV int64
	var y, z, aW, aX, A, B, aY, aZ, C, a0, a1, D, E, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, h, F, ba, bb, bc, bd, G, be, bf, bg, bh int64
	var i, bi, bj, bk, bl, bm, H, bn, bo, bp, r, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, I, J, bz, bA, bB, bC, K, L, N, O, P, bD int64
	var Q, R, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, S, bT, bU, bV, T, U, bW, bX, bY, bZ, b0, b1, V int64
	var b2, b, g, d, b3, b4, s, b5, b6, b7, b8, b9, ca, cb, cc, t int32
	var cd, ce, cf, cg, W, ch, X, Y, u, j, ci, cj, ck, cl, k, cm int32
	var cn, l, Z, aa, ab, f, co, cp, ac, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, ad, cE, ae, af, v, n, cF, cG, cH int32
	var cI, o, cJ, cK, p, ag, ah, ai, e, cL, cM, cN, aj, cO, cP, cQ int32
	var cR, cS int32
	var cT, cU, ak, al, am, an, ao, ap, cV, aq, ar, cW, cX, cY, cZ, as float64
	var at, c0, c1, c2 float64
	c = 0
	b2 = m.G0
	b = b2 - 1232
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))))
	cT = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = w
	au = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = au
	Fn2612(m, b+1136, b+832, 72312, 1305224)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
	Fn1689(m, b+1216, b+816, b+800, b+784, b+768)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	cU = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cU
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = base.I64_extend_i32_u(s) & 255
	if 1 < uint32((s+-1)&255) {
		goto k
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto g
	}
b:
	cS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cS == 0 {
		goto l
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
m:
	m.G0 = b + 1232
	return
a:
	return
g:
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(x+-1) {
		goto n
	}
	am = *(*float64)(unsafe.Add(a, uint32(l4)))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto h
	}
	goto b
k:
	if s&255 == 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aE
	b5 = Fn2487(m, b+752)
	a = m.M
	if b5 == 0 {
		goto b
	}
	goto g
h:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aI
	Fn155(m, b+1168, l1, b+720)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aK
	Fn2612(m, b+1152, b+704, 104480, 1305296)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aO
	Fn176(m, b+1088, l1, b+688)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aS
	Fn1680(m, b+1072, b+672, b+656)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = q
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aT
	if 1 < uint64(q+-1) {
		goto o
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto c
	}
	goto b
n:
	if x == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aG
	b6 = Fn2487(m, b+736)
	a = m.M
	if b6 == 0 {
		goto b
	}
	goto h
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	Fn2612(m, b+1216, b+624, 97888, 1305368)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aX
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	t = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = A
	if t < 6 {
		goto d
	}
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cV) == 0) != 0 {
		goto d
	}
	if t|128 == 195 {
		goto d
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = B
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aZ
	C = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	Fn1127(m, b+1216, b+608, b+592)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
p:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = D
	E = 4681496210698141696
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a3
	Fn1168(m, b+1056, b+576, b+560)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a9
	Fn1682(m, b+1216, b+544, b+528, b+512)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h
	if 1 < uint64(h+-1) {
		goto q
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto e
	}
i:
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	ad = b + 1024
	cE = 4
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[15]))))
	v = ae * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	if uint32(cF) <= uint32(n) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16]))) = n + af
	cG = *(*int32)(unsafe.Add(a, _consts[18]))
	cH = 7
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(n)>>4)))) = uint8(cH)
	o = n
s:
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_convert_i32_u(o)
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	p = cK + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(cE)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cJ)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	ag = o + 16
	ah = 2147483647
	if uint32(ag) < uint32(ah) {
		goto t
	}
	ai = ah
u:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ai
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	e = g + base.I32_trunc_sat_f64_u(c2)
	cL = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cL)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bS)
	cM = 1793
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(cM)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = c1
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	cN = 4
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cN)
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	if aj != 0 {
		goto v
	}
	cO = Fn2581(m, 104792)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(cO)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	Fn1456(m, b+1216, b+64, 1067984, b+48)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
w:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = U
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn1687(m, b+1216, b+32, b+16, b)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
o:
	if q == 0 {
		goto c
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aV
	cb = Fn2487(m, b+640)
	a = m.M
	if cb != 0 {
		goto b
	}
	goto c
d:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a1
	goto p
e:
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bc
	cW = *(*float64)(unsafe.Add(a, uint32(d)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cW
	cX = *(*float64)(unsafe.Add(a, uint32(l4)))
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	W = b + 1008
	ch = 3
	X = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[15]))))
	u = X * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	if uint32(ci) <= uint32(j) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16]))) = j + Y
	cj = *(*int32)(unsafe.Add(a, _consts[18]))
	ck = 7
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(j)>>4)))) = uint8(ck)
	k = j
y:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(k)
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	l = cn + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(ch)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(cm)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	Z = k + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto z
	}
	ab = aa
A:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ab
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	f = g + base.I32_trunc_sat_f64_u(cY)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bd)
	co = 49922
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(co)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cX
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4681933816325996544
	cp = 3
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cp)
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	if ac != 0 {
		goto B
	}
	cq = Fn2581(m, 104752)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(cq)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	be = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bg
	Fn1456(m, b+1216, b+480, 1067912, b+464)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
C:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bh
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bm
	Fn1689(m, l4, b+448, b+432, b+416, b+400)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cZ
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bp
	Fn1680(m, l5, b+384, b+368)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bq
	if 1 < uint64(r+-1) {
		goto D
	}
	as = *(*float64)(unsafe.Add(a, uint32(l5)))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto j
	}
f:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	Fn2612(m, b+960, b+304, 69736, 1305440)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	I = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	bz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	Fn1682(m, b+1216, b+288, b+272, b+256)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = L
	c0 = *(*float64)(unsafe.Add(a, uint32(d)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = c0
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = N
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = O
	P = int64(*(*uint8)(unsafe.Add(a, uint32(d)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bD
	Fn1685(m, b+1184, b+240, b+224, b+208)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Q = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	Fn283(m, b+1216, l1, b+192, b+176, b+160)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	Fn2612(m, b+944, b+144, 88264, 1305512)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	Fn2612(m, b+928, b+128, 97288, 1305584)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	Fn1682(m, b+1040, b+112, b+96, b+80)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto i
q:
	if h == 0 {
		goto e
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bb
	cg = Fn2487(m, b+496)
	a = m.M
	if cg != 0 {
		goto i
	}
	goto e
x:
	cl = Fn2503(m, Y, 7)
	a = m.M
	k = cl
	goto y
z:
	ab = Z
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ac)
	goto C
j:
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	Fn517(m, b+976, b+336, b+320)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto f
D:
	if r == 0 {
		goto f
	}
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	cv = Fn2487(m, b+352)
	a = m.M
	if cv == 0 {
		goto f
	}
	goto j
r:
	cI = Fn2503(m, af, 7)
	a = m.M
	o = cI
	goto s
t:
	ai = ag
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aj)
	goto w
l:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto m
}
func Fn599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, v, w, an, ao, ap, aq, x, y, ar, as, z, g, A, B, at int64
	var C, au, D, E, F, G, H, I, J, K, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, h, aH, aI, aJ, aK, aL, aM, L, N, aN int64
	var O, aO, aP, aQ, aR, aS, aT, aU, P, Q, R, S, T, U, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, V, W, a7, a8, a9, ba int64
	var bb, bc, X, Y, bd, be, Z, bf, aa, ab, bg, bh, bi, bj, bk, bl int64
	var ac, ad, bm, bn, bo, bp, k, bq, br, bs, bt, bu, ae, bv, af, bw int64
	var bx, ag, by, bz, ah, bA, bB, ai, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, b, j, bL, bM, n, o, d, bN, bO, bP, aj, bQ, bR, bS, bT int32
	var ak, i, bU, bV, bW, al, bX, bY, bZ, b0, b1, b2, b3, p, b4, b5 int32
	var e, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, q, cn, co, cp, r, s, t int32
	var cq, cr, cs, ct, f, cu, cv, u, am, cw, cx, l, cy, cz, cA float64
	c = 0
	bK = m.G0
	b = bK - 960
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
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 6 {
		goto d
	}
	cq = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cq) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = v
	w = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = w
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	Fn1127(m, b+928, b+592, b+576)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
q:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	y = 4679685864803008512
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	ar = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	Fn1168(m, b+944, b+560, b+544)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = base.I32_trunc_sat_f64_u(cr)
	d = n + o
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bN) < 2 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 < uint32(bO) {
		goto s
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = z
b:
	B = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	at = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = at
	if base.I32_wrap_i64(B) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(o)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = au
	Fn1583(m, b+912, b+528, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
t:
	D = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	Fn1552(m, b+768, b+512)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = G
	H = 4679688063826264064
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	Fn1167(m, b+896, b+496, b+480)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(b)+904))
	K = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if K&4294967167 != 67 {
		goto u
	}
	if J&4294967167 != 67 {
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	Fn2587(m, b+880, b+432, b+416)
	a = m.M
k:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aG
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bT) < 3 {
		am = float64(2)
		goto v
	}
	f = float64(2)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto l
	}
	i = base.I32_trunc_sat_f64_u(f)
x:
	if 2147483646 < uint32(i) {
		goto m
	}
	if base.F64_ne(f, base.F64_convert_i32_u(i)) != 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bU) <= uint32(i) {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bV) <= uint32(i) {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int64)(unsafe.Add(a, uint32(n+bW+i<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	aN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aN
	if base.I32_wrap_i64(N) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(o)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	aO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	Fn1583(m, b+768, b+368, i)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aQ
z:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aS
A:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	Fn1552(m, b+768, b+352)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Q
	R = 4679689163337891840
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	Fn1167(m, b+864, b+336, b+320)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+872))
	U = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if U&4294967167 != 67 {
		goto B
	}
	if T&4294967167 != 67 {
		goto h
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	Fn2587(m, b+848, b+272, b+256)
	a = m.M
n:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a6
	u = base.F64_add(f, float64(1))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(u, base.F64_convert_i32_u(b1)) != 0 {
		f = u
		goto w
	}
	am = u
v:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = am
r:
	if j < 6 {
		goto i
	}
	cw = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cw) == 0) != 0 {
		goto i
	}
	if j|128 == 195 {
		goto i
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	W = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = W
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a7
	Fn1127(m, b+768, b+240, b+224)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ba
C:
	X = 4679690262849519616
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	bd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	Fn1168(m, b+768, b+208, b+192)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	bf = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bf
	p = base.I32_wrap_i64(Z)
	if p < 6 {
		goto j
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cx) == 0) != 0 {
		goto j
	}
	if p|128 == 195 {
		goto j
	}
	aa = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ab
	bg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	Fn1127(m, b+768, b+176, b+160)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bj
D:
	ac = 4679692461872775168
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ad
	bm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	Fn1168(m, b+768, b+144, b+128)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bp
	l = *(*float64)(unsafe.Add(a, uint32(b)+944))
	k = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if k&-129 != 67 {
		goto E
	}
	e = base.I32_trunc_sat_f64_u(l)
	b6 = *(*int32)(unsafe.Add(a, _consts[23]))
	if b6 != e {
		goto F
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = b7
F:
	b8 = *(*int32)(unsafe.Add(a, _consts[25]))
	if b8 != e {
		goto G
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = b9
G:
	ca = *(*int32)(unsafe.Add(a, _consts[27]))
	if ca != e {
		goto H
	}
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = cb
H:
	cc = *(*int32)(unsafe.Add(a, _consts[29]))
	if cc != e {
		goto I
	}
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = cd
I:
	ce = *(*int32)(unsafe.Add(a, _consts[31]))
	if ce != e {
		goto J
	}
	cf = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = cf
J:
	cg = *(*int32)(unsafe.Add(a, _consts[33]))
	if cg != e {
		goto K
	}
	ch = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = ch
K:
	ci = *(*int32)(unsafe.Add(a, _consts[35]))
	if ci != e {
		goto L
	}
	cj = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = cj
L:
	ck = *(*int32)(unsafe.Add(a, _consts[37]))
	if ck != e {
		goto M
	}
	cl = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = cl
M:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
o:
	br = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	Fn1501(m, b+768, b+112, b+96)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ae
	bv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bv
	q = base.I32_wrap_i64(ae)
	if q < 6 {
		goto c
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cz) == 0) != 0 {
		goto c
	}
	if q|128 == 195 {
		goto c
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = af
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	ag = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn1127(m, b+832, b+80, b+64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
N:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ah
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	ai = 4679693561384402944
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn1168(m, b+816, b+48, b+32)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cp == 0 {
		goto O
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	r = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto p
	}
	if s&2147483519 == 67 {
		goto p
	}
	cA = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cA) != 0) != 0 {
		t = r
		goto P
	}
p:
	t = b
P:
	bG = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
Q:
	m.G0 = b + 960
	return
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aq
	goto q
a:
	return
s:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int64)(unsafe.Add(a, uint32(n+bP)+8))
	if g == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = A
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = A
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
		goto b
	}
	if g&4398046511104 != 0 {
		aj = b + 768
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
e:
	az = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	Fn1004(m, b+768, b+464, b+448)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aE
	goto k
u:
	if K != 1 {
		goto e
	}
	if J != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	cs = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_add(cs, ct)
	goto k
l:
	if base.F64_gt(f, float64(0)) != 0 {
		goto R
	}
	ak = 0
S:
	i = ak
	goto x
R:
	ak = -1
	goto S
f:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = L
	goto g
m:
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	Fn1121(m, b+768, b+400, b+384)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aM
	goto A
y:
	if h&4398046511104 != 0 {
		al = b + 768
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
h:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	Fn1004(m, b+768, b+304, b+288)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a4
	goto n
B:
	if U != 1 {
		goto h
	}
	if T != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cu = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(cu, cv)
	goto n
i:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bc
	goto C
j:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bl
	goto D
c:
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bz
	goto N
E:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	if k != 1 {
		goto o
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if bq != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cy = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(l, cy)
	goto c
O:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto Q
}
func Fn694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, aV, b, g, S, r, s, F, T, aW, U, V, G, t, aX, aY int32
	var aZ, a0, u, a1, a2, v, W, X, Y, c, d, a3, a4, a5, a6, Z int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, aa, ab, bi, bj, ac int32
	var H, I, k, ad, bk, bl, ae, bm, af, bn, ag, ah, w, x, ai, J int32
	var bo, aj, bp, bq, ak, K, L, l, al, br, bs, am, bt, an, bu, ao int32
	var ap, e, f, aq, bv, bw, bx, by, y, bz, bA, bB, n, j, bC, i int32
	var ar, as, bD, z, bE, bF, bG, bH, bI, bJ, A, B, bK, bL, bM, o int32
	var p, bN, bO, bP, bQ, bR, bS, at, au, N, av, aw, bT, O, bU, bV int32
	var bW int32
	var h, bX, bY, bZ, q, b0, ax, b1, b2, b3, b4, b5, b6, b7, ay, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, az, cg, ch, ci, cj, ck, cl, cm, cn int64
	var P, aA, co, cp, Q, R, C, aB, aC, cq, cr, aD, aE, cs, ct, cu int64
	var cv, cw, cx, aF, D, cy, cz, cA, cB, cC, aG, cD, cE, aH, aI, cF int64
	var cG, cH, cI, cJ, cK, aJ, aK, aL, cL, aM, cM, cN, cO, cP, cQ, aN int64
	var aO, aP, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, dk, aQ, aR, aS, dl, dm, dn, do, aT, aU, dp, dq, dr, ds float64
	var dt, du, dv float64
	_, _, _, _, _, _, _, _ = bj, bk, bo, bq, br, bF, bH, bI
	E = 0
	aV = m.G0
	b = aV - 1184
	m.G0 = b
	g = b + 1120
	S = -1
	r = E
	s = E
	F = E
q:
	switch S + -1 {
	case 0:
		w = r
		x = s
		ai = F
		goto g
	case 1:
		e = r
		f = s
		aq = F
		goto h
	default:
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h
	di = *(*float64)(unsafe.Add(a, uint32(l5)))
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = s
	T = b + 1096
	aW = 7
	U = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[15]))))
	G = U * 12
	t = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[16])))
	aX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[17])))
	if uint32(aX) <= uint32(t) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[16]))) = t + V
	aY = *(*int32)(unsafe.Add(a, _consts[18]))
	aZ = 7
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(t)>>4)))) = uint8(aZ)
	u = t
s:
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_convert_i32_u(u)
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	v = a2 + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(aW)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(a1)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	W = u + 16
	X = 2147483647
	if uint32(W) < uint32(X) {
		goto t
	}
	Y = X
u:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Y
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1096))
	d = c + base.I32_trunc_sat_f64_u(dj)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bX)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = di
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	a3 = 1793
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(a3)
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1112))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = dk
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(b0)
	a4 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(a4)
	a5 = 1799
	*(*uint16)(unsafe.Add(a, uint32(d)+21)) = uint16(a5)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = q
	a6 = 7
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(a6)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if Z != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = g
	a7 = Fn2581(m, 99968)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(a7)
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = c
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ax
	Fn1456(m, b+992, b+664, 1063880, b+648)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
w:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = c
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b7
	Fn691(m, b+1144, l1, b+632)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	if 1 < uint64(ay+-1) {
		goto x
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1144))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = c
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cf
	Fn2612(m, b+960, b+568, 87824, 1263032)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = az
	aS = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+1080)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = c
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ch
	Fn2612(m, b+944, b+552, 88040, 1263104)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if ci != 1 {
		goto b
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_ne(dl, float64(0)) != 0 {
		goto b
	}
	if base.I32_wrap_i64(az) != 7 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		goto z
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = g
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ck
	Fn2612(m, b+1112, b+536, 88040, 1263176)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	if cl != 1 {
		goto b
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1112))
	if base.F64_ne(dm, float64(0)) != 0 {
		goto b
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = c
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cn
	Fn2612(m, b+928, b+520, 89168, 1263248)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = P
	aA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = P
	if base.I32_wrap_i64(P) != 7 {
		goto A
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1080))
	if base.I32_trunc_sat_f64_u(dn) == 0 {
		goto b
	}
A:
	bh = 0
	aa = *(*int32)(unsafe.Add(a, _consts[55]))
	ab = aa + 1
	*(*int32)(unsafe.Add(a, _consts[55])) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[56]))
	if aa < bi {
		af = ab
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = g
	bj = 0
	ac = *(*int32)(unsafe.Add(a, _consts[55]))
	H = *(*int32)(unsafe.Add(a, _consts[56]))
	if ac <= H {
		ad = H
		goto B
	}
	I = H
C:
	if I != 0 {
		goto D
	}
	k = 8
E:
	if k < ac {
		I = k
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = k
	ad = k
B:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[57]))
	ae = Fn906(m, bl, ad*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[57])) = ae
	if ae != 0 {
		goto F
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 1184
	return
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
l:
	goto H
a:
	bS = int32(m.ExcTag)
	dh = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bS == 0 {
		goto I
	}
	m.ExcPending = 1
J:
	return
m:
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = p
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c2
	Fn367(m, b+1160, l1, b+168, b+152, b+136, b+120)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = p
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	Fn681(m, l4, l1, b+104)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bP != 7 {
		goto K
	}
	dv = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dv) == 0 {
		goto l
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = p
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = da
	Fn696(m, b+704, l1, b+88, b+72, b+56)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = p
	db = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dg
	Fn697(m, b+688, l1, b+40, b+24, b+8)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto G
b:
	o = g
	p = c
	goto m
e:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if bK != 1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = A
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cS
	Fn2499(m, b+184)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = bJ + -2
	A = e
	B = f
	goto e
M:
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = J + -1
	aO = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 1
	A = w
	B = x
	goto e
h:
	if aq != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = f
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cp
	Fn2612(m, b+912, b+504, 89192, 1263320)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = R
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = f
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cr
	Fn1689(m, b+1024, b+488, b+472, b+456, b+440)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aD
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = f
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aD
	Fn1531(m, b+864, b+424, 90408, b+408, 1063952, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = f
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cx
	Fn1531(m, b+848, b+392, 90432, b+376, 1064024, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = base.F64_convert_i32_u(l1)
	y = f + l1
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(y)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = e
	do = *(*float64)(unsafe.Add(a, uint32(y)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+1096)) = do
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cC
	Fn1689(m, b+832, b+360, b+344, b+328, b+312)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(aG+-1) {
		goto N
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto n
	}
	goto c
g:
	J = *(*int32)(unsafe.Add(a, _consts[55]))
	if ai != 0 {
		goto M
	}
	bo = 0
	aj = J + 1
	*(*int32)(unsafe.Add(a, _consts[55])) = aj
	bp = *(*int32)(unsafe.Add(a, _consts[56]))
	if J < bp {
		an = aj
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = w
	bq = 0
	ak = *(*int32)(unsafe.Add(a, _consts[55]))
	K = *(*int32)(unsafe.Add(a, _consts[56]))
	if ak <= K {
		al = K
		goto O
	}
	L = K
P:
	if L != 0 {
		goto Q
	}
	l = 8
R:
	if l < ak {
		L = l
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = l
	al = l
O:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[57]))
	am = Fn906(m, bs, al*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[57])) = am
	if am != 0 {
		goto S
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a0 = Fn2503(m, V, 7)
	a = m.M
	u = a0
	goto s
t:
	Y = W
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(Z)
	goto w
i:
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = c
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cd
	Fn695(m, b+976, l1, b+600, b+584)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto l
x:
	if ay == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = g
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b9
	bb = Fn2487(m, b+616)
	a = m.M
	if bb == 0 {
		goto j
	}
	goto i
k:
	bn = *(*int32)(unsafe.Add(a, _consts[57]))
	ag = bn + af*164 + -164
	ah = b + 684
	if ah == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	w = g
	x = c
	ai = 0
	goto g
F:
	bm = *(*int32)(unsafe.Add(a, _consts[55]))
	af = bm
	goto k
D:
	k = I << 1
	goto E
T:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bu = *(*int32)(unsafe.Add(a, _consts[57]))
	ao = bu + an*164 + -164
	ap = b + 684
	if ap == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	e = w
	f = x
	aq = 0
	goto h
S:
	bt = *(*int32)(unsafe.Add(a, _consts[55]))
	an = bt
	goto o
Q:
	l = L << 1
	goto R
U:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aH
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = f
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cH
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	Fn367(m, b+784, l1, b+280, b+264, b+248, b+232)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aK
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(y)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = e
	dp = *(*float64)(unsafe.Add(a, uint32(y)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	n = b + 216
	j = b + 200
	bC = m.G0
	i = bC - 32
	m.G0 = i
	aM = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if aM != 1 {
		goto V
	}
	cM = *(*int64)(unsafe.Add(a, uint32(j)+8))
	dq = *(*float64)(unsafe.Add(a, uint32(n)))
	dr = *(*float64)(unsafe.Add(a, uint32(j)))
	z = base.B2i32(cM == 1) & base.F64_eq(dq, dr)
f:
	m.G0 = i + 32
	if z == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = f
	Fn415(m, b+736, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
W:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = bG + -2
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
	aN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aN
	du = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 2
	A = e
	B = f
	goto e
N:
	if aG == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = e
	cD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cE
	bA = Fn2487(m, b+296)
	a = m.M
	if bA == 0 {
		goto c
	}
	goto n
V:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = base.I32_wrap_i64(aM)
	if as&-129 != 67 {
		goto X
	}
	if ar&-129 == 67 {
		cN = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = cN
		cO = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = cO
		cP = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(i))) = cP
		cQ = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = cQ
		bD = Fn2594(m, i+16, i)
		a = m.M
		z = bD
		goto f
	}
X:
	if as != ar {
		z = 0
		goto f
	}
	ds = *(*float64)(unsafe.Add(a, uint32(n)))
	dt = *(*float64)(unsafe.Add(a, uint32(j)))
	z = base.B2i32(base.I32_trunc_sat_f64_u(ds) == base.I32_trunc_sat_f64_u(dt))
	goto f
L:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if bM != 2 {
		o = A
		p = B
		goto m
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cU
	goto d
I:
	at = int32(dh)
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, uint32(at+4)))
	N = *(*int32)(unsafe.Add(a, uint32(at)))
	av = b + 684
	aw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aw == 0 {
		goto p
	}
	if av == 0 {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if bT == av {
		goto Y
	}
	O = 0
Z:
	if O != 0 {
		bU = *(*int32)(unsafe.Add(a, uint32(b)+1180))
		bV = *(*int32)(unsafe.Add(a, uint32(b)+1176))
		S = O
		r = bV
		s = bU
		F = au
		goto q
	}
	Fn20(m, N, au)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	O = aw
	goto Z
}
func Fn802(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, aA, b, A, h, i, o, B, C, D, p, l, aB, aC, aD, aE int32
	var g, aF, E, aG, F, aH, aI, aJ, G, H, aK, aL, aM, n, aN, I int32
	var J, K, L, aO, aP, N, q, r, j, O, aQ, aR, P, aS, Q, aT int32
	var R, S, d, e, c, s, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, T, U, t, V, W, bq, u, br, bs, bt int32
	var bu int32
	var f, bv, bw, bx, by, X, Y, bz, bA, bB, bC, bD, bE, v, w, Z int64
	var aa, ab, ac, ad, bF, bG, bH, bI, bJ, bK, bL, bM, x, bN, bO, bP int64
	var ae, af, bQ, bR, bS, bT, bU, bV, bW, bX, ag, bY, bZ, ah, ai, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, cm, cn, aj, ak, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, y, z, cy, cz, al, am, an, ao, ap, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, aq int64
	var ar, as, at, au, av, aw, ax, ay, cK, az float64
	_, _, _, _, _ = aL, aP, aQ, bc, bf
	k = 0
	aA = m.G0
	b = aA - 1072
	m.G0 = b
	A = -1
	h = k
	i = k
	o = k
	B = k
k:
	if A == 1 {
		d = h
		e = i
		c = o
		s = B
		goto d
	}
	f = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = o
	C = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[15]))))
	p = C * 12
	l = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	if uint32(aB) <= uint32(l) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = l + D
	aC = *(*int32)(unsafe.Add(a, _consts[18]))
	aD = 37
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(l)>>4)))) = uint8(aD)
	g = l
m:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aF+g))) = 0
	E = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aG + g + E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(E)
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aH+g)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = g
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	Fn2612(m, b+1040, b+608, 94816, 1288952)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = g
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	Fn2612(m, b+1024, b+592, 95376, 1289024)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if Y != 1 {
		goto n
	}
	if X != 1 {
		goto b
	}
	if base.F64_ne(as, ar) != 0 {
		goto b
	}
e:
	aq = 2
	az = float64(1)
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*float64)(unsafe.Add(a, uint32(l0))) = az
	m.G0 = b + 1072
	return
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	cK = *(*float64)(unsafe.Add(a, uint32(e)))
	aq = cJ
	az = cK
	goto o
a:
	bp = int32(m.ExcTag)
	cI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bp == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
d:
	if s != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bE
	Fn2612(m, b+848, b+544, 94816, 1289096)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = w
	Fn2612(m, b+992, b+528, 82112, 1289168)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if aW == 6 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	aX = *(*int32)(unsafe.Add(a, _consts[40]))
	aY = Fn2579(m, aX+784, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	at = base.F64_convert_i32_u(aY)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = at
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Z
u:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aa
	ab = 4680890929547051008
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ac
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	Fn2439(m, b+792, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bM
	Fn2612(m, b+960, b+432, 89560, 1289240)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = x
	bN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bN
	if 1 < uint64(x+-1) {
		goto v
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+960))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto c
	}
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if a6 != 6 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	bW = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bX
	Fn1507(m, b+760, b+272)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+768))
	if 1 < uint64(ag+-1) {
		goto x
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+760))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto g
	}
h:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	co = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cr
	Fn1682(m, b+728, b+160, b+144, b+128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ct
y:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cv
z:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = bg + -1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cx
	Fn2612(m, b+696, b+112, 94816, 1289528)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn2612(m, b+680, b+96, 82144, 1289600)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cz
	bj = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if bj == 6 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	bk = *(*int32)(unsafe.Add(a, _consts[40]))
	bl = Fn2579(m, bk+784, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ay = base.F64_convert_i32_u(bl)
	*(*float64)(unsafe.Add(a, uint32(b)+696)) = ay
	al = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = al
B:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = am
	an = 4680890929547051008
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = an
	ao = 2
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ao
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	cE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	Fn2439(m, b+632, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if s == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b))) = cH
	Fn2499(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto p
l:
	aE = Fn2503(m, D, 37)
	a = m.M
	g = aE
	goto m
b:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	n = aM + g
	aN = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	J = I + 1
	*(*int32)(unsafe.Add(a, _consts[55])) = J
	K = n + 16
	L = n + 8
	aO = *(*int32)(unsafe.Add(a, _consts[56]))
	if I < aO {
		Q = J
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = g
	aP = 0
	N = *(*int32)(unsafe.Add(a, _consts[55]))
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	if N <= q {
		O = q
		goto C
	}
	r = q
D:
	if r != 0 {
		goto E
	}
	j = 8
F:
	if j < N {
		r = j
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = j
	O = j
C:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[57]))
	P = Fn906(m, aR, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[57])) = P
	if P != 0 {
		goto G
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	G = base.I32_wrap_i64(X)
	H = base.I32_wrap_i64(Y)
	if H&-129 != 67 {
		goto H
	}
	if G&-129 == 67 {
		goto I
	}
H:
	if H != G {
		goto b
	}
	if base.I32_trunc_sat_f64_u(as) == base.I32_trunc_sat_f64_u(ar) {
		goto e
	}
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = g
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bC
	aK = Fn2594(m, b+576, b+560)
	a = m.M
	if aK != 0 {
		goto e
	}
	goto b
i:
	aT = *(*int32)(unsafe.Add(a, _consts[57]))
	R = aT + Q*164 + -164
	S = b + 628
	if S == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	d = K
	e = L
	c = g
	s = 0
	goto d
G:
	aS = *(*int32)(unsafe.Add(a, _consts[55]))
	Q = aS
	goto i
E:
	j = r << 1
	goto F
J:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = bd + -1
	cm = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cn
	goto A
c:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ae
	af = 4681844206128332800
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	Fn1510(m, b+928, b+400, -2136182069)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bR
	Fn2612(m, b+912, b+384, 328, 1289312)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	bS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bT
	Fn2612(m, b+896, b+368, 89560, 1289384)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bV
	goto f
v:
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	bO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	a2 = Fn2487(m, b+416)
	a = m.M
	if a2 != 0 {
		goto f
	}
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	ca = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cb
	Fn2612(m, b+864, b+352, 67040, 1477592)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	cc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cj
	Fn1689(m, b+712, b+336, b+320, b+304, b+288)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cl
	goto z
g:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	Fn2612(m, b+880, b+240, 67040, 1289456)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	Fn1689(m, b+744, b+224, b+208, b+192, b+176)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b9
	goto y
x:
	if ag == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = c
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bZ
	a7 = Fn2487(m, b+256)
	a = m.M
	if a7 == 0 {
		goto h
	}
	goto g
r:
	T = int32(cI)
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(T+4)))
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	V = b + 628
	W = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if W == 0 {
		goto j
	}
	if V == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if bq == V {
		goto K
	}
	u = 0
L:
	if u != 0 {
		br = *(*int32)(unsafe.Add(a, uint32(b)+1068))
		bs = *(*int32)(unsafe.Add(a, uint32(b)+1064))
		bt = *(*int32)(unsafe.Add(a, uint32(b)+1060))
		A = u
		h = bt
		i = bs
		o = br
		B = U
		goto k
	}
	Fn20(m, t, U)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	u = W
	goto L
}
func Fn814(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, G, H, I, J, K, L, N, O, e, f, g, h, P, Q, R int64
	var S, T, U, i, j, V, W, k, l, n, o, p, q, r, s, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, t, ah, ai, u, v, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, w, x, at, au, av, aw, ax, ay int64
	var y, z, az, aA, aB, aC, aD, aE, A, B, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, C int64
	var aV, a, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, d, bn, D int32
	var bo int32
	var bp, bq, E, F, br, bs, bt, bu, bv, bw float64
	c = 0
	aV = m.G0
	a = aV - 976
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = H
	Fn2612(m, a+944, a+608, 94816, 1299824)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = J
	Fn2612(m, a+928, a+592, 98792, 1299896)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = O
	Fn1693(m, a+960, a+576, a+560)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e
	Fn2612(m, a+912, a+544, 103528, 1299968)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = g
	P = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = S
	Fn1682(m, a+912, a+528, a+512, a+496)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = U
	Fn2612(m, a+912, a+480, 103904, 1300040)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = i
	V = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = W
	Fn1693(m, l1, a+464, a+448)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	k = 4679405489337925632
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = l
	Fn1510(m, a+912, a+432, -199021106)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = n
	Fn2612(m, a+896, a+416, 103936, 1300112)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = q
	r = 4679405489337925632
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = p
	Fn1510(m, a+896, a+400, -199021106)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = Y
	Fn2612(m, a+880, a+384, 103952, 1300184)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aa
	bp = *(*float64)(unsafe.Add(b, uint32(a)+880))
	ab = *(*int64)(unsafe.Add(b, uint32(a)+888))
	Fn2612(m, a+864, a+368, 98912, 1300256)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if ab != 1 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+872))
	if ac != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 1
	bq = *(*float64)(unsafe.Add(b, uint32(a)+864))
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_add(bp, bq)
i:
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(t+-1) {
		goto j
	}
	E = *(*float64)(unsafe.Add(b, uint32(l2)))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto c
	}
d:
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = w
	x = 4679405489337925632
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = w
	Fn1510(m, a+816, a+224, -199021106)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = au
	Fn2612(m, a+800, a+208, 103968, 1300472)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aw
	bt = *(*float64)(unsafe.Add(b, uint32(a)+800))
	ax = *(*int64)(unsafe.Add(b, uint32(a)+808))
	Fn2612(m, a+784, a+192, 103984, 1300544)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if ax != 1 {
		goto e
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if ay != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 1
	y = 4679405489337925632
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	bu = *(*float64)(unsafe.Add(b, uint32(a)+784))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_add(bt, bu)
	Fn1510(m, a+752, a+96, -199021106)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aA
	Fn2612(m, a+736, a+80, 104000, 1300616)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = a + 768
f:
	bv = *(*float64)(unsafe.Add(b, uint32(d)))
	aK = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if aK == 1 {
		D = a + 736
		goto k
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aM
	Fn1001(m, a+624, a+64)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	D = a + 624
k:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	bw = *(*float64)(unsafe.Add(b, uint32(D)))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_sub(bv, bw)
g:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a))) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aU
	Fn1689(m, a+640, a+48, a+32, a+16, a)
	b = m.M
	bo = m.ExcPending
	if bo == 0 {
		C = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = C
		*(*int64)(unsafe.Add(b, uint32(l0))) = C
		m.G0 = a + 976
		return
	}
a:
	return
b:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ag
	Fn1501(m, a+848, a+352, a+336)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto i
c:
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = u
	v = 4679405489337925632
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = u
	Fn1510(m, a+816, a+304, -199021106)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ak
	Fn2612(m, a+800, a+288, 103968, 1300328)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = am
	br = *(*float64)(unsafe.Add(b, uint32(a)+800))
	an = *(*int64)(unsafe.Add(b, uint32(a)+808))
	Fn2612(m, a+784, a+272, 98920, 1300400)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if an != 1 {
		goto h
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if ao != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	bs = *(*float64)(unsafe.Add(b, uint32(a)+784))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_add(br, bs)
	goto g
j:
	if t == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ai
	a9 = Fn2487(m, a+320)
	b = m.M
	if a9 == 0 {
		goto d
	}
	goto c
h:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = as
	Fn1501(m, a+832, a+256, a+240)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto g
e:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aE
	Fn1501(m, a+768, a+176, a+160)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	A = 4679405489337925632
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = B
	aF = *(*int64)(unsafe.Add(b, uint32(a)+776))
	Fn1510(m, a+752, a+144, -199021106)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aH
	Fn2612(m, a+736, a+128, 104000, 1300616)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if aF == 1 {
		d = a + 768
		goto f
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aJ
	Fn1001(m, a+640, a+112)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	d = a + 640
	goto f
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, aF, b, e, p, P, s, aG, aH, aI, aJ, aK, aL, t, aM, Q int32
	var aN, aO, aP, aQ, aR, aS, R, y, S, u, z, aT, T, U, A, aU int32
	var aV, i, j, B, aW, aX, aY, V, aZ, a0, a1, a2, a3, a4, C, a5 int32
	var a6, a7, a8, a9, o, ba, d, W, X, bb, D, bc, Y, Z, aa, k int32
	var ab, E, bd, be, bf, ac, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, ad, br, bs, bt, bu, ae, v, af, bv, w, bw, bx, by, bz, bA int32
	var c, bB, bC, ag, bD, bE, bF, bG, f, l, ah, ai, bH, bI, bJ, bK int64
	var bL, bM, aj, bN, bO, bP, bQ, bR, bS, q, ak, bT, bU, bV, bW, n int64
	var bX, F, al, bY, bZ, G, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, am int64
	var cp, cq, cr, cs, ct, x, an, cu, cv, ao, H, cw, cx, cy, g, ap int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, h, cL, cM, aq int64
	var ar, as, cN, cO, cP, cQ, I, cR, cS, cT, cU, cV, at, au, cW, cX int64
	var cY, cZ, c0, c1, av int64
	var c2, c3, aw, ax, c4, c5, c6, ay, c7, r, c8, c9, az, da, J, db float64
	var aA, aB, dc, K, aC, L, aD, dd, de, N, aE float64
	_, _ = aI, aP
	O = 0
	c = 0
	aF = m.G0
	b = aF - 864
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bC
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(b)+840)))
	if ag != 7 {
		t = O
		goto g
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	p = base.I32_trunc_sat_f64_u(c2)
	P = e + p
	s = int32(*(*uint16)(unsafe.Add(a, uint32(P)+6)))
	if s == 0 {
		t = p
		goto g
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bE
	aG = Fn1158(m, b+576)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		t = p
		goto g
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*int32)(unsafe.Add(a, _consts[60]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+s*24)+22)))
	if aL == 0 {
		goto u
	}
	t = p
g:
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bG
	Fn1005(m, b+848, b+560)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Q = base.I32_trunc_sat_f64_u(c3)
	aN = *(*int32)(unsafe.Add(a, uint32(e+Q)))
	R = O
	y = t
	S = Q
	u = 65536
	z = aN
v:
	aT = *(*int32)(unsafe.Add(a, _consts[61]))
	if z == 0 {
		goto w
	}
	T = e + l1
	U = e + y
	A = e + S
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[40]))
	i = R + e + 9
	j = aU
	B = e
	f = 0
x:
	if u != 65536 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(aW) <= uint32(j) {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(aX) <= uint32(j) {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = *(*int64)(unsafe.Add(a, uint32(B+aY)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = l
i:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bI
A:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+6)))
	if u == a1 {
		goto d
	}
	if ag != 7 {
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[61]))
	if a2 == aT {
		goto d
	}
B:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bM
	Fn1523(m, b+688, b+544, b+528)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(aj+-1) {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto d
	}
	h = f
b:
	ad = j + 1
	if z != ad {
		i = i + 12
		j = ad
		B = B + 8
		f = h
		goto x
	}
w:
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cM
	Fn2612(m, b+832, b+128, 92888, 1183904)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if aq == 0 {
		goto j
	}
	if aq != 7 {
		goto D
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(de) == 0 {
		goto j
	}
D:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bs == 0 {
		goto E
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = as
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	Fn1531(m, b+816, b+112, 92872, b+96, 1183976, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
j:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	Fn2612(m, b+848, b+80, 93920, 1184048)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	cR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cR
	ae = e + l1
	N = *(*float64)(unsafe.Add(a, uint32(ae)+1976))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1984)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = base.I64_extend_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = N
	aE = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if I != 1 {
		goto F
	}
	w = base.B2i32(v == 1) & base.F64_eq(aE, N)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_s(w)
	if w == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bw == 0 {
		goto G
	}
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = au
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cW
	Fn1531(m, b+848, b+32, 93920, b+16, 1184120, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cZ
l:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	Fn848(m, b+848, l1, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	m.G0 = b + 864
	return
u:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*int32)(unsafe.Add(a, _consts[60]))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+aR+s*24)+8))
	R = aS + 8
	y = p
	S = 0
	u = s
	z = aO
	goto v
a:
	return
h:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ai
	goto i
y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	if aZ&4 == 0 {
		h = f
		goto b
	}
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ah == 5 {
		h = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ah
	a0 = *(*int32)(unsafe.Add(a, uint32(i+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(a0)
	goto A
z:
	if l&4398046511104 != 0 {
		V = b + 848
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
d:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bQ
	C = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if C == 72 {
		goto H
	}
	if C != 7 {
		goto I
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if y != base.I32_trunc_sat_f64_u(c4) {
		goto c
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+6)))
	if u != a5 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i+-5)))
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if a6 != base.I32_trunc_sat_f64_u(c5) {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+808))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a7 != a8 {
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	if a9&1 != 0 {
		goto c
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bS
	o = b + 768
	ba = m.G0
	d = ba - 48
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = *(*float64)(unsafe.Add(a, uint32(b+448)))
	X = W + base.I32_trunc_sat_f64_u(c6)
	bb = *(*int32)(unsafe.Add(a, uint32(X)+12))
	D = W + bb
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(X)+6)))
	if bc != 0 {
		goto J
	}
	Y = D + j*20
	ay = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+17)))
	if q != 58 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	ak = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(d))) = ak
	Fn2591(m, d+32, d)
	a = m.M
	bT = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(o))) = bU
m:
	m.G0 = d + 48
L:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = co
	Fn2612(m, b+848, b+368, 67016, 1469096)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = db
	am = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	cp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cq
	Fn1682(m, b+848, b+352, b+336, b+320)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	an = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	if 1 < uint64(x+-1) {
		goto M
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto n
	}
o:
	aC = *(*float64)(unsafe.Add(a, uint32(b)+752))
	H = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aC
	if uint64(H+-1) < 2 {
		L = aC
		goto p
	}
	if H == 0 {
		h = f
		goto b
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cx
	bn = Fn2487(m, b+288)
	a = m.M
	if bn != 0 {
		goto q
	}
	h = f
	goto b
C:
	if aj == 0 {
		h = f
		goto b
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bO
	a4 = Fn2487(m, b+512)
	a = m.M
	if a4 == 0 {
		h = f
		goto b
	}
	goto d
e:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ci
	goto L
c:
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ce
	Fn1683(m, b+848, b+432, b+416)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cg
	goto e
I:
	if C&-129 != 67 {
		goto c
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if b4 != 1 {
		goto c
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b8
	Fn1086(m, b+848, b+400, b+384)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ca
	goto e
H:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if bW != 1 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto r
	}
	k = base.I32_trunc_sat_f64_u(r)
N:
	if 2147483646 < uint32(k) {
		goto s
	}
	if base.F64_ne(r, base.F64_convert_i32_u(k)) != 0 {
		goto s
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ab = base.I32_trunc_sat_f64_u(c8)
	E = e + ab
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bd) <= uint32(k) {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(be) <= uint32(k) {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+bf+k<<3)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto O
	}
	G = 1
	J = base.F64_reinterpret_i64(n)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = J
	goto e
J:
	Z = j << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(D+j+Z&-64))))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bV
	c7 = *(*float64)(unsafe.Add(a, uint32(D+Z+j&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(o))) = c7
	goto m
K:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(o))) = ay
	goto m
r:
	if base.F64_gt(r, float64(0)) != 0 {
		goto P
	}
	aa = 0
Q:
	k = aa
	goto N
P:
	aa = -1
	goto Q
s:
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b3
	Fn1683(m, b+752, b+496, b+480)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(ab)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	bY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bY
	Fn1583(m, b+848, b+464, k)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	da = *(*float64)(unsafe.Add(a, uint32(b)+848))
	G = bZ
	J = da
	goto t
O:
	if n&4398046511104 == 0 {
		goto R
	}
	ac = b + 848
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+856))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	F = bX
	az = c9
S:
	if base.I32_wrap_i64(F) != 0 {
		G = F
		J = az
		goto t
	}
	goto f
R:
	F = int64(uint64(n)>>43) & 255
	az = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto S
q:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l1)
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cy
	dd = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dd
	if f == 6 {
		goto T
	}
	bo = Fn2579(m, aV+701, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(bo)
T:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	ap = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	cz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	cH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cK
	Fn846(m, b+848, b+272, l1, b+256, b+240, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	h = 6
	goto b
p:
	aD = float64(0)
	if base.F64_gt(L, aD)|base.F64_lt(L, aD) != 1 {
		h = f
		goto b
	}
	goto q
n:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if base.B2i32(ao == 0) == 0 {
		goto U
	}
	K = float64(0)
V:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = K
	L = K
	goto p
M:
	if x == 0 {
		goto o
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cv
	bm = Fn2487(m, b+304)
	a = m.M
	if bm == 0 {
		goto o
	}
	goto n
U:
	dc = *(*float64)(unsafe.Add(a, uint32(b)+784))
	K = base.F64_convert_i32_u(base.B2i32(ao != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dc) != 0))
	goto V
G:
	Fn2501(m, 42, 67560)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2501(m, 42, 67560)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	af = base.I32_wrap_i64(I)
	if af&-129 != 67 {
		goto W
	}
	if v&127 == 67 {
		cS = *(*int64)(unsafe.Add(a, uint32(b)+840))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
		cT = *(*int64)(unsafe.Add(a, uint32(b)+832))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
		cU = *(*int64)(unsafe.Add(a, uint32(b)+848))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = cU
		cV = *(*int64)(unsafe.Add(a, uint32(b)+856))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
		bv = Fn2594(m, b+64, b+48)
		a = m.M
		w = bv
		goto k
	}
W:
	if af != v {
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = 0
		goto l
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(aE) == base.I32_trunc_sat_f64_u(N))
	goto k
}
func Fn1064(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, y, bE, bF, bG, p, bH, bI, af, bJ, bK, ag, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, aB, bT, aC, bU int64
	var bV, b, ah, aD, C, bW, e, bX, aE, aF, c, h, P, ai, aG, aH int32
	var aI, aJ, aK, aL, D, t, aM, aN, aO, aj, f, bY, aP, aQ, Q, R int32
	var aR, aS, aT, bZ, aU, aV, aW, aX, i, aY, b0, aZ, a0, ak, z, al int32
	var a1, b1, E, a2, a3, b2, F, a4, a5, b3, am, S, a6, a7, an, g int32
	var G, ao, b4, a8, H, a9, ba, bb, ap, I, bc, bd, T, be, l, bf int32
	var U, b5, b6, bg, b7, b8, bh, b9, ca, bi, cb, cc int32
	var cd, A, u, V, j, J, bj, q, v, aq, K, ar, W, L, N, w float64
	var bk, X, as, r, at, n, bl, bm, au, B, av, aw, bn, ax, o, s float64
	var bo, ay, O, bp, az, bq, k, br, bs, bt, Y, Z, aa, ab, ac, ad float64
	var ae, ce, cf, bu, bv, bw, cg, ch, bx, by, bz, bA, aA, bB, x, bC float64
	var ci, bD float64
	d = 0
	bV = m.G0
	b = bV - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	cd = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = base.I32_trunc_sat_f64_u(cd)
	aD = 2147483647
	if uint32(ah) < uint32(aD) {
		goto x
	}
	C = aD
y:
	bW = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = *(*int32)(unsafe.Add(a, uint32(e+ah)))
	A = base.F64_add(base.F64_convert_i32_u(C), base.F64_convert_i32_s(bX))
	if base.F64_gt(A, float64(-2.147483649e+09)) == bW {
		goto p
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto p
	}
	c = base.I32_trunc_sat_f64_s(A)
z:
	h = e + C
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	switch P + -43 {
	case 0, 2:
		goto A
	default:
	}
	J = math.Float64frombits(uint64(0x7ff8000000000000))
	t = C + 4
	if c < t {
		f = t
		q = J
		goto b
	}
	if uint32((P+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if uint32((aM+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if uint32((aN+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if uint32((aO+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aj = -48
	bj = float64(10)
	f = t
	q = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_convert_i32_u(P*10+-480), base.F64_convert_i32_u(aM+aj)), bj), base.F64_convert_i32_u(aN+aj)), bj), base.F64_convert_i32_u(aO+aj))
b:
	if c <= f {
		v = float64(0)
		goto B
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+4)))
	v = base.F64_convert_i32_u(bY)
B:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto q
	}
	Q = base.I32_trunc_sat_f64_s(v)
C:
	switch Q + -45 {
	case 0, 2:
		goto D
	default:
		i = f
		L = float64(0)
		N = float64(1)
	}
r:
	aY = i + 1
	if c <= aY {
		w = float64(0)
		goto E
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+i)+4)))
	w = base.F64_convert_i32_u(b0)
E:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto s
	}
	ak = base.I32_trunc_sat_f64_s(w)
F:
	z = e + i
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	if ak&-33 == 84 {
		goto t
	}
	if base.B2i32(ak == 32)&base.B2i32(uint32((al+-48)&255) < 10) != 0 {
		goto t
	}
	if Q == 47 {
		goto G
	}
	bk = float64(0)
H:
	X = float64(0)
	U = i
	Y = X
	Z = bk
	aa = X
	ab = X
	ac = X
h:
	if base.F64_gt(N, float64(31)) != 0 {
		goto f
	}
	if base.F64_lt(N, float64(1)) != 0 {
		goto f
	}
	if base.F64_gt(L, float64(11)) != 0 {
		goto f
	}
	if base.F64_lt(L, float64(0)) != 0 {
		goto f
	}
	if U == c {
		goto I
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
c:
	m.G0 = b + 368
	return
p:
	if base.F64_lt(A, float64(0)) != 0 {
		goto J
	}
	aE = 2147483647
K:
	if base.F64_ne(A, A) != 0 {
		goto L
	}
	aF = aE
M:
	c = aF
	goto z
x:
	C = ah
	goto y
J:
	aE = -2147483648
	goto K
L:
	aF = 0
	goto M
A:
	u = math.Float64frombits(uint64(0x7ff8000000000000))
	ai = C + 7
	if c < ai {
		j = u
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if uint32((aG+-58)&255) < 246 {
		j = u
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if uint32((aH+-58)&255) < 246 {
		j = u
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if uint32((aI+-58)&255) < 246 {
		j = u
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32((aJ+-58)&255) < 246 {
		j = u
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if uint32((aK+-58)&255) < 246 {
		j = u
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if uint32((aL+-58)&255) < 246 {
		j = u
		goto d
	}
	D = -48
	V = float64(10)
	j = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_convert_i32_u(aG*10+-480), base.F64_convert_i32_u(aH+D)), V), base.F64_convert_i32_u(aI+D)), V), base.F64_convert_i32_u(aJ+D)), V), base.F64_convert_i32_u(aK+D)), V), base.F64_convert_i32_u(aL+D))
d:
	if P != 45 {
		f = ai
		q = j
		goto b
	}
	if base.F64_ne(j, float64(0)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto c
	}
	f = ai
	q = base.F64_neg(j)
	goto b
q:
	if base.F64_lt(v, float64(0)) != 0 {
		goto N
	}
	aP = 2147483647
O:
	if base.F64_ne(v, v) != 0 {
		goto P
	}
	aQ = aP
Q:
	Q = aQ
	goto C
N:
	aP = -2147483648
	goto O
P:
	aQ = 0
	goto Q
D:
	aq = math.Float64frombits(uint64(0x7ff8000000000000))
	R = f + 3
	if c < R {
		K = aq
		goto i
	}
	aR = e + f
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+5))))
	if uint32((aS+-58)&255) < 246 {
		K = aq
		goto i
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aR+6))))
	if uint32((aT+-58)&255) < 246 {
		K = aq
		goto i
	}
	K = base.F64_add(base.F64_add(base.F64_convert_i32_u(aS*10+-480), base.F64_convert_i32_u(aT+-48)), float64(-1))
i:
	if c <= R {
		goto u
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+R)+4)))
	if Q != bZ {
		goto u
	}
	ar = math.Float64frombits(uint64(0x7ff8000000000000))
	aU = f + 6
	if uint32(c) < uint32(aU) {
		W = ar
		goto j
	}
	aV = e + f
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	if uint32((aW+-58)&255) < 246 {
		W = ar
		goto j
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aV+9))))
	if uint32((aX+-58)&255) < 246 {
		W = ar
		goto j
	}
	W = base.F64_add(base.F64_convert_i32_u(aW*10+-480), base.F64_convert_i32_u(aX+-48))
j:
	i = aU
	L = K
	N = W
	goto r
u:
	i = R
	L = K
	N = float64(1)
	goto r
s:
	if base.F64_lt(w, float64(0)) != 0 {
		goto R
	}
	aZ = 2147483647
S:
	if base.F64_ne(w, w) != 0 {
		goto T
	}
	a0 = aZ
U:
	ak = a0
	goto F
R:
	aZ = -2147483648
	goto S
T:
	a0 = 0
	goto U
t:
	as = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < i+3 {
		r = as
		goto k
	}
	if uint32((al+-58)&255) < 246 {
		r = as
		goto k
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+aY)+5)))
	if uint32((a1+-58)&255) < 246 {
		r = as
		goto k
	}
	r = base.F64_add(base.F64_convert_i32_u(al*10+-480), base.F64_convert_i32_u(a1+-48))
k:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+7)))
	if b1 == 58 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
G:
	bk = float64(1)
	goto H
V:
	at = math.Float64frombits(uint64(0x7ff8000000000000))
	E = i + 6
	if c < E {
		n = at
		goto l
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if uint32((a2+-58)&255) < 246 {
		n = at
		goto l
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	if uint32((a3+-58)&255) < 246 {
		n = at
		goto l
	}
	n = base.F64_add(base.F64_convert_i32_u(a2*10+-480), base.F64_convert_i32_u(a3+-48))
l:
	if E < c {
		goto W
	}
	bl = float64(0)
	g = E
	o = bl
	s = bl
g:
	if base.F64_gt(r, float64(24)) != 0 {
		goto m
	}
	if base.F64_gt(n, float64(59)) != 0 {
		goto m
	}
	if base.F64_gt(o, float64(59)) != 0 {
		goto m
	}
	if base.F64_eq(r, float64(24))&base.F64_gt(base.F64_add(base.F64_add(n, o), s), float64(0)) == 0 {
		goto X
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
W:
	bm = float64(0)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+E)+4)))
	if b2&255 != 58 {
		g = E
		o = bm
		s = bm
		goto g
	}
	au = math.Float64frombits(uint64(0x7ff8000000000000))
	F = i + 9
	if uint32(c) < uint32(F) {
		B = au
		goto n
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z+11))))
	if uint32((a4+-58)&255) < 246 {
		B = au
		goto n
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(z+12))))
	if uint32((a5+-58)&255) < 246 {
		B = au
		goto n
	}
	B = base.F64_add(base.F64_convert_i32_u(a4*10+-480), base.F64_convert_i32_u(a5+-48))
n:
	if !(uint32(F) < uint32(c)) {
		g = F
		o = B
		s = float64(0)
		goto g
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+F)+4)))
	if b3&255 != 46 {
		g = F
		o = B
		s = float64(0)
		goto g
	}
	am = i + 10
	if uint32(c) <= uint32(am) {
		goto Y
	}
	S = am
	av = float64(0)
	aw = float64(100)
Z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+S+4))))
	if uint32((a6+-58)&255) < 246 {
		an = S
		ax = av
		goto aa
	}
	bn = base.F64_add(base.F64_mul(base.F64_convert_i32_u(a6+-48), aw), av)
	a7 = S + 1
	if c != a7 {
		S = a7
		av = bn
		aw = base.F64_div(aw, float64(10))
		goto Z
	}
	an = c
	ax = bn
aa:
	if an != am {
		goto ab
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ax
	g = an
	o = B
	s = base.F64_floor(ax)
	goto g
X:
	G = e + g
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	b4 = base.B2i32(c <= g)
	if c <= g {
		goto v
	}
	if ao&-33&255 != 90 {
		goto v
	}
	bf = g + 1
	bt = n
ac:
	U = bf
	Y = r
	Z = float64(0)
	aa = bt
	ab = o
	ac = s
	goto h
v:
	bo = float64(1)
	if b4 != 0 {
		U = g
		Y = r
		Z = bo
		aa = n
		ab = o
		ac = s
		goto h
	}
	a8 = ao & 255
	if base.B2i32(a8 == 43)|base.B2i32(a8 == 45) == 0 {
		U = g
		Y = r
		Z = bo
		aa = n
		ab = o
		ac = s
		goto h
	}
	ay = math.Float64frombits(uint64(0x7ff8000000000000))
	H = g + 3
	if c < H {
		O = ay
		goto o
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	if uint32((a9+-58)&255) < 246 {
		O = ay
		goto o
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G+6))))
	if uint32((ba+-58)&255) < 246 {
		O = ay
		goto o
	}
	O = base.F64_add(base.F64_convert_i32_u(a9*10+-480), base.F64_convert_i32_u(ba+-48))
o:
	bp = float64(0)
	if c <= H {
		l = H
		k = bp
		goto a
	}
	bb = e + H
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+4)))
	if ap != 58 {
		goto ad
	}
	az = math.Float64frombits(uint64(0x7ff8000000000000))
	I = g + 6
	if c < I {
		l = I
		k = az
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if uint32((bc+-58)&255) < 246 {
		l = I
		k = az
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G+9))))
	if uint32((bd+-58)&255) < 246 {
		l = I
		k = az
		goto a
	}
	l = I
	k = base.F64_add(base.F64_convert_i32_u(bc*10+-480), base.F64_convert_i32_u(bd+-48))
a:
	if base.F64_gt(O, float64(23)) != 0 {
		goto ae
	}
	if base.F64_gt(k, float64(59)) == 0 {
		goto af
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
ad:
	if 9 < uint32((ap+-48)&255) {
		l = H
		k = bp
		goto a
	}
	bq = math.Float64frombits(uint64(0x7ff8000000000000))
	T = g + 5
	if c < T {
		l = T
		k = bq
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+5)))
	if uint32((be+-58)&255) < 246 {
		l = T
		k = bq
		goto a
	}
	l = T
	k = base.F64_add(base.F64_convert_i32_u(ap*10+-480), base.F64_convert_i32_u(be+-48))
	goto a
af:
	br = base.F64_add(base.F64_mul(O, float64(60)), k)
	if ao&255 == 43 {
		goto ag
	}
	bs = br
ah:
	bf = l
	bt = base.F64_add(n, bs)
	goto ac
ag:
	bs = base.F64_neg(br)
	goto ah
I:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = N
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	bE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	Fn1060(m, b+352, b+192, b+176, b+160)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	bH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	ad = *(*float64)(unsafe.Add(a, uint32(b)+352))
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	bK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	Fn1628(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+352))
	bg = 1
	if base.I32_wrap_i64(af) != bg {
		bh = bg
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	if af != 1 {
		goto aj
	}
	bu = ad
	bv = ad
ak:
	bw = base.F64_sub(bv, bu)
	bh = base.F64_ne(bw, bw)
ai:
	if base.I32_wrap_i64(ag) != 1 {
		bi = 1
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	if ag != 1 {
		goto am
	}
	bx = ae
	by = ae
an:
	bz = base.F64_sub(by, bx)
	bi = base.F64_ne(bz, bz)
al:
	bA = math.Float64frombits(uint64(0x7ff8000000000000))
	if bi|bh != 0 {
		x = bA
		goto w
	}
	aA = base.F64_add(base.F64_mul(ad, float64(8.64e+07)), ae)
	bB = base.F64_sub(aA, aA)
	if base.F64_ne(bB, bB) != 0 {
		x = bA
		goto w
	}
	x = aA
w:
	if base.F64_eq(Z, float64(0)) != 0 {
		goto ao
	}
	bC = base.F64_sub(x, x)
	if base.F64_eq(bC, bC) != 0 {
		goto ap
	}
	bD = math.Float64frombits(uint64(0x7ff8000000000000))
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bD
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	bT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	Fn1040(m, l0, b)
	a = m.M
	cb = m.ExcPending
	if cb == 0 {
		goto c
	}
e:
	return
aj:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	Fn1001(m, b+352, b+80)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto e
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	ce = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn1001(m, b+336, b+64)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto e
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+336))
	bu = cf
	bv = ce
	goto ak
am:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	Fn1001(m, b+352, b+48)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto e
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	cg = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn1001(m, b+336, b+32)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto e
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+336))
	bx = ch
	by = cg
	goto an
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = x
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	bU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	Fn1040(m, l0, b+16)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto e
	}
	goto c
ap:
	ci = Fn2496(m, x, 0)
	a = m.M
	bD = base.F64_sub(x, ci)
	goto aq
}
func Fn1085(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, ai, aj, bf, bg, bh, j, ak, bi, bj, bk, al, bl, k, am, bm int64
	var bn, bo, bp, bq, an, br, bs, bt, bu, bv, bw, bx, by, l, ao, bz int64
	var bA, bB, bC, bD, ap, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, aq int64
	var bO, bP, bQ, bR, bS, ar, bT, bU, bV, bW, bX, bY, as, bZ, b0, b1 int64
	var b2, b3, b4, b5, at, au, av, aw, b6, b7, b8, b9, ca, n, ax, cb int64
	var cc, cd, ce, cf, ay, cg, ch, ci, cj, ck, az, cl, cm, cn, co, cp int64
	var aA, cq, cr, cs, ct, cu, cv, cw, cx, aB, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, aC, aD, aE, aF, cH, cI int64
	var cJ, b, d, x, y, p, aG, aH, aI, g, aJ, O, cK, aK, e, c int32
	var aL, q, cL, cM, cN, aM, cO, aN, aO, P, z, cP, cQ, cR, cS, A int32
	var cT, aP, B, aQ, cU, aR, r, cV, cW, cX, aS, cY, cZ, aT, s, c0 int32
	var c1, c2, aU, c3, c4, aV, C, c5, c6, aW, D, c7, c8, aX, aY, c9 int32
	var Q, R, aZ, S, a0, da, db, dc, E, a1, a2, dd, a3, F, de, G int32
	var H, a4, v, a5, a6, w, T, df, U, V, dg, a7, I, W, X, t int32
	var J, Y, Z, aa, a8, a9, dh, di, ab, h, ba, u, dj, dk, dl, bb int32
	var dm, dn, do, ac, bc, K, dp, dq, bd, ad, dr, ds, dt int32
	var du, dv, f, dw, dx, ae, af, dy, be, dz, L, dA, N, i, dB, ag float64
	var ah float64
	_ = cU
	o = 0
	cJ = m.G0
	b = cJ - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	du = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = base.I32_trunc_sat_f64_u(du)
	y = *(*int32)(unsafe.Add(a, uint32(d+x)))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = base.I32_wrap_i64(ai)
	if uint32(p+-11) < 2 {
		goto C
	}
	switch p + -67 {
	case 0:
		goto D
	case 1, 2, 3, 4:
		goto E
	case 5:
		goto d
	default:
	}
	if p == 195 {
		goto d
	}
E:
	if 4294967283 < uint32(p+-92) {
		goto d
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	Fn1512(m, b+800, b+48)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn1002(m, b+800, b+32)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn1085(m, l0, b+16, b)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
e:
	m.G0 = b + 816
	return
D:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cG
	Fn1512(m, b+800, b+544)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	Fn1002(m, b+800, b+528)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	Fn1085(m, l0, b+512, b+496)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto e
d:
	dz = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = d + base.I32_trunc_sat_f64_u(dz)
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a1 != -1 {
		I = a1
		goto F
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	a2 = b + 224
	L = float64(0)
	dd = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	dA = *(*float64)(unsafe.Add(a, uint32(a2)))
	F = a3 + base.I32_trunc_sat_f64_u(dA)
	de = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(a3+(de-G)+-4)))
	if H < dd {
		i = L
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if -1 < a4 {
		V = a4
		goto o
	}
	ca = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	v = base.I32_wrap_i64(ca)
	if 83 <= v {
		goto G
	}
	w = 1
f:
	T = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if -1 < T {
		goto H
	}
	if H < G {
		i = L
		goto b
	}
	N = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(w)))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto p
	}
	U = base.I32_trunc_sat_f64_s(N)
I:
	if U < 0 {
		i = L
		goto b
	}
	V = U
o:
	i = base.F64_convert_i32_u(V)
b:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto q
	}
	a7 = base.I32_trunc_sat_f64_s(i)
J:
	I = a7
F:
	W = 0
	X = I + y
	if W < X {
		goto K
	}
	t = W
L:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = J + x
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(Z) <= uint32(t) {
		ab = J
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(aa) <= uint32(t) {
		ab = J
		goto r
	}
	if uint32(Z) < uint32(aa) {
		goto M
	}
	a8 = aa
N:
	a9 = (a8 - t) << 3
	if a9 == 0 {
		goto O
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	base.MemoryFill(m, J+dh+t<<3, int32(0), a9)
O:
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = di
r:
	*(*int32)(unsafe.Add(a, uint32(ab+x))) = t
	if I < 1 {
		goto P
	}
	dB = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = W
Q:
	switch p + -67 {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto R
	case 5:
		goto S
	default:
	}
	if p == 195 {
		goto s
	}
R:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_s(h)
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
	Fn1121(m, b+800, b+144, b+128)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
t:
	ac = h + y
	ah = base.F64_convert_i32_s(ac)
	if -1 < ac {
		K = ac
		goto T
	}
	if base.F64_gt(ah, float64(0)) != 0 {
		goto U
	}
	bc = 0
V:
	K = bc
T:
	if 2147483646 < uint32(K) {
		goto u
	}
	if base.F64_ne(ah, base.F64_convert_i32_u(K)) != 0 {
		goto u
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	Fn2578(m, base.I32_trunc_sat_f64_u(dB), K, b+64)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cx
W:
	bd = h + 1
	if bd < h {
		goto X
	}
	ad = bd
Y:
	if ad < I {
		h = ad
		goto Q
	}
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(X)
	goto e
C:
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	dv = *(*float64)(unsafe.Add(a, uint32(l2)))
	aG = d + base.I32_trunc_sat_f64_u(dv)
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(aI)
	g = d + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 0 {
		a0 = y
		goto Z
	}
	O = d + aI
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = aJ
	e = y
	c = 0
	f = float64(0)
aa:
	bf = *(*int64)(unsafe.Add(a, uint32(d+cK+c<<3)))
	if bf == -1 {
		Q = aK
		R = e
		goto ab
	}
	if ai&4294967295 != 11 {
		goto ac
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bh
	if -1 < c {
		q = c
		goto ad
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto ae
	}
	aL = 0
af:
	q = aL
ad:
	if 2147483646 < uint32(q) {
		goto v
	}
	if base.F64_ne(f, base.F64_convert_i32_u(q)) != 0 {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(cL) <= uint32(q) {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(cM) <= uint32(q) {
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+cN+q<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
h:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bU
ah:
	af = base.F64_convert_i32_s(e)
	dy = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if -1 < e {
		D = e
		goto ai
	}
	if base.F64_gt(af, float64(0)) != 0 {
		goto aj
	}
	aW = 0
ak:
	D = aW
ai:
	if 2147483646 < uint32(D) {
		goto w
	}
	if base.F64_ne(af, base.F64_convert_i32_u(D)) != 0 {
		goto w
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	Fn2578(m, base.I32_trunc_sat_f64_u(dy), D, b+240)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bY
i:
	aX = e + 1
	if aX < e {
		goto al
	}
	aY = aX
am:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = c9
	R = aY
ab:
	aZ = c + 1
	if aZ < c {
		goto an
	}
	S = aZ
ao:
	be = base.F64_convert_i32_s(S)
	if base.F64_lt(be, base.F64_convert_i32_u(Q)) != 0 {
		aK = Q
		e = R
		c = S
		f = be
		goto aa
	}
	a0 = R
Z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(a0)
	goto e
g:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ar
	goto h
ac:
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[15]))))
	P = aN * 12
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[16])))
	cP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[17])))
	if uint32(cP) <= uint32(z) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[16]))) = z + aO
	cQ = *(*int32)(unsafe.Add(a, _consts[18]))
	cR = 72
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(z)>>4)))) = uint8(cR)
	A = z
aq:
	cT = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aP + A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	aQ = A + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, aP+aQ, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(A)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = al
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bl
	cU = base.B2i32(-1 < c)
	if -1 < c {
		r = c
		goto ar
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto as
	}
	aR = 0
at:
	r = aR
ar:
	if 2147483646 < uint32(r) {
		goto x
	}
	if base.F64_ne(f, base.F64_convert_i32_u(r)) != 0 {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(cV) <= uint32(r) {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(cW) <= uint32(r) {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+cX+r<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
k:
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bs
av:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	dw = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn2578(m, base.I32_trunc_sat_f64_u(dw), 0, b+448)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = by
	if -1 < c {
		s = c
		goto aw
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto ax
	}
	aT = 0
ay:
	s = aT
aw:
	if 2147483646 < uint32(s) {
		goto y
	}
	if base.F64_ne(f, base.F64_convert_i32_u(s)) != 0 {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(c0) <= uint32(s) {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(c1) <= uint32(s) {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+c2+s<<3)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
m:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bF
aA:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	dx = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn2578(m, base.I32_trunc_sat_f64_u(dx), 1, b+400)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bJ
	ae = base.F64_convert_i32_s(e)
	if -1 < e {
		C = e
		goto aB
	}
	if base.F64_gt(ae, float64(0)) != 0 {
		goto aC
	}
	aV = 0
aD:
	C = aV
aB:
	if 2147483646 < uint32(C) {
		goto z
	}
	if base.F64_ne(ae, base.F64_convert_i32_u(C)) != 0 {
		goto z
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bL
	Fn2578(m, x, C, b+336)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bN
	goto i
ae:
	aL = -1
	goto af
v:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = f
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	bi = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	Fn1121(m, b+752, b+320, b+304)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto ah
ag:
	if j&4398046511104 != 0 {
		aM = b + 704
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
a:
	return
ap:
	cS = Fn2503(m, aO, 72)
	a = m.M
	A = cS
	goto aq
as:
	aR = -1
	goto at
j:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	goto k
x:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = f
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	bm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	Fn1121(m, b+704, b+480, b+464)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bq
	goto av
au:
	if k&4398046511104 != 0 {
		aS = b + 704
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
ax:
	aT = -1
	goto ay
l:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ap
	goto m
y:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = f
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	Fn1121(m, b+704, b+432, b+416)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bD
	goto aA
az:
	if l&4398046511104 != 0 {
		aU = b + 704
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
aC:
	aV = -1
	goto aD
z:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ae
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bS
	Fn1126(m, b+768, b+384, b+368, b+352)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto i
aj:
	aW = -1
	goto ak
w:
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = af
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b3
	Fn1126(m, b+736, b+288, b+272, b+256)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto i
al:
	aY = 2147483647
	goto am
an:
	S = 2147483647
	goto ao
G:
	if !(85 <= uint32(v)) {
		w = 2
		goto f
	}
	if !(87 <= uint32(v)) {
		w = 4
		goto f
	}
	if v == 90 {
		goto aE
	}
	a5 = 8
aF:
	if v == 89 {
		goto aG
	}
	a6 = a5
aH:
	w = a6
	goto f
aE:
	a5 = 4
	goto aF
aG:
	a6 = 2
	goto aH
p:
	df = Fn2490(m, N)
	a = m.M
	U = df
	goto I
H:
	if T*w+G <= H {
		V = T
		goto o
	}
	i = L
	goto b
q:
	dg = Fn2490(m, i)
	a = m.M
	a7 = dg
	goto J
K:
	t = X
	goto L
M:
	a8 = Z
	goto N
A:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ct
	goto t
c:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cr
	goto A
n:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aA
	goto c
s:
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(h)
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cl
	Fn1086(m, b+800, b+208, b+192)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cp
	goto t
S:
	ag = base.F64_convert_i32_s(h)
	if -1 < h {
		u = h
		goto aI
	}
	if base.F64_gt(ag, float64(0)) != 0 {
		goto aJ
	}
	ba = 0
aK:
	u = ba
aI:
	if 2147483646 < uint32(u) {
		goto B
	}
	if base.F64_ne(ag, base.F64_convert_i32_u(u)) != 0 {
		goto B
	}
	dj = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(dj) <= uint32(u) {
		goto n
	}
	dk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(dk) <= uint32(u) {
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+dl+u<<3)))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	goto c
aJ:
	ba = -1
	goto aK
B:
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ag
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cb
	Fn1121(m, b+800, b+176, b+160)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cf
	goto A
aL:
	if n&4398046511104 != 0 {
		bb = b + 800
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
U:
	bc = -1
	goto V
u:
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ah
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	cB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cy
	Fn1126(m, b+800, b+112, b+96, b+80)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cE
	goto W
X:
	ad = 2147483647
	goto Y
}
func Fn1129(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, D, ct, cu, cv, cw, aI, U, cx, cy, aJ, aK, V, aL, W, aM int64
	var aN, E, aO, aP, aQ, cz, t, cA, cB, aR, X, cC, cD, aS, aT, Y int64
	var aU, Z, aV, aW, F, aX, aY, aZ, cE, cF, cG, a0, aa, cH, cI, a1 int64
	var a2, ab, a3, ac, a4, a5, G, a6, a7, a8, cJ, a9, ba, bb, cK, ad int64
	var bc, bd, be, cL, cM, cN, H, bf, cO, cP, cQ, cR, cS, bg, h, bh int64
	var bi, bj, bk, bl, bm, cT, cU, cV, bn, bo, cW, cX, cY, cZ, k, bp int64
	var c0, bq, br, c1, c2, c3, c4, bs, bt, bu, c5, c6, c7, bv, bw, bx int64
	var c8, c9, da, by, bz, bA, db, dc, dd, u, de, df, dg, dh int64
	var di, b, e, dj, dk, bB, dl, bC, dm, dn, do, l, v, dp, dq, dr int32
	var ae, ds, I, af, n, dt, du, dv, dw, dx, J, dy, dz, dA, dB, dC int32
	var ag, dD, dE, c, bD, ah, bE, dF, K, dG, bF, ai, bG, aj, bH, dH int32
	var dI, bI, bJ, bK, bL, L, ak, bM, dJ, N, dK, dL, dM, dN, dO, bN int32
	var bO, al, am, an, dP, o, w, dQ, dR, dS, ao, dT, O, ap, p, dU int32
	var dV, dW, dX, dY, aq, dZ, d0, d1, d2, bP, P, ar, q, d3, d4, d5 int32
	var d6, d7, r, x, d8, d9, ea, as, eb, Q, at, s, ec, ed, ee, ef int32
	var eg, au, eh, ei, ej, ek, y, bQ, z, el, bR, em, bS, bT, i, bU int32
	var R, en, eo, ep, bV, eq, er, bW, es, et, bX, eu, ev, bY, bZ, av int32
	var S, ew, ex, b0, ey, b1, ez, eA, eB, j, eC, A, b2, b3, b4, eD int32
	var eE, b5, aw, b6, eF, eG, B, b7, b8, b9, ca, eH, cb, eI, eJ, eK int32
	var eL, cc, eM, eN, C, ax, eO, d, cd, eP, ce, ay, eQ, eR, eS, eT int32
	var eU, eV, eW, az, eX, aA, cf, cg, ch, eY, eZ, ci, e0, cj, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, ck, cl, fb, aB, aC, cm, fc, fd int32
	var fe, aD, aE, cn, co, aF, cp, ff, cq, cr, cs, fg int32
	var fh, fi, fj, aG, f, T, fk, fl, fm, fn, fo, aH float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dq, dy, dB, dM, dR, dZ, d2, d9, eh, ek, en, eD, e6, fc
	g = 0
	di = m.G0
	b = di - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(D)
	if e != 7 {
		goto x
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
c:
	m.G0 = b + 656
	return
x:
	if e < 6 {
		goto y
	}
	if e != 72 {
		goto j
	}
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[0]))
	fh = *(*float64)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(dk+base.I32_trunc_sat_f64_u(fh))+12))
	if bB == dj {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(bB)
	goto c
y:
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dh
	goto c
j:
	dl = 0
	bC = *(*int32)(unsafe.Add(a, _consts[64]))
	if bC == dl {
		goto z
	}
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	c = dm
	bD = bC
A:
	ah = *(*int32)(unsafe.Add(a, _consts[65]))
	bE = *(*int32)(unsafe.Add(a, uint32(c+bD)))
	if bE < 1 {
		K = ah
		goto k
	}
	if ah != 0 {
		K = ah
		goto k
	}
	Fn1222(m, b+640)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, _consts[65]))
	K = dF
k:
	if K != 0 {
		goto B
	}
	dG = *(*int32)(unsafe.Add(a, _consts[64]))
	al = dG
l:
	am = *(*int32)(unsafe.Add(a, uint32(c+al)+4))
	if bE < am {
		goto m
	}
	an = am << 5
	if uint32(an) < 8192 {
		goto C
	}
	dP = m.G0
	o = dP - 32
	m.G0 = o
	w = an | 8
n:
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if dQ != 0 {
		goto D
	}
	Fn2505(m)
	a = m.M
	goto n
z:
	dn = 0
	do = m.G0
	l = do - 32
	m.G0 = l
	v = 16384
o:
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	if dp != 0 {
		goto E
	}
	Fn2505(m)
	a = m.M
	goto o
F:
	*(*int32)(unsafe.Add(a, _consts[64])) = J
	dC = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J+ag))) = dC
	dD = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(ag+dD)+4)) = 1023
	dE = *(*int32)(unsafe.Add(a, _consts[64]))
	c = ag
	bD = dE
	goto A
G:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = dz
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	cz = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(cz) >> 20)
	dA = *(*int32)(unsafe.Add(a, _consts[68]))
	dB = Fn2475(m, dA, 16784746, l)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = l + 32
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16]))) = n + I
	du = *(*int32)(unsafe.Add(a, _consts[18]))
	dv = -2
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(n)>>4)))) = uint8(dv)
	if I == 0 {
		J = n
		goto f
	}
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dx+n, dw, I)
	J = n
	goto f
E:
	dq = 0
	cv = *(*int64)(unsafe.Add(a, _consts[69]))
	cw = *(*int64)(unsafe.Add(a, _consts[70]))
	aI = cv + cw
	U = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	cx = *(*int64)(unsafe.Add(a, _consts[72]))
	if cx < 51 {
		W = U
		goto I
	}
	cy = *(*int64)(unsafe.Add(a, _consts[73]))
	aJ = cy << 1
	aK = 134217728
	if aJ < aK {
		goto J
	}
	V = aK
K:
	if U < V {
		goto L
	}
	aL = U
M:
	W = aL
I:
	aM = 134217728
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	if uint64(aN) < uint64(aM) {
		goto N
	}
	E = 0
O:
	aO = 1048576
	if uint64(aO) < uint64(E) {
		goto P
	}
	aP = aO
Q:
	if uint64(E) < uint64(W) {
		goto R
	}
	aQ = W
S:
	if aI < aQ {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[69])) = 0
	Fn2524(m, aI)
	a = m.M
T:
	if uint32(v) < 8193 {
		goto U
	}
	dr = Fn2525(m, v, dn)
	a = m.M
	J = dr
	goto f
J:
	V = aJ
	goto K
L:
	aL = V
	goto M
N:
	E = int64(uint64(aM-aN) >> 2)
	goto O
P:
	aP = E
	goto Q
R:
	aQ = aP
	goto S
U:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[74]))))
	ds = Fn2523(m, ae)
	a = m.M
	if ds == 0 {
		goto G
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[15]))))
	af = ae * 12
	n = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	dt = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[17])))
	if uint32(dt) <= uint32(n) {
		v = I
		goto o
	}
	goto H
B:
	bF = *(*int32)(unsafe.Add(a, _consts[64]))
	fi = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = base.I32_trunc_sat_f64_u(fi)
	bG = 2147483647
	if uint32(ai) < uint32(bG) {
		goto V
	}
	aj = bG
W:
	bH = (int32(uint32(aj)>>16) ^ aj) * 2146121005
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[75]))
	bI = (int32(uint32(bH)>>15) ^ e ^ bH) & (dI + -1)
	bJ = *(*int32)(unsafe.Add(a, uint32(c+K+bI<<2)))
	if bJ == dH {
		al = bF
		goto l
	}
	bK = bI
	bL = bJ
	L = bF
X:
	ak = c + L + bL<<4
	t = *(*int64)(unsafe.Add(a, uint32(ak+-8)))
	if 18444492273895866367 < uint64(t) {
		goto Y
	}
	N = L
	aG = base.F64_reinterpret_i64(t)
p:
	if base.I32_trunc_sat_f64_u(aG) != ai {
		goto q
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ak+4))))
	if e != dK {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	dL = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(dL)
	goto c
V:
	aj = ai
	goto W
Z:
	al = N
	goto l
Y:
	if t&4398046511104 != 0 {
		bM = b + 640
		*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		dJ = *(*int32)(unsafe.Add(a, _consts[64]))
		fj = *(*float64)(unsafe.Add(a, uint32(b)+640))
		N = dJ
		aG = fj
		goto p
	}
	N = L
	aG = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto p
q:
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[65]))
	dO = *(*int32)(unsafe.Add(a, _consts[75]))
	bN = (dO + -1) & (bK + 1)
	bO = *(*int32)(unsafe.Add(a, uint32(c+dN+bN<<2)))
	if bO != 0 {
		bK = bN
		bL = bO
		L = N
		goto X
	}
	goto Z
m:
	f = *(*float64)(unsafe.Add(a, uint32(l1)))
	eA = 7
	eB = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	j = Fn2481(m, eB, eA)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	A = c + j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 281474976972800
	b2 = j + 16
	b3 = 2147483647
	if uint32(b2) < uint32(b3) {
		goto aa
	}
	b4 = b3
ab:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b4
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[64]))
	b5 = c + eE
	aw = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	T = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = T
	eF = *(*int32)(unsafe.Add(a, _consts[64]))
	a9 = D + -1
	if 3 < uint64(a9) {
		goto g
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ac
	}
	ba = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ba) {
		goto ad
	}
	bb = ba
ae:
	ad = bb
r:
	B = c + eF + aw<<4 + 8
	*(*int64)(unsafe.Add(a, uint32(B))) = ad
	if -1 < j {
		b9 = j
		goto af
	}
	if base.F64_lt(T, float64(0)) != 0 {
		goto ag
	}
	b7 = 2147483647
ah:
	if base.F64_ne(T, T) != 0 {
		goto ai
	}
	b8 = b7
aj:
	b9 = b8
af:
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b9
	ca = int32(uint32(e)>>3) & 28
	eH = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[76]))) = int32(int64(eH) | int64(int32(1)<<(uint(e)%32)))
	if e != 6 {
		goto ak
	}
	cb = c + base.I32_trunc_sat_f64_u(f)
	eI = *(*int32)(unsafe.Add(a, uint32(cb)))
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(eI<<1)+uint32(_consts[77]))))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(eJ)
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bc
	bd = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = be
	cL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bc
	cN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cN
	Fn1312(m, b+640, b+240, b+224, b+208, 2)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = 2
	eM = *(*int32)(unsafe.Add(a, uint32(eL<<(uint(cc)%32))+uint32(_consts[78])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(eM)
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	bf = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	cO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cQ
	Fn1312(m, b+640, b+192, b+176, b+160, cc)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cS
	C = b + 640
	ax = b + 144
	eO = m.G0
	d = eO - 48
	m.G0 = d
	cd = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if cd == 6 {
		goto al
	}
	if cd != 33 {
		goto am
	}
	eP = 0
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	fk = *(*float64)(unsafe.Add(a, uint32(ax)))
	ay = ce + base.I32_trunc_sat_f64_u(fk)
	eQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if eQ == eP {
		goto an
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if eR != 0 {
		goto ao
	}
an:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bg
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bg
d:
	bi = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bj
	*(*int64)(unsafe.Add(a, uint32(d))) = bj
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bi
	Fn1221(m, C, d)
	a = m.M
s:
	m.G0 = d + 48
	fm = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(fm, float64(0)) != 0 {
		goto b
	}
	eW = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	az = Fn2481(m, eW, 7)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aA = c + az
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA))) = 281474976776192
	cf = az + 16
	cg = 2147483647
	if uint32(cf) < uint32(cg) {
		goto ap
	}
	ch = cg
aq:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = ch
	bk = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(az)
	bl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bl
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	cT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	cV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	Fn1312(m, b+640, b+128, b+112, b+96, 8)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	bn = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	cW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ
	Fn1312(m, b+640, b+80, b+64, b+48, 10)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
b:
	e6 = base.B2i32(e == 36)
	if e == 36 {
		goto ar
	}
	if e&2147483519 != 67 {
		goto as
	}
ar:
	e7 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(e7)
	by = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bz
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bA
	db = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	dd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = dd
	Fn1312(m, b+640, b+32, b+16, b, 0)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e == 36 {
		goto t
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	fa = e9 | 1
	*(*uint8)(unsafe.Add(a, uint32(A)+4)) = uint8(fa)
as:
	if e != 72 {
		goto t
	}
	ck = 2147483647
	if uint32(j) < uint32(ck) {
		goto at
	}
	cl = ck
au:
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))+12)) = cl
t:
	fb = 0
	aB = *(*int32)(unsafe.Add(a, _consts[65]))
	if aB == fb {
		goto av
	}
	aC = *(*int32)(unsafe.Add(a, _consts[75]))
	if aw<<2+8 <= aC*3 {
		goto aw
	}
av:
	Fn1222(m, b+640)
	a = m.M
ax:
	de = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
	goto c
e:
	bQ = 2147483647
	if uint32(y) < uint32(bQ) {
		goto ay
	}
	z = bQ
az:
	el = 0
	bR = *(*int32)(unsafe.Add(a, _consts[64]))
	em = *(*int32)(unsafe.Add(a, uint32(c+bR)))
	bS = em << 4
	if bS < el {
		b1 = bR
		goto aA
	}
	bT = int32(uint32(bS) >> 2)
	if uint32(bT|1) < 3 {
		av = 0
		goto aB
	}
	i = 0
	bU = bT
aC:
	R = c + z + i
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[64]))
	ep = *(*int32)(unsafe.Add(a, uint32(c+(i+eo))))
	*(*int32)(unsafe.Add(a, uint32(R))) = ep
	bV = 4
	eq = *(*int32)(unsafe.Add(a, _consts[64]))
	er = *(*int32)(unsafe.Add(a, uint32(c+(i+eq)+bV)))
	*(*int32)(unsafe.Add(a, uint32(R+bV))) = er
	bW = 8
	es = *(*int32)(unsafe.Add(a, _consts[64]))
	et = *(*int32)(unsafe.Add(a, uint32(c+(i+es)+bW)))
	*(*int32)(unsafe.Add(a, uint32(R+bW))) = et
	bX = 12
	eu = *(*int32)(unsafe.Add(a, _consts[64]))
	ev = *(*int32)(unsafe.Add(a, uint32(c+(i+eu)+bX)))
	*(*int32)(unsafe.Add(a, uint32(R+bX))) = ev
	bY = i + 16
	bZ = bU + -4
	if bZ != 0 {
		i = bY
		bU = bZ
		goto aC
	}
	av = bY
aB:
	S = 0
aD:
	ew = *(*int32)(unsafe.Add(a, _consts[64]))
	ex = *(*int32)(unsafe.Add(a, uint32(c+av+(S+ew))))
	*(*int32)(unsafe.Add(a, uint32(c+(av+z)+S))) = ex
	b0 = S + 4
	if b0 != 8 {
		S = b0
		goto aD
	}
	ey = *(*int32)(unsafe.Add(a, _consts[64]))
	b1 = ey
aA:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(c+b1))) = ez
	*(*int32)(unsafe.Add(a, _consts[64])) = z
	*(*int32)(unsafe.Add(a, uint32(c+z)+4)) = am << 1
	goto m
C:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an)>>3))+uint32(_consts[79]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bP<<1)+uint32(_consts[15]))))
	ar = bP * 12
	q = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16])))
	d3 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[17])))
	if uint32(d3) <= uint32(q) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16]))) = q + P
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[18]))
	d6 = 254
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(q)>>4)))) = uint8(d6)
	if P == d4 {
		y = q
		goto e
	}
	base.MemoryFill(m, c+q, int32(0), P)
	y = q
	goto e
aF:
	y = aq
	goto e
aG:
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = d0
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	cE = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cE) >> 20)
	d1 = *(*int32)(unsafe.Add(a, _consts[68]))
	d2 = Fn2475(m, d1, 16784746, o)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = o + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[16]))) = p + O
	dV = *(*int32)(unsafe.Add(a, _consts[18]))
	dW = -2
	*(*uint8)(unsafe.Add(a, uint32(dV+int32(uint32(p)>>4)))) = uint8(dW)
	if O == 0 {
		aq = p
		goto h
	}
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dY+p, dX, O)
	aq = p
	goto h
D:
	dR = 0
	cA = *(*int64)(unsafe.Add(a, _consts[69]))
	cB = *(*int64)(unsafe.Add(a, _consts[70]))
	aR = cA + cB
	X = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	cC = *(*int64)(unsafe.Add(a, _consts[72]))
	if cC < 51 {
		Z = X
		goto aI
	}
	cD = *(*int64)(unsafe.Add(a, _consts[73]))
	aS = cD << 1
	aT = 134217728
	if aS < aT {
		goto aJ
	}
	Y = aT
aK:
	if X < Y {
		goto aL
	}
	aU = X
aM:
	Z = aU
aI:
	aV = 134217728
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	if uint64(aW) < uint64(aV) {
		goto aN
	}
	F = 0
aO:
	aX = 1048576
	if uint64(aX) < uint64(F) {
		goto aP
	}
	aY = aX
aQ:
	if uint64(F) < uint64(Z) {
		goto aR
	}
	aZ = Z
aS:
	if aR < aZ {
		goto aT
	}
	*(*int64)(unsafe.Add(a, _consts[69])) = 0
	Fn2524(m, aR)
	a = m.M
aT:
	if uint32(w) < 8193 {
		goto aU
	}
	dS = Fn2525(m, w, 0)
	a = m.M
	aq = dS
	goto h
aJ:
	Y = aS
	goto aK
aL:
	aU = Y
	goto aM
aN:
	F = int64(uint64(aV-aW) >> 2)
	goto aO
aP:
	aY = F
	goto aQ
aR:
	aZ = aY
	goto aS
aU:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[74]))))
	dT = Fn2523(m, ao)
	a = m.M
	if dT == 0 {
		goto aG
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[15]))))
	ap = ao * 12
	p = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[16])))
	dU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[17])))
	if uint32(dU) <= uint32(p) {
		w = O
		goto n
	}
	goto aH
aE:
	d7 = m.G0
	r = d7 - 32
	m.G0 = r
	x = P
u:
	d8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if d8 != 0 {
		goto aV
	}
	Fn2505(m)
	a = m.M
	goto u
aW:
	y = au
	goto e
aX:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = ei
	*(*int32)(unsafe.Add(a, uint32(r))) = x
	cJ = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(cJ) >> 20)
	ej = *(*int32)(unsafe.Add(a, _consts[68]))
	ek = Fn2475(m, ej, 16784746, r)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = r + 32
	goto aW
aY:
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[16]))) = s + Q
	ed = *(*int32)(unsafe.Add(a, _consts[18]))
	ee = -2
	*(*uint8)(unsafe.Add(a, uint32(ed+int32(uint32(s)>>4)))) = uint8(ee)
	if Q == 0 {
		au = s
		goto i
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, eg+s, ef, Q)
	au = s
	goto i
aV:
	d9 = 0
	cF = *(*int64)(unsafe.Add(a, _consts[69]))
	cG = *(*int64)(unsafe.Add(a, _consts[70]))
	a0 = cF + cG
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	cH = *(*int64)(unsafe.Add(a, _consts[72]))
	if cH < 51 {
		ac = aa
		goto aZ
	}
	cI = *(*int64)(unsafe.Add(a, _consts[73]))
	a1 = cI << 1
	a2 = 134217728
	if a1 < a2 {
		goto a0
	}
	ab = a2
a1:
	if aa < ab {
		goto a2
	}
	a3 = aa
a3:
	ac = a3
aZ:
	a4 = 134217728
	a5 = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	if uint64(a5) < uint64(a4) {
		goto a4
	}
	G = 0
a5:
	a6 = 1048576
	if uint64(a6) < uint64(G) {
		goto a6
	}
	a7 = a6
a7:
	if uint64(G) < uint64(ac) {
		goto a8
	}
	a8 = ac
a9:
	if a0 < a8 {
		goto ba
	}
	*(*int64)(unsafe.Add(a, _consts[69])) = 0
	Fn2524(m, a0)
	a = m.M
ba:
	if uint32(x) < 8193 {
		goto bb
	}
	ea = Fn2525(m, x, 0)
	a = m.M
	au = ea
	goto i
a0:
	ab = a1
	goto a1
a2:
	a3 = ab
	goto a3
a4:
	G = int64(uint64(a4-a5) >> 2)
	goto a5
a6:
	a7 = G
	goto a7
a8:
	a8 = a7
	goto a9
bb:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[74]))))
	eb = Fn2523(m, as)
	a = m.M
	if eb == 0 {
		goto aX
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[15]))))
	at = as * 12
	s = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[16])))
	ec = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[17])))
	if uint32(ec) <= uint32(s) {
		x = Q
		goto u
	}
	goto aY
ay:
	z = y
	goto az
a:
	return
aa:
	b4 = b2
	goto ab
g:
	ad = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto r
ac:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bc
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
bc:
	cK = Fn2603(m, f)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	ad = cK
	goto r
ad:
	bb = 9221120237041090560
	goto ae
ag:
	b7 = -2147483648
	goto ah
ai:
	b8 = 0
	goto aj
ak:
	if 8 < uint32(e+-40) {
		goto bd
	}
	k = *(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	if 18444492273895866367 < uint64(k) {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
v:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bp
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c0
	if base.I32_wrap_i64(bp) != 0 {
		goto bf
	}
	fn = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(fn) == 0 {
		goto b
	}
bf:
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bq
	br = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = br
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c4
	Fn1312(m, b+640, b+288, b+272, b+256, 10)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto b
al:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	eT = *(*int32)(unsafe.Add(a, _consts[0]))
	fl = *(*float64)(unsafe.Add(a, uint32(ax)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+base.I32_trunc_sat_f64_u(fl))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+uint32(_consts[13]))))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(int32(uint32(eV)>>4) & 1)
	goto s
am:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	goto s
ao:
	eS = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	h = *(*int64)(unsafe.Add(a, uint32(ce+eS)))
	if h == 0 {
		bh = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bh
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bh
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		Fn2482(m, d+32, h)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
ap:
	ch = cf
	goto aq
bd:
	if e != 9 {
		goto bg
	}
	cj = c + base.I32_trunc_sat_f64_u(f)
	e1 = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(e1)
	bs = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bt
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bu
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c7
	Fn1312(m, b+640, b+336, b+320, b+304, 8)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(cj)+20)) = uint8(e3)
	goto b
be:
	if k&4398046511104 != 0 {
		ci = b + 640
		*(*int64)(unsafe.Add(a, uint32(ci)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ci))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto v
bg:
	if e != 72 {
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(e4)
	bv = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bv
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bw
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bx
	da = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = da
	Fn1312(m, b+640, b+384, b+368, b+352, 8)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto b
at:
	cl = j
	goto au
aw:
	u = *(*int64)(unsafe.Add(a, uint32(B)))
	if 18444492273895866367 < uint64(u) {
		goto bh
	}
	aD = aB
	aE = aC
	aH = base.F64_reinterpret_i64(u)
w:
	cn = base.I32_trunc_sat_f64_u(aH)
	co = 2147483647
	if uint32(cn) < uint32(co) {
		goto bi
	}
	aF = co
bj:
	cp = (int32(uint32(aF)>>16) ^ aF) * 2146121005
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	cq = int32(uint32(cp)>>15) ^ ff ^ cp
bk:
	cr = cq & (aE + -1)
	cs = c + aD + cr<<2
	fg = *(*int32)(unsafe.Add(a, uint32(cs)))
	if fg != 0 {
		cq = cr + 1
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = b6
	goto ax
bh:
	if u&4398046511104 != 0 {
		cm = b + 640
		*(*int64)(unsafe.Add(a, uint32(cm)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		fc = 0
		fd = *(*int32)(unsafe.Add(a, _consts[65]))
		fe = *(*int32)(unsafe.Add(a, _consts[75]))
		fo = *(*float64)(unsafe.Add(a, uint32(b)+640))
		aD = fd
		aE = fe
		aH = fo
		goto w
	}
	aD = aB
	aE = aC
	aH = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto w
bi:
	aF = cn
	goto bj
}
func Fn1471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, az, b, P, c, d, e, f, g, h, v, Q, C, R, aA, aB int32
	var aC, aD, D, S, aE, aF, aG, E, k, F, aH, aI, G, aJ, aK, aL int32
	var T, aM, aN, U, aO, aP, H, V, o, p, l, q, r, s, t, I int32
	var W, aQ, aR, aS, aT, X, aU, aV, Y, Z, aW, aX, aa, J, K, z int32
	var ab, aY, aZ, ac, a0, ad, a1, ae, af, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ag, ah, L, ai, aj, ba, N, bb, bc, bd, be, bf, bg, bh, bi int32
	var i, bj, bk, bl, bm, ak, al, am, A, an, n, ao, ap, bn float64
	var j, bo, bp, aq, ar, as, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var w, x, at, au, av, aw, O, bA, bB, bC, bD, bE, y, ax, bF, bG int64
	var ay, bH, bI, bJ, bK, B, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	_, _, _, _, _ = aV, aX, aY, a3, a5
	u = 0
	az = m.G0
	b = az - 576
	m.G0 = b
	P = -1
	i = float64(0)
	c = u
	d = u
	e = u
	f = u
	g = u
	h = u
	v = u
	Q = u
r:
	if P != 1 {
		goto s
	}
	V = 1
	an = i
	o = c
	p = d
	l = e
	q = f
	r = g
	s = h
	t = v
t:
	I = V
	n = an
	W = Q
i:
	switch I {
	case 0:
		goto u
	default:
	}
	if W != 0 {
		goto v
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bK
	*(*int64)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = t
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = n
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	bN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	Fn2439(m, b+296, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = a4 + -1
	bT = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	I = 0
	n = base.F64_add(n, float64(1))
	goto i
b:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
	m.G0 = b + 576
	return
j:
	goto w
a:
	a9 = int32(m.ExcTag)
	b1 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a9 == 0 {
		goto x
	}
	m.ExcPending = 1
y:
	return
c:
	H = k + E
	V = 0
	an = A
	o = b + 432
	p = b + 400
	l = b + 320
	q = H + 4
	r = H + 8
	s = H
	t = k
	goto t
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = O
	bA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	if 1 < uint64(O+-1) {
		goto z
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+424))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto k
	}
	A = float64(1)
	goto c
f:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	goto d
e:
	au = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	A = float64(0)
	goto c
l:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	goto e
s:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C&-129 == 67 {
		goto m
	}
	if C < 6 {
		goto m
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = 0
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bj) == R) == R {
		goto A
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = v
	Fn2501(m, 42, 40960)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
A:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 6 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = v
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	Fn1466(m, b+472, b+240)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = v
	Fn2501(m, 42, 41000)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
B:
	bk = *(*float64)(unsafe.Add(a, uint32(l3)))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aq
	if D&-129 == 67 {
		goto n
	}
	if D < 6 {
		goto n
	}
	S = 0
	if base.B2i32(D == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bl) == S) == S {
		goto C
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = v
	Fn2501(m, 42, 41048)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
C:
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ar
	as = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = v
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	Fn1139(m, b+520, b+224, b+208, 1083501751)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = v
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	Fn1465(m, b+488, b+192, b+176, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 72
	bm = *(*float64)(unsafe.Add(a, uint32(b)+488))
	E = base.I32_trunc_sat_f64_u(bm)
	*(*float64)(unsafe.Add(a, uint32(b)+456)) = base.F64_convert_i32_u(E)
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	F = k + base.I32_trunc_sat_f64_u(bk)
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if aH != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = k
	bw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	Fn1088(m, b+360, b+160)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	G = k + E
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(aJ) < 3 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(aK) <= 2 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	w = *(*int64)(unsafe.Add(a, uint32(k+aL)+16))
	if w == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(w) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	goto d
D:
	aM = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aM == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	x = *(*int64)(unsafe.Add(a, uint32(k+aN)))
	if x == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(x) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	goto e
E:
	if w&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = c
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = k
		T = b + 344
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto d
F:
	if x&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = c
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = k
		U = b + 328
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = k
	Fn2501(m, 42, 45456)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
z:
	am = float64(1)
	if O == 0 {
		A = am
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = k
	bB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bC
	aO = Fn2487(m, b+144)
	a = m.M
	if aO == 0 {
		A = am
		goto c
	}
	goto k
u:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = t
	bD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	Fn1088(m, b+408, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aR) < 3 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aS) <= 2 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	y = *(*int64)(unsafe.Add(a, uint32(t+aT)+16))
	if y != 0 {
		goto G
	}
o:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
g:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bG
	ay = *(*int64)(unsafe.Add(a, uint32(o)))
	if 1 < uint64(ay+-1) {
		goto H
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+424))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto h
	}
	goto j
G:
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(l))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
		goto g
	}
	if y&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = o
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = t
		X = b + 312
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto g
h:
	aV = 0
	Y = *(*int32)(unsafe.Add(a, _consts[55]))
	Z = Y + 1
	*(*int32)(unsafe.Add(a, _consts[55])) = Z
	aW = *(*int32)(unsafe.Add(a, _consts[56]))
	if Y < aW {
		ad = Z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = t
	aX = 0
	aa = *(*int32)(unsafe.Add(a, _consts[55]))
	J = *(*int32)(unsafe.Add(a, _consts[56]))
	if aa <= J {
		ab = J
		goto I
	}
	K = J
J:
	if K != 0 {
		goto K
	}
	z = 8
L:
	if z < aa {
		K = z
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = z
	ab = z
I:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[57]))
	ac = Fn906(m, aZ, ab*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[57])) = ac
	if ac != 0 {
		goto M
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if ay == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = t
	bH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b))) = bI
	aU = Fn2487(m, b)
	a = m.M
	if aU != 0 {
		goto j
	}
	goto h
p:
	a1 = *(*int32)(unsafe.Add(a, _consts[57]))
	ae = a1 + ad*164 + -164
	af = b + 260
	if af == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	I = 1
	W = 0
	goto i
M:
	a0 = *(*int32)(unsafe.Add(a, _consts[55]))
	ad = a0
	goto p
K:
	z = K << 1
	goto L
N:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = a6 + -1
	bV = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = t
	bX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bY
	Fn1469(m, b+264, b+128)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = t
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	Fn2499(m, b+112)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
x:
	ag = int32(b1)
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	L = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = b + 260
	aj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if aj == 0 {
		goto q
	}
	if ai == 0 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	if ba == ai {
		goto O
	}
	N = 0
P:
	if N != 0 {
		bb = *(*int32)(unsafe.Add(a, uint32(b)+572))
		bc = *(*int32)(unsafe.Add(a, uint32(b)+568))
		bd = *(*int32)(unsafe.Add(a, uint32(b)+564))
		be = *(*int32)(unsafe.Add(a, uint32(b)+560))
		bf = *(*int32)(unsafe.Add(a, uint32(b)+556))
		bg = *(*int32)(unsafe.Add(a, uint32(b)+552))
		bh = *(*int32)(unsafe.Add(a, uint32(b)+548))
		bn = *(*float64)(unsafe.Add(a, uint32(b)+536))
		P = N
		i = bn
		c = bh
		d = bg
		e = bf
		f = be
		g = bd
		h = bc
		v = bb
		Q = ah
		goto r
	}
	Fn20(m, L, ah)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	N = aj
	goto P
}
func Fn1519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, cm, b, aA, cn, co, cp, aB, D, V, aC, n, E, W, aD, aE int32
	var aF, aG, X, aH, Y, u, aI, aJ, aK, aL, F, Z, v, aM, aN, aO int32
	var aa, ab, aP, aQ, aR, aS, aT, cq, ac, G, aU, aV, cr, aW, H, ad int32
	var cs, aX, ae, aY, aZ, w, a0, a1, i, c, e, o, I, ct, af, x int32
	var a2, a3, a4, a5, J, a6, cu, cv, a7, a8, y, ag, cw, a9, cx, ba int32
	var bb, cy, bc, K, cz, ah, ai, L, bd, be, cA, N, aj, O, cB, bf int32
	var z, bg, bh, cC, bi, bj, cD, bk, ak, cE, cF, bl, al, bm, bn, A int32
	var bo, cG, cH, am, an, ao, cI, bp, cJ, p, cK, bq, br, bs, cL, cM int32
	var cN, P, ap, cO, cP, bt, bu, bv, bw, bx, by, Q, cQ, aq, ar, cR int32
	var bz, bA, cS, R, bB, cT, bC, bD, cU, bE, d, bF, bG, S, bH, bI int32
	var T, bJ, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, f, c5, B, q int32
	var bK, c6, j, bL, as, bM, bN, bO, c7, c8, c9, da, db, dc, dd, de int32
	var df, g, k, r, dg, dh, di, bP, dj, bQ, bR, bS, bT, dk, dl, bU int32
	var dm, dn, do, bV, bW, bX, bY, bZ, dp, dq, dr, b0, b1, ds, b2, b3 int32
	var dt, du, dv, b4, dw, dx, at, dy, dz, dA, au, dB, dC, b5, dD, dE int32
	var dF, dG, dH, b6, b7, dI, b8, b9, dJ, dK, dL, ca, dM, dN, av, dO int32
	var dP, dQ, aw, dR, dS, cb, dT, dU, dV, dW, dX int32
	var cc, dY, dZ, d0, d1, d2, d3, ax, d4, ay, l, cd, d5, d6, d7, d8 int64
	var ce, cf, d9, ea, cg, eb, ec, ed, ch, ee, ef, ci, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, et, cj int64
	var eu, h, az, ev, C, s, ew, ex, ck, cl, ey, U float64
	_, _, _ = c4, dd, dh
	t = l5
	cm = m.G0
	b = cm - 320
	m.G0 = b
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aA = base.I32_wrap_i64(cc)
	if aA == 7 {
		ay = cc
		goto u
	}
	if aA != 36 {
		goto v
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d1
	Fn1517(m, b+256, b+240, b+224)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if co != 0 {
		goto j
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(eu) != 0 {
		goto j
	}
v:
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d3
	Fn1129(m, b+304, b+208)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ax
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l1))) = d4
	if base.I32_wrap_i64(ax) != 7 {
		goto b
	}
	ay = ax
u:
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = 0
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = base.I32_wrap_i64(l)
	if D == 5 {
		i = aB
		goto k
	}
	V = base.I32_trunc_sat_f64_u(h)
	aC = 2147483647
	if uint32(V) < uint32(aC) {
		goto w
	}
	n = aC
x:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(E+V)))
	if D != 67 {
		goto y
	}
	aD = 1
	aE = W << (uint(aD) % 32)
	if aD <= aE {
		goto z
	}
	w = 374761393
h:
	a0 = (int32(uint32(w)>>15) ^ w) * -2048144777
	a1 = (int32(uint32(a0)>>13) ^ a0) * -1028477379
	i = int32(uint32(a1)>>16) ^ a1
k:
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(az)
	if c == 0 {
		d = aB
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	o = e + c
	I = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if I != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = az
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	af = ct * 20
	x = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a2 = af + x
	if D != 5 {
		goto B
	}
	if af < 1 {
		goto f
	}
	a3 = base.I32_trunc_sat_f64_u(h)
	a4 = 2147483647
	if uint32(a3) < uint32(a4) {
		goto C
	}
	a5 = a4
D:
	J = x
E:
	a6 = e + J
	cu = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if cu != a5 {
		goto F
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a6+18))))
	if cv&255 == 5 {
		p = J
		goto e
	}
F:
	a7 = J + 20
	if a7 < a2 {
		J = a7
		goto E
	}
f:
	d = 0
a:
	ew = *(*float64)(unsafe.Add(a, uint32(l4)))
	bF = base.I32_trunc_sat_f64_u(ew)
	bG = 2147483647
	if uint32(bF) < uint32(bG) {
		goto G
	}
	S = bG
H:
	ex = *(*float64)(unsafe.Add(a, uint32(l3)))
	bH = base.I32_trunc_sat_f64_u(ex)
	bI = 2147483647
	if uint32(bH) < uint32(bI) {
		goto I
	}
	T = bI
J:
	if d != 0 {
		goto K
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ed
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	bJ = base.I32_wrap_i64(ch)
	if bJ == 7 {
		goto l
	}
	if bJ != 33 {
		goto L
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	Fn1245(m, b+304, b+64)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto c
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(ci+-1) {
		goto M
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+304))
	cl = float64(0)
	U = base.F64_convert_i32_u(base.F64_gt(ck, cl) | base.F64_lt(ck, cl) ^ 1)
i:
	if base.F64_ne(U, float64(0)) != 0 {
		goto N
	}
O:
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = en
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = Fn1514(m, b+16, b, i, t)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto c
	}
	g = c1
	k = c2
m:
	r = g + c
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if dg&16 == 0 {
		goto P
	}
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = di + 1
P:
	bP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if dj != 0 {
		goto Q
	}
	bQ = g + k*20 + bP
	*(*int32)(unsafe.Add(a, uint32(bQ+12))) = S
	*(*int32)(unsafe.Add(a, uint32(bQ+8))) = T
R:
	dm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bV = g + dm
	bW = 20
S:
	bX = *(*int32)(unsafe.Add(a, uint32(bV+bW*k)))
	bY = 3
	bZ = int32(uint32(bX)>>(uint(bY)%32)) & 252
	dp = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[81]))) = int32(int64(int32(1)<<(uint(bX)%32)) | int64(dp))
	dq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(dq) < uint32(bY) {
		goto d
	}
	if c == 0 {
		goto d
	}
	dr = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b0 == dr {
		goto d
	}
	b1 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(b0) {
		goto T
	}
	ds = *(*int32)(unsafe.Add(a, _consts[2]))
	b2 = int32(uint32(c) >> 5)
	b3 = ds + b2&134217472 + b2&224
	eq = *(*int64)(unsafe.Add(a, uint32(b3)))
	er = *(*int64)(unsafe.Add(a, uint32(b3)+16))
	if eq&(int64(1)<<(uint(base.I64_extend_i32_u(b1))%64))&(er^-1) == 0 {
		goto U
	}
T:
	dt = *(*int32)(unsafe.Add(a, _consts[3]))
	du = 1
	*(*uint8)(unsafe.Add(a, uint32(dt+int32(uint32(c)>>9)))) = uint8(du)
U:
	dv = *(*int32)(unsafe.Add(a, _consts[18]))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(dv+b1))))
	if b4 == 7 {
		goto d
	}
	if b4 == 246 {
		goto d
	}
	dw = 7
	dx = *(*int32)(unsafe.Add(a, _consts[82]))
	at = int32(uint32(c) >> 13)
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx+at))))
	switch dy + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
d:
	dG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(dG) < 3 {
		goto b
	}
	if c == 0 {
		goto b
	}
	dH = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b6 == dH {
		goto b
	}
	b7 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(b6) {
		goto X
	}
	dI = *(*int32)(unsafe.Add(a, _consts[2]))
	b8 = int32(uint32(c) >> 5)
	b9 = dI + b8&134217472 + b8&224
	es = *(*int64)(unsafe.Add(a, uint32(b9)))
	et = *(*int64)(unsafe.Add(a, uint32(b9)+16))
	if es&(int64(1)<<(uint(base.I64_extend_i32_u(b7))%64))&(et^-1) == 0 {
		goto Y
	}
X:
	dJ = *(*int32)(unsafe.Add(a, _consts[3]))
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(dJ+int32(uint32(c)>>9)))) = uint8(dK)
Y:
	dL = *(*int32)(unsafe.Add(a, _consts[18]))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(dL+b7))))
	if ca == 7 {
		goto b
	}
	if ca == 246 {
		goto b
	}
	dM = 7
	dN = *(*int32)(unsafe.Add(a, _consts[82]))
	av = int32(uint32(c) >> 13)
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+av))))
	switch dO + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
b:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
	m.G0 = b + 320
	return
g:
	Fn2501(m, 42, 6840)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2501(m, 42, 6872)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ac = W + n
	if W < 4 {
		H = n
		ad = 374761393
		goto ab
	}
	G = n
	aU = 374761393
ac:
	aV = G + 4
	cr = *(*int32)(unsafe.Add(a, uint32(E+4+G)))
	aW = base.I32_rotl(cr*-1028477379+aU, int32(17)) * 668265263
	if G+8 <= ac {
		G = aV
		aU = aW
		goto ac
	}
	H = aV
	ad = aW
ab:
	if ac == H {
		ae = ad
		goto ad
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E+H)+4))
	aX = -1
	ae = base.I32_rotl(cs&int32(int64(aX<<(uint((ac-H)<<3)%32))^int64(aX))*-1028477379+ad, int32(17)) * 668265263
ad:
	aY = (int32(uint32(ae)>>15) ^ ae) * -2048144777
	aZ = (int32(uint32(aY)>>13) ^ aY) * -1028477379
	i = int32(uint32(aZ)>>16) ^ aZ
	goto k
j:
	Fn2501(m, 42, 6840)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
w:
	n = V
	goto x
z:
	aF = aE + n
	aG = 0
	X = aG
	aH = aG
	Y = 374761393
	u = n + 2
ae:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(E+u+2))))
	aJ = int32(int64(aI&255<<(uint(X)%32)) | int64(aH))
	aK = X + 8
	if aK != 32 {
		F = aK
		Z = aJ
		v = Y
		goto af
	}
	aL = 0
	F = aL
	Z = aL
	v = base.I32_rotl(aJ*-1028477379+Y, int32(17)) * 668265263
af:
	aM = int32(uint32(aI) >> 8)
	if aM == 0 {
		aa = F
		ab = Z
		goto ag
	}
	aN = int32(int64(aM<<(uint(F)%32)) | int64(Z))
	aO = F + 8
	if aO == 32 {
		goto ah
	}
	aa = aO
	ab = aN
ag:
	if aF <= u {
		goto ai
	}
	aR = aa
	aS = ab
	aT = v
aj:
	X = aR
	aH = aS
	Y = aT
	u = u + 2
	goto ae
ai:
	if aa == 0 {
		w = v
		goto h
	}
	w = base.I32_rotl(ab*-1028477379+v, int32(17)) * 668265263
	goto h
ah:
	aP = base.I32_rotl(aN*-1028477379+v, int32(17)) * 668265263
	aQ = 0
	if u < aF {
		aR = aQ
		aS = aQ
		aT = aP
		goto aj
	}
	w = aP
	goto h
A:
	if D != 5 {
		goto ak
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if bs != 0 {
		goto al
	}
	d = 0
	goto a
e:
	if p != 0 {
		goto am
	}
	d = 0
	goto a
B:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if a8&8 != 0 {
		goto an
	}
	if af < 1 {
		goto f
	}
	y = x
ao:
	ag = e + y
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cw != i {
		goto ap
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if a9 == base.I32_trunc_sat_f64_u(h) {
		p = y
		goto e
	}
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(ag+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(a9)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cd
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d6
	cx = Fn2594(m, b+112, b+96)
	a = m.M
	if cx != 0 {
		p = y
		goto e
	}
ap:
	ba = y + 20
	if ba < a2 {
		y = ba
		goto ao
	}
	goto f
C:
	a5 = a3
	goto D
an:
	if a8&32 == 0 {
		goto aq
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d8
	bb = b + 304
	cy = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	ev = *(*float64)(unsafe.Add(a, uint32(b+160)))
	K = bc + base.I32_trunc_sat_f64_u(ev)
	cz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ah = bc + cz
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+19)))
	L = ai & 31
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	be = int32(1) << (uint(ai) % 32)
	if be < 16 {
		N = cy
		goto n
	}
	if 15 < uint32(L) {
		goto ar
	}
	C = base.F64_convert_i32_u(int32(5) << (uint(L) % 32))
as:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto o
	}
	N = base.I32_trunc_sat_f64_s(C)
n:
	aj = int32(int64(ah) + int64(int32(20)<<(uint(ai)%32)))
	if N == 0 {
		goto at
	}
	base.MemoryFill(m, aj, int32(0), N)
at:
	if bd < 1 {
		goto au
	}
	O = 0
av:
	cB = *(*int32)(unsafe.Add(a, uint32(ah+O*20)))
	bf = cB
aw:
	z = bf & int32(int64(int32(2)<<(uint(L)%32))+int64(int32(-1)))
	if be < 32769 {
		goto ax
	}
	bg = 2
	bh = aj + int32(uint32(z)>>(uint(bg)%32))*20 + z<<(uint(bg)%32)&12
	cC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cC != 0 {
		goto p
	}
	bi = O + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	ak = bi
ay:
	if ak != bd {
		O = ak
		goto av
	}
au:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(bb))) = ce
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = ce
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	cF = cE & 223
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(cF)
aq:
	bl = e + x
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+19)))
	bm = int32(int64(bl) + int64(int32(20)<<(uint(al)%32)))
	bn = i
az:
	A = bn & int32(int64(int32(2)<<(uint(al)%32))+int64(int32(-1)))
	if int32(1)<<(uint(al)%32) < 32769 {
		goto aA
	}
	bo = 2
	cG = *(*int32)(unsafe.Add(a, uint32(bm+int32(uint32(A)>>(uint(bo)%32))*20+A<<(uint(bo)%32)&12)))
	am = cG
aB:
	if am == 0 {
		goto f
	}
	an = x + -20 + am*20
	ao = e + an
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cI != i {
		goto aC
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bp == base.I32_trunc_sat_f64_u(h) {
		p = an
		goto e
	}
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(bp)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cf
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ea
	cJ = Fn2594(m, b+144, b+128)
	a = m.M
	if cJ != 0 {
		p = an
		goto e
	}
aC:
	bn = A + 1
	goto az
o:
	cA = Fn2490(m, C)
	a = m.M
	N = cA
	goto n
ar:
	C = base.F64_convert_i32_s(int32(10) << (uint(L) % 32))
	goto as
aD:
	bk = O + 1
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(bk)
	ak = bk
	goto ay
p:
	bf = z + 1
	goto aw
ax:
	bj = aj + z>>3*20 + z<<1&14
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if cD == 0 {
		goto aD
	}
	goto p
aA:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bm+A>>3*20+A<<1&14))))
	am = cH
	goto aB
am:
	cK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	s = base.F64_add(base.F64_div(base.F64_convert_i32_s(p-cK), float64(20)), float64(1))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto aE
	}
	if base.F64_lt(s, float64(2.147483648e+09)) != 0 {
		d = base.I32_trunc_sat_f64_s(s)
		goto a
	}
aE:
	if base.F64_lt(s, float64(0)) != 0 {
		goto aF
	}
	bq = 2147483647
aG:
	if base.F64_ne(s, s) != 0 {
		goto aH
	}
	br = bq
aI:
	d = br
	goto a
aF:
	bq = -2147483648
	goto aG
aH:
	br = 0
	goto aI
aJ:
	d = ap + 1
	goto a
ak:
	if I != 1 {
		goto aK
	}
	d = 0
	goto a
al:
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[60]))
	cN = *(*int32)(unsafe.Add(a, uint32(e+cM+I*24)+8))
	P = cN + e + 17
	ap = cL
aL:
	cO = *(*int32)(unsafe.Add(a, uint32(P+-5)))
	if cO != base.I32_trunc_sat_f64_u(h) {
		goto aM
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cP&255 == 5 {
		goto aJ
	}
aM:
	bt = ap + 1
	if bs != bt {
		P = P + 12
		ap = bt
		goto aL
	}
	d = 0
	goto a
aK:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[60]))
	bw = I * 24
	bx = bv + bw
	by = e + bx
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(by)+6)))
	if 11 < uint32(Q) {
		goto aN
	}
	if Q == 0 {
		d = bu
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(by)+8))
	aq = e + cQ + 8
	ar = 0
aO:
	cR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cR == i {
		goto aP
	}
	bz = ar + 1
	if Q != bz {
		aq = aq + 12
		ar = bz
		goto aO
	}
	d = 0
	goto a
q:
	cT = *(*int32)(unsafe.Add(a, uint32(e+bB+bw)+8))
	bC = e + cT + R*12
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD != base.I32_trunc_sat_f64_u(h) {
		goto aQ
	}
	d = R
	goto a
aP:
	R = ar + 1
	bB = bv
	goto q
aN:
	bA = Fn1585(m, bx, Q, i)
	a = m.M
	if bA == 0 {
		d = bu
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[60]))
	R = bA
	bB = cS
	goto q
aQ:
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(bC+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(bD)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cg
	eb = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ec
	cU = Fn2594(m, b+192, b+176)
	a = m.M
	if cU != 0 {
		goto aR
	}
	bE = 0
aS:
	d = bE
	goto a
aR:
	bE = R
	goto aS
G:
	S = bF
	goto H
I:
	T = bH
	goto J
K:
	c4 = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = *(*int32)(unsafe.Add(a, _consts[60]))
	B = f + c
	q = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if q != 0 {
		goto aT
	}
	bK = B + 12
aU:
	c6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	j = d + -1
	if q != 0 {
		goto aV
	}
	bL = 20
aW:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+c6+j*bL+16))))
	if as&2 != 0 {
		goto r
	}
	if as&5 != t&7 {
		goto g
	}
	if as&8 != 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if q != 0 {
		goto aX
	}
	bN = j*20 + 8
aY:
	bO = bN + f
	c7 = *(*int32)(unsafe.Add(a, uint32(bO+bM)+4))
	if c7 != S {
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bO+bM)))
	if c8 != T {
		goto g
	}
	if t&8 != 0 {
		goto g
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = az
	if q == 0 {
		goto aZ
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[60]))
	da = *(*int32)(unsafe.Add(a, uint32(f+c9+q*24)+8))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(f+da+j*12+16))))
	if t == db {
		g = f
		k = j
		goto m
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ep
	Fn1504(m, b+304, b+80)
	a = m.M
aZ:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dc&16 == 0 {
		goto a0
	}
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = de + 1
a0:
	df = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*uint8)(unsafe.Add(a, uint32(f+df+j*20)+16)) = uint8(t)
	g = f
	k = j
	goto m
l:
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ey = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+base.I32_trunc_sat_f64_u(ey))+4)))
	U = base.F64_convert_i32_u(c0 & 1)
	goto i
L:
	ei = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ej
	Fn1129(m, b+288, b+32)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cY != 7 {
		goto O
	}
	goto l
M:
	if base.B2i32(ci == 0) != 0 {
		U = base.F64_convert_i32_u(int32(1))
		goto i
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh
	cW = Fn2487(m, b+48)
	a = m.M
	U = base.F64_convert_i32_u(base.B2i32(cW == 0))
	goto i
aT:
	bK = f + c5 + q*24 + 8
	goto aU
aV:
	bL = 12
	goto aW
aX:
	bN = j<<3 + j&-8 + 8
	goto aY
a1:
	dn = *(*int32)(unsafe.Add(a, _consts[60]))
	do = *(*int32)(unsafe.Add(a, uint32(g+dn+bU*24)+8))
	bV = g + do + 8
	bW = bR
	goto S
Q:
	bR = 12
	bS = k << 3
	bT = g + bS + k&-8 + bP
	*(*int32)(unsafe.Add(a, uint32(bT+bR))) = S
	*(*int32)(unsafe.Add(a, uint32(bT+8))) = T
	dk = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dl = 255
	*(*uint8)(unsafe.Add(a, uint32(g+dk+k+bS&-64))) = uint8(dl)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if bU != 0 {
		goto a1
	}
	goto R
s:
	dF = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(dF+int32(uint32(c)>>4)))) = uint8(dw)
	goto d
W:
	if c&8191 != 0 {
		goto d
	}
	goto s
V:
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[83]))
	au = dA + at*12
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	if dB&8 == dz {
		b5 = at
		goto a2
	}
	dC = *(*int32)(unsafe.Add(a, uint32(au)+8))
	b5 = dC
a2:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	dE = base.I32_rem_u_s(c-b5<<13, dD)
	if dE == 0 {
		goto s
	}
	goto d
t:
	dV = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(dV+int32(uint32(c)>>4)))) = uint8(dM)
	goto b
aa:
	if c&8191 != 0 {
		goto b
	}
	goto t
Z:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[83]))
	aw = dQ + av*12
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	if dR&8 == dP {
		cb = av
		goto a3
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cb = dS
a3:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	dU = base.I32_rem_u_s(c-cb<<13, dT)
	if dU == 0 {
		goto t
	}
	goto b
	goto b
}

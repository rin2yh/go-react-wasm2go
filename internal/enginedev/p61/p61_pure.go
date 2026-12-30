package p61

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p60"
	"math"
	"unsafe"
)

func Fn245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aY, b, aZ, a0, a1, a2, c, A, a3, B, C, D, a4, E, F, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, G, H, bd, be, bf, I, J, bg, o int32
	var bh, bi, bj, K, bk, bl, bm, L, N, O, bn, bo, P, Q, R, bp int32
	var bq, br, bs, bt, S, T, U, bu, V, W, bv, bw, bx, by, bz, bA int32
	var bB, X, Y, Z, bC, aa, bD int32
	var e, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, p, bP, bQ, bR int64
	var bS, bT, bU, q, bV, bW, bX, bY, r, bZ, b0, ab, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, ac, ad, b9, ca, cb, cc, ae, af, cd, ce, ag, cf int64
	var cg, ch, ah, ai, ci, cj, ck, cl, cm, aj, cn, co, cp, cq, cr, ak int64
	var cs, ct, cu, cv, cw, cx, al, cy, cz, am, an, cA, cB, ao, cC, cD int64
	var cE, ap, cF, cG, cH, aq, cI, cJ, cK, ar, cL, cM, as, at, cN, cO int64
	var au, cP, cQ, cR, av, cS, cT, cU, aw, ax, cV int64
	var ay, g, az, s, aA, cW, f, aB, t, aC, cX, cY, n, aD, aE, u float64
	var aF, aG, aH, aI, d, aJ, h, i, aK, v, aL, j, aM, w, aN, cZ float64
	var aO, aP, k, aQ, x, aR, aS, y, aT, aU, aV, l, aW, z, aX, c0 float64
	var c1 float64
	aY = m.G0
	b = aY - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aZ-(b+960)) < 131073 {
		goto h
	}
	Fn1427(m, b+960)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bF
	Fn3806(m, b+944, b+672, 123240, 1543832)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(l1)
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	c = a2 + l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3408)))
	ay = *(*float64)(unsafe.Add(a, uint32(c)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = base.I64_extend_i32_u(A) & 255
	bG = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if bG == 1 {
		B = b + 944
		goto o
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bI
	Fn1523(m, b+3008, b+656)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	B = b + 3008
o:
	g = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
q:
	if A&255 == 1 {
		f = ay
		goto r
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bK
	Fn1523(m, b+832, b+640)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+832))
	f = cW
r:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
t:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	if a5 != 1 {
		goto i
	}
	cX = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	if base.F64_ne(cX, base.F64_convert_i32_s(F&D)) != 0 {
		goto i
	}
	d = float64(0)
b:
	aJ = float64(0)
	if base.F64_gt(d, aJ)|base.F64_lt(d, aJ) == 1 {
		goto j
	}
d:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh == 0 {
		goto u
	}
	ae = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = af
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	Fn1777(m, b+3008, b+64, b+48, -1554927784)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ag
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cf
	if ag == 1 {
		K = b + 848
		goto v
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	Fn1523(m, b+832, b+32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	K = b + 832
v:
	h = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
x:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(W & -16777217)
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn1559(m, b+3008, b+16, 48512, b, 1544840, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
c:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	m.G0 = b + 3024
	return
a:
	return
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		C = 0
		goto y
	}
	az = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), az)), g)
	if base.F64_lt(s, float64(0)) != 0 {
		goto z
	}
	aA = s
A:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aA))
y:
	D = C
	goto q
z:
	aA = base.F64_add(s, az)
	goto A
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		E = 0
		goto B
	}
	aB = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aB)), f)
	if base.F64_lt(t, float64(0)) != 0 {
		goto C
	}
	aC = t
D:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
B:
	F = E
	goto t
C:
	aC = base.F64_add(t, aB)
	goto D
e:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = uint8(aa)
	c0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = c0
	if uint32(aa) < 3 {
		goto E
	}
	Fn3723(m, l1)
	a = m.M
E:
	c1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c1
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	cV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	Fn3692(m, b+80)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn247(m, b+3008, l1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if 1 < uint64(ar+-1) {
		goto F
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto k
	}
	goto e
u:
	Fn3694(m, 42, 85048)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn3694(m, 42, 85048)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		V = 0
		goto H
	}
	aS = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aS)), h)
	if base.F64_lt(y, float64(0)) != 0 {
		goto I
	}
	aT = y
J:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
H:
	W = V
	goto x
j:
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bk == 0 {
		goto G
	}
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ah
	ai = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ai
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	Fn1777(m, b+848, b+400, b+384, -1554927784)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if ck == 1 {
		L = b + 848
		goto K
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cm
	Fn1523(m, b+832, b+368)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	L = b + 832
K:
	i = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
M:
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(O | 16777216)
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	Fn1559(m, b+3008, b+352, 48512, b+336, 1544480, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cr
	ak = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if ak == 1 {
		P = l6
		goto N
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	Fn1523(m, b+3008, b+320)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	P = b + 3008
N:
	j = *(*float64)(unsafe.Add(a, uint32(P)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
P:
	if ak != 1 {
		goto c
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_ne(cZ, base.F64_convert_i32_u(R&335544128)) != 0 {
		goto c
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cv
	Fn3806(m, b+928, b+304, 147208, 1544552)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cx
	Fn3806(m, b+912, b+288, 207832, 1544624)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(al+-1) {
		goto Q
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto l
	}
	goto f
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if a6 != 7 {
		goto R
	}
	cY = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cY) == 0 {
		goto S
	}
R:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bO
	Fn246(m, b+3008, b+624, b+608)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	p = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = n
	if 1 < uint64(p+-1) {
		goto T
	}
	aD = float64(0)
	if base.F64_gt(n, aD)|base.F64_lt(n, aD) != 1 {
		d = n
		goto b
	}
U:
	bX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bY
	Fn3806(m, b+3008, b+576, 121856, 1544192)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	r = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b0
	Fn3806(m, b+896, b+560, 121856, 1544264)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = u
	ab = *(*int64)(unsafe.Add(a, uint32(b)+904))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if r != 1 {
		goto V
	}
	aG = float64(1)
	if ab != 1 {
		d = aG
		goto b
	}
	if base.F64_ne(u, aF) != 0 {
		d = aG
		goto b
	}
m:
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b6
	Fn3806(m, b+880, b+512, 121896, 1544336)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b8
	Fn3806(m, b+864, b+496, 121896, 1544408)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+872))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if ad != 1 {
		goto W
	}
	o = base.B2i32(ac != 1) | base.F64_ne(aH, aI)
g:
	d = base.F64_convert_i32_u(o)
	goto b
n:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bW
	ba = Fn3680(m, b+416)
	a = m.M
	if ba == 0 {
		goto d
	}
	goto j
S:
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	Fn246(m, b+3008, b+448, b+432)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	q = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = aE
	if uint64(q+-1) < 2 {
		d = aE
		goto b
	}
	if q == 0 {
		goto d
	}
	goto n
T:
	if p == 0 {
		goto d
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	a8 = Fn3680(m, b+592)
	a = m.M
	if a8 != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = n
	goto n
V:
	G = base.I32_wrap_i64(ab)
	H = base.I32_wrap_i64(r)
	if H&-129 != 67 {
		goto X
	}
	if G&-129 == 67 {
		goto Y
	}
X:
	if H == G {
		goto Z
	}
	d = float64(1)
	goto b
Y:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b4
	bd = Fn3787(m, b+544, b+528)
	a = m.M
	if bd != 0 {
		goto m
	}
	d = float64(1)
	goto b
Z:
	if base.I32_trunc_sat_f64_u(u) == base.I32_trunc_sat_f64_u(aF) {
		goto m
	}
	d = float64(1)
	goto b
W:
	I = base.I32_wrap_i64(ac)
	J = base.I32_wrap_i64(ad)
	if J&-129 != 67 {
		goto aa
	}
	if I&-129 == 67 {
		b9 = *(*int64)(unsafe.Add(a, uint32(b)+888))
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = b9
		ca = *(*int64)(unsafe.Add(a, uint32(b)+880))
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = ca
		cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = cb
		cc = *(*int64)(unsafe.Add(a, uint32(b)+872))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = cc
		bg = Fn3787(m, b+480, b+464)
		a = m.M
		o = base.B2i32(bg == 0)
		goto g
	}
aa:
	if J != I {
		o = 1
		goto g
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(aH) != base.I32_trunc_sat_f64_u(aI))
	goto g
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		N = 0
		goto ab
	}
	aK = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aK)), i)
	if base.F64_lt(v, float64(0)) != 0 {
		goto ac
	}
	aL = v
ad:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
ab:
	O = N
	goto M
ac:
	aL = base.F64_add(v, aK)
	goto ad
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		Q = 0
		goto ae
	}
	aM = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aM)), j)
	if base.F64_lt(w, float64(0)) != 0 {
		goto af
	}
	aN = w
ag:
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
ae:
	R = Q
	goto P
af:
	aN = base.F64_add(w, aM)
	goto ag
l:
	am = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = an
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	Fn1777(m, b+3008, b+256, b+240, -1554927784)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ao
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cC
	if ao == 1 {
		S = b + 848
		goto ah
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cE
	Fn1523(m, b+832, b+224)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	S = b + 832
ah:
	k = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
aj:
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(U | 8192)
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	Fn1559(m, b+3008, b+208, 48512, b+192, 1544696, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
Q:
	if al == 0 {
		goto f
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cz
	br = Fn3680(m, b+272)
	a = m.M
	if br == 0 {
		goto f
	}
	goto l
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		T = 0
		goto ak
	}
	aQ = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aQ)), k)
	if base.F64_lt(x, float64(0)) != 0 {
		goto al
	}
	aR = x
am:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
ak:
	U = T
	goto aj
al:
	aR = base.F64_add(x, aQ)
	goto am
I:
	aT = base.F64_add(y, aS)
	goto J
k:
	as = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = at
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	Fn1777(m, b+3008, b+160, b+144, -1554927784)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = au
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cP
	if au == 1 {
		X = b + 848
		goto an
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cR
	Fn1523(m, b+832, b+128)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	X = b + 832
an:
	l = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ap:
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(Z | 8192)
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	Fn1559(m, b+3008, b+112, 48512, b+96, 1544768, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto c
F:
	if ar == 0 {
		goto e
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cM
	bz = Fn3680(m, b+176)
	a = m.M
	if bz == 0 {
		goto e
	}
	goto k
ao:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		Y = 0
		goto aq
	}
	aW = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aW)), l)
	if base.F64_lt(z, float64(0)) != 0 {
		goto ar
	}
	aX = z
as:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
aq:
	Z = Y
	goto ap
ar:
	aX = base.F64_add(z, aW)
	goto as
}
func Fn264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, A, ar, B, C, D, as, E, F int32
	var at, G, p, au, av, j, g, aw, ax, ay, k, az, aA, aB, aC, aD int32
	var aE, aF, aG, H, aH, l, q, aI, aJ, aK, I, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, r, s, t int32
	var d, aV, aW, aX, aY, aZ, a0, J, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, u, ba, bb, bc, K, bd, be, bf, bg, L, N, O, bh, bi, n int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, P int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, Q, R, bV, bW, bX, bY, S, v, bZ int64
	var b0, b1, b2, b3, T, b4, b5, b6, b7, b8, b9, U, ca, cb, cc, cd int64
	var V, ce, cf, cg, W, ch, ci, X, Y, Z, cj, o, ck, cl, cm, cn int64
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var e, aa, h, ab, w, ac, cB, f, ad, x, ae, cC, af, i, y, ag float64
	var cD, cE, z, ah, cF, ai, aj, ak, cG, cH, cI, cJ, cK, cL float64
	_, _ = aw, ax
	al = m.G0
	b = al - 3056
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(am-(b+992)) < 131073 {
		goto f
	}
	Fn1427(m, b+992)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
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
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aW
	Fn3806(m, b+960, b+752, 147936, 1572344)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a0
	Fn3806(m, b+3040, b+736, 123240, 1572416)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = J
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = e
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aq + l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	aa = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = base.I64_extend_i32_u(A) & 255
	if J == 1 {
		B = b + 960
		goto o
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a3
	Fn1523(m, b+3040, b+720)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = b + 3040
o:
	h = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
q:
	if A&255 == 1 {
		f = aa
		goto r
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a5
	Fn1523(m, b+816, b+704)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+816))
	f = cB
r:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
t:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 2
	G = 1
	cC = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	p = base.B2i32(at != G) | base.F64_ne(cC, base.F64_convert_i32_s(F&D))
	af = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = af
	if p != G {
		goto u
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a7
	Fn240(m, b+3040, l1, b+688)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
u:
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a9
	Fn3806(m, b+3040, b+672, 86328, 1572488)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = u
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ba
	i = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if u != 1 {
		goto v
	}
	if base.F64_eq(i, float64(15)) != 0 {
		goto c
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto c
	}
	if base.F64_eq(i, float64(11)) != 0 {
		goto g
	}
	if base.F64_eq(i, float64(5)) != 0 {
		goto h
	}
b:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cd
	Fn33(m, b+3040, l1, b+464, b+448)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	cH = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cH
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = V
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ce
	Fn1037(m, b+912, b+432, b+416)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = cI
	W = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = uint8(W)
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto w
	}
	Fn3723(m, l1)
	a = m.M
w:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ci
	X = 37
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = e
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = X
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Y
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Z
	cK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cK
	cj = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	ck = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	co = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = co
	Fn3633(m, b+3040, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cq
i:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = af
	if p == 0 {
		goto x
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	Fn241(m, b+3040, l1, b+32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
x:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aU == 0 {
		goto y
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	r = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto j
	}
	if s&2147483519 == 67 {
		goto j
	}
	cL = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cL) != 0) != 0 {
		t = r
		goto z
	}
j:
	t = b
z:
	cx = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
A:
	m.G0 = b + 3056
	return
a:
	return
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		C = 0
		goto B
	}
	ab = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ab)), h)
	if base.F64_lt(w, float64(0)) != 0 {
		goto C
	}
	ac = w
D:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
B:
	D = C
	goto q
C:
	ac = base.F64_add(w, ab)
	goto D
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		E = 0
		goto E
	}
	ad = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ad)), f)
	if base.F64_lt(x, float64(0)) != 0 {
		goto F
	}
	ae = x
G:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
E:
	F = E
	goto t
F:
	ae = base.F64_add(x, ad)
	goto G
d:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(l)
	if l == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = e
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3600)))
	z = *(*float64)(unsafe.Add(a, uint32(c)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = base.I64_extend_i32_u(q) & 255
	if 1 < uint32((q+-1)&255) {
		goto H
	}
	ah = float64(0)
	if base.F64_gt(z, ah)|base.F64_lt(z, ah) == 1 {
		goto k
	}
l:
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b9
	Fn238(m, b+3040, l1, b+480)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = e
	aP = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+3600)) = uint8(aP)
	U = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+3592)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = U
	goto b
I:
	H = base.I32_wrap_i64(K)
	if H&-129 != 67 {
		goto m
	}
	if k&127 != 67 {
		goto m
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bO
	aH = Fn3787(m, b+640, b+624)
	a = m.M
	l = aH
	goto d
g:
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	Fn3806(m, b+944, b+320, 150192, 1578392)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	Fn3806(m, b+912, b+304, 86568, 1578464)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	Fn3806(m, b+896, b+288, 86520, 1578536)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	Fn3806(m, b+864, b+272, 88000, 1578608)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = P
	cE = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cE
	by = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	bE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	bI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bI
	Fn440(m, b+3040, l1, b+256, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bK
	goto i
c:
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	Fn3806(m, b+944, b+160, 150192, 1578248)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	Fn3806(m, b+912, b+144, 86568, 1578320)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = N
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	cD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	bh = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	bn = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	Fn440(m, b+3040, l1, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bp
	goto i
h:
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bc
	Fn1003(m, b+3040, l1, b+656)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+3720))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3728)))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = y
	ag = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if K != 1 {
		goto I
	}
	l = base.B2i32(k == 1) & base.F64_eq(ag, y)
	goto d
v:
	j = base.I32_trunc_sat_f64_u(i)
	g = base.I32_wrap_i64(u)
	aw = base.B2i32(g != 1)
	if g != 1 {
		goto J
	}
	if j == 15 {
		goto c
	}
J:
	if g != 1 {
		goto K
	}
	if j == 0 {
		goto c
	}
K:
	ax = base.B2i32(g != 1)
	if g != 1 {
		goto L
	}
	if j == 11 {
		goto g
	}
L:
	if g != 1 {
		goto b
	}
	if j != 5 {
		goto b
	}
	goto h
m:
	if H != k {
		*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
		goto b
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(ag) == base.I32_trunc_sat_f64_u(y))
	goto d
k:
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bS
	Fn238(m, b+3040, l1, b+592)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bU
	Fn3806(m, b+896, b+576, 86328, 1578680)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Q
	R = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	bV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bW
	I = Fn3804(m, b+560, b+544)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(I)
	if I == 0 {
		goto M
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bY
	Fn3806(m, b+864, b+528, 147208, 1578752)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if base.B2i32(S == 0) == 0 {
		goto N
	}
	ai = float64(0)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ai
M:
	v = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = v
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bZ
	if 1 < uint64(v+-1) {
		goto P
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto n
	}
e:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b7
	goto b
H:
	if q&255 == 0 {
		goto l
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bQ
	aI = Fn3680(m, b+608)
	a = m.M
	if aI == 0 {
		goto l
	}
	goto k
N:
	cF = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ai = base.F64_convert_i32_u(base.B2i32(S != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cF) != 0))
	goto O
n:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = e
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b3
	Fn3806(m, b+832, b+496, 147208, 1578824)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(c)+3752)) = cG
	T = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(c)+3760)) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto Q
	}
	Fn3723(m, l1)
	a = m.M
Q:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b5
	goto e
P:
	if v == 0 {
		goto e
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b1
	aM = Fn3680(m, b+512)
	a = m.M
	if aM == 0 {
		goto e
	}
	goto n
y:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cA
	goto A
}
func Fn354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, g, d, ad, ae, j, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, k, ap, aq, ar, as, n, f, at, o, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, p, e, aJ, aK, q int32
	var aL, aM, aN, aO int32
	var c, r, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, s, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, l, be, bf, bg int64
	var t, u, bh, bi, bj, v, w, bk, bl, x, bm, bn, y, z, bo, bp int64
	var bq, br, bs, bt, bu, bv, h, A, bw, bx, by, bz, B, bA, bB, bC int64
	var bD, i, bE, bF, bG, bH, bI, C, bJ, bK, bL, D, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, E, F, bU, bV, bW, bX, bY, bZ, G, H, I, b0 int64
	var b1, b2, J, K, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, L, ci, cj, ck, N, O, cl, cm, cn, co, cp, cq, P int64
	var cr, cs, Q, R, S, T, U, V, ct, W, X, cu, cv, cw, cx, Y float64
	var Z, cy, cz, cA float64
	aa = m.G0
	b = aa - 5328
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ab-(b+1184)) < 131073 {
		goto g
	}
	Fn1427(m, b+1184)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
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
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))))
	cr = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = r
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aP
	Fn3806(m, b+1136, b+832, 96424, 1449296)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aX
	Fn2469(m, b+3280, b+816, b+800, b+784, b+768)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(l1)
	cs = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cs
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto n
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto h
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO == 0 {
		goto o
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
p:
	m.G0 = b + 5328
	return
a:
	return
h:
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(s+-1) {
		goto q
	}
	S = *(*float64)(unsafe.Add(a, uint32(l4)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto i
	}
	goto b
n:
	if j&255 == 0 {
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aZ
	af = Fn3680(m, b+752)
	a = m.M
	if af == 0 {
		goto b
	}
	goto h
i:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a3
	Fn328(m, b+1168, l1, b+720)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a5
	Fn3806(m, b+1152, b+704, 198784, 1449368)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	Fn343(m, b+1088, l1, b+688)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bd
	Fn2481(m, b+1072, b+672, b+656)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = l
	be = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = be
	if 1 < uint64(l+-1) {
		goto r
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto c
	}
	goto b
q:
	if s == 0 {
		goto b
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a1
	ag = Fn3680(m, b+736)
	a = m.M
	if ag == 0 {
		goto b
	}
	goto i
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	Fn3806(m, b+3280, b+624, 170760, 1449440)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bi
	ct = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 33030144 <= uint32(b+3280) {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+3280)) < 131073 {
		goto j
	}
	Fn1427(m, b+3280)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
j:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = v
	k = base.I32_wrap_i64(bj)
	if k < 6 {
		goto d
	}
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ct) == 0) != 0 {
		goto d
	}
	if k|128 == 195 {
		goto d
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = w
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bl
	x = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	Fn1765(m, b+3264, b+608, b+592)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
s:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = y
	z = 4685124599069802496
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bp
	Fn1710(m, b+1056, b+576, b+560)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bv
	Fn2464(m, b+3280, b+544, b+528, b+512)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	A = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h
	if 1 < uint64(h+-1) {
		goto t
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto e
	}
k:
	cz = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	p = 4
	Fn1511(m, b+1024, p)
	a = m.M
	cA = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	e = g + base.I32_trunc_sat_f64_u(cA)
	aJ = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ch)
	aK = 1793
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(aK)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cz
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4681542939942322176
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	if q != 0 {
		goto u
	}
	aL = Fn3774(m, 199096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aL)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ck
	Fn2020(m, b+3280, b+64, 1077632, b+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
v:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = O
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn2484(m, b+3280, b+32, b+16, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
r:
	if l == 0 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bg
	al = Fn3680(m, b+640)
	a = m.M
	if al != 0 {
		goto b
	}
	goto c
d:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bn
	goto s
e:
	by = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = by
	cu = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cu
	cv = *(*float64)(unsafe.Add(a, uint32(l4)))
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n = 3
	Fn1511(m, b+1008, n)
	a = m.M
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	f = g + base.I32_trunc_sat_f64_u(cw)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bz)
	at = 49922
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(at)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cv
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4686078975162712064
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	if o != 0 {
		goto w
	}
	au = Fn3774(m, 199056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(au)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bC
	Fn2020(m, b+3280, b+480, 1077560, b+464)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
x:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bD
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bI
	Fn2469(m, l4, b+448, b+432, b+416, b+400)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	cx = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cx
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bL
	Fn2481(m, l5, b+384, b+368)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(D+-1) {
		goto y
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l5)))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto l
	}
f:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bT
	Fn3806(m, b+960, b+304, 91008, 1449512)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 4681542939942322176
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	bU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bX
	Fn2464(m, b+3280, b+288, b+272, b+256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bZ
	if 33030144 <= uint32(b+3280) {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aC-(b+3280)) < 131073 {
		goto m
	}
	Fn1427(m, b+3280)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
m:
	cy = *(*float64)(unsafe.Add(a, uint32(d)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = cy
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = G
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = H
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = I
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b2
	Fn2466(m, b+3232, b+240, b+224, b+208)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	J = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	Fn55(m, b+3280, l1, b+192, b+176, b+160)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	Fn3806(m, b+944, b+144, 148928, 1449584)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	Fn3806(m, b+928, b+128, 162680, 1449656)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	Fn2464(m, b+1040, b+112, b+96, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto k
t:
	if h == 0 {
		goto e
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	as = Fn3680(m, b+496)
	a = m.M
	if as != 0 {
		goto k
	}
	goto e
w:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto x
l:
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bR
	Fn347(m, b+976, b+336, b+320)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
y:
	if D == 0 {
		goto f
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bN
	ay = Fn3680(m, b+352)
	a = m.M
	if ay == 0 {
		goto f
	}
	goto l
u:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(q)
	goto v
o:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto p
}
func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, ai, aj, c, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var d, h, aK, aL, i, aM, aN, j, k, l, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, n, o, aX, aY, aZ, a0, a1, a2, p, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, q, bc, bd, r, be, bf, s, bg, bh, t, u int64
	var v, w, x, bi, bj, bk, bl, bm, bn, bo, bp, bq, y, z, br, bs int64
	var bt, bu, bv, bw, bx, by, A, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var B, bI, bJ, C, bK, bL, D, bM, bN, E, F, G, H, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, I, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, J, cb, cc, K, L, N, cd, ce, cf, O, P int64
	var Q, cg, ch, ci, cj, ck, R, cl, e, f, S, T, cm, cn, co, cp int64
	var cq, g, U, V, cr, cs, ct, cu, W, X, cv, Y, Z, cw, cx, cy float64
	var cz, aa, ab, cA, ac, ad, cB, ae, af, cC, cD, cE float64
	ag = m.G0
	b = ag - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+1136)) < 131073 {
		goto d
	}
	Fn1427(m, b+1136)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aj + l1
	cq = *(*float64)(unsafe.Add(a, uint32(c)+1400))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1408)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cq
	g = base.F64_convert_i32_u(l1)
	if h != 6 {
		goto p
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aL
	Fn1927(m, b+1008, b+816)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(i+-1) {
		goto q
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto e
	}
f:
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1424)))
	cu = *(*float64)(unsafe.Add(a, uint32(c)+1416))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = p
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = p
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	Fn2464(m, b+992, b+704, b+688, b+672)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a9
r:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bb
s:
	q = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(q+-1) {
		goto t
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto g
	}
h:
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1408)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = r
	cv = *(*float64)(unsafe.Add(a, uint32(c)+1400))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cv
	if r != 6 {
		goto u
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bf
	Fn1927(m, b+976, b+560)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(s+-1) {
		goto v
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+976))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto i
	}
j:
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1440)))
	cz = *(*float64)(unsafe.Add(a, uint32(c)+1432))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = A
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bD
	Fn2464(m, b+992, b+448, b+432, b+416)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bF
w:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bH
x:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(B+-1) {
		goto y
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto k
	}
l:
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = C
	cA = *(*float64)(unsafe.Add(a, uint32(c)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cA
	if C != 9 {
		goto z
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	Fn1927(m, b+960, b+320)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(D+-1) {
		goto A
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+960))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto m
	}
n:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	Fn1999(m, b+992, b+224, b+208)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b8
B:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ca
C:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(J+-1) {
		goto D
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto b
	}
o:
	cD = *(*float64)(unsafe.Add(a, uint32(c)+1432))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cD
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = O
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = P
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1440)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	Fn2466(m, b+992, b+128, b+112, b+96)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	ck = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	Fn3806(m, b+992, b+80, 84560, 1231928)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cE
	R = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	Fn3806(m, b+992, b+64, 84576, 1232000)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f
	S = 4684785124854726656
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cp
	Fn2469(m, b+992, b+48, b+32, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 3184
	return
a:
	return
p:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aW
	Fn3806(m, b+992, b+896, 84024, 1678400)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cs
	n = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	ct = *(*float64)(unsafe.Add(a, uint32(c)+1416))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = n
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1424)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = o
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a2
	Fn2469(m, b+1104, b+880, b+864, b+848, b+832)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto s
e:
	j = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = j
	Fn3806(m, b+1056, b+784, 84024, 1231712)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(a, uint32(c)+1416))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cr
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1424)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = l
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aU
	Fn2469(m, b+1088, b+768, b+752, b+736, b+720)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto r
q:
	if i == 0 {
		goto f
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aN
	ak = Fn3680(m, b+800)
	a = m.M
	if ak == 0 {
		goto f
	}
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
t:
	if q == 0 {
		goto h
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bd
	aq = Fn3680(m, b+656)
	a = m.M
	if aq == 0 {
		goto h
	}
	goto g
u:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bq
	Fn3806(m, b+992, b+640, 84024, 1678472)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cx
	y = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	cy = *(*float64)(unsafe.Add(a, uint32(c)+1432))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = y
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1440)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = z
	br = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bw
	Fn2469(m, b+992, b+624, b+608, b+592, b+576)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = by
	goto x
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	Fn3806(m, b+992, b+528, 84024, 1231784)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = w
	cw = *(*float64)(unsafe.Add(a, uint32(c)+1432))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cw
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1440)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bm
	Fn2469(m, b+992, b+512, b+496, b+480, b+464)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bo
	goto w
v:
	if s == 0 {
		goto j
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bh
	ar = Fn3680(m, b+544)
	a = m.M
	if ar == 0 {
		goto j
	}
	goto i
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
y:
	if B == 0 {
		goto l
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bJ
	ax = Fn3680(m, b+400)
	a = m.M
	if ax == 0 {
		goto l
	}
	goto k
z:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	Fn3806(m, b+992, b+384, 135328, 1678544)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cB
	I = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	Fn2464(m, b+992, b+368, b+352, b+336)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b2
	goto C
m:
	E = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	Fn3806(m, b+992, b+288, 135328, 1231856)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bR
	Fn2464(m, b+992, b+272, b+256, b+240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bT
	goto B
A:
	if D == 0 {
		goto n
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	ay = Fn3680(m, b+304)
	a = m.M
	if ay == 0 {
		goto n
	}
	goto m
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	cC = *(*float64)(unsafe.Add(a, uint32(c)+1416))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cC
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = K
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = L
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1424)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ce
	Fn2466(m, l0, b+176, b+160, b+144)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
D:
	if J == 0 {
		goto o
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	aE = Fn3680(m, b+192)
	a = m.M
	if aE == 0 {
		goto o
	}
	goto b
	goto b
}
func Fn551(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, aE, b, A, h, i, l, B, aF, aG, C, D, p, n, aH, aI int32
	var aJ, aK, g, aL, E, aM, F, aN, aO, aP, G, H, aQ, aR, aS, o int32
	var aT, I, J, K, L, aU, aV, N, q, r, j, O, aW, aX, P, aY int32
	var Q, aZ, R, S, d, e, c, s, a0, a1, a2, a3, a4, T, a5, U int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, V, bs, W, bt, bu, bv, X, Y, t, Z int32
	var aa, bw, u, bx, by, bz, bA int32
	var f, bB, bC, bD, bE, ab, ac, bF, bG, bH, bI, bJ, bK, v, w, ad int64
	var ae, af, ag, ah, bL, bM, bN, bO, bP, bQ, bR, bS, x, bT, bU, bV int64
	var ai, aj, bW, bX, bY, bZ, b0, b1, b2, b3, ak, b4, b5, al, am, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, an, ao, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, y, z, cE, cF, ap, aq, ar, as, at, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, au int64
	var av, aw, ax, ay, az, aA, aB, aC, cQ, aD float64
	_, _, _, _, _ = aR, aV, aW, bi, bl
	k = 0
	aE = m.G0
	b = aE - 3120
	m.G0 = b
	A = -1
	h = k
	i = k
	l = k
	B = k
l:
	if A == 1 {
		d = h
		e = i
		c = l
		s = B
		goto d
	}
	if 33030144 <= uint32(b+1056) {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aF-(b+1056)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = l
	Fn1427(m, b+1056)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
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
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = l
	C = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[27]))))
	p = C * 12
	n = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	if uint32(aH) <= uint32(n) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28]))) = n + D
	aI = *(*int32)(unsafe.Add(a, _consts[30]))
	aJ = 37
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(n)>>4)))) = uint8(aJ)
	g = n
n:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aL+g))) = 0
	E = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aM + g + E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(E)
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aN+g)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bC
	Fn3806(m, b+1040, b+608, 156784, 1432664)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bE
	Fn3806(m, b+1024, b+592, 157400, 1432736)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if ac != 1 {
		goto o
	}
	if ab != 1 {
		goto b
	}
	if base.F64_ne(aw, av) != 0 {
		goto b
	}
f:
	au = 2
	aD = float64(1)
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*float64)(unsafe.Add(a, uint32(l0))) = aD
	m.G0 = b + 3120
	return
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	cQ = *(*float64)(unsafe.Add(a, uint32(d)))
	au = cP
	aD = cQ
	goto p
a:
	bv = int32(m.ExcTag)
	cO = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bv == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	return
d:
	if s != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	Fn3806(m, b+848, b+544, 156784, 1432808)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = w
	Fn3806(m, b+992, b+528, 135304, 1432880)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if a2 == 6 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[31]))
	T = Fn3674(m, a3, 6)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	U = T + a5
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(U))) = a4 + 1045
	ax = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ax
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ad
v:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ae
	af = 4684553952534986752
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = af
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ag
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	bP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	Fn3633(m, b+792, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bS
	Fn3806(m, b+960, b+432, 154656, 1432952)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = x
	bT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bT
	if 1 < uint64(x+-1) {
		goto w
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+960))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) != 1 {
		goto c
	}
g:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if bc != 6 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	Fn1927(m, b+760, b+272)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(b)+768))
	if 1 < uint64(ak+-1) {
		goto y
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+760))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto h
	}
i:
	an = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cx
	Fn2464(m, b+728, b+160, b+144, b+128)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cz
z:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cB
A:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bm + -1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cD
	Fn3806(m, b+696, b+112, 156784, 1433240)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn3806(m, b+680, b+96, 135336, 1433312)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cF
	bp = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if bp == 6 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[31]))
	V = Fn3674(m, bq, 6)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	W = V + bs
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(W))) = br + 1045
	aC = base.F64_convert_i32_u(V)
	*(*float64)(unsafe.Add(a, uint32(b)+696)) = aC
	ap = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ap
C:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aq
	ar = 4684553952534986752
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ar
	as = 2
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = as
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	cK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	Fn3633(m, b+632, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	Fn3692(m, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto q
m:
	aK = Fn3696(m, D, 37)
	a = m.M
	g = aK
	goto n
b:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aS + g
	aT = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	J = I + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = J
	K = o + 16
	L = o + 8
	aU = *(*int32)(unsafe.Add(a, _consts[33]))
	if I < aU {
		Q = J
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	aV = 0
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	q = *(*int32)(unsafe.Add(a, _consts[33]))
	if N <= q {
		O = q
		goto D
	}
	r = q
E:
	if r != 0 {
		goto F
	}
	j = 8
G:
	if j < N {
		r = j
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = j
	O = j
D:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[34]))
	P = Fn1423(m, aX, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = P
	if P != 0 {
		goto H
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = base.I32_wrap_i64(ab)
	H = base.I32_wrap_i64(ac)
	if H&-129 != 67 {
		goto I
	}
	if G&-129 == 67 {
		goto J
	}
I:
	if H != G {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aw) == base.I32_trunc_sat_f64_u(av) {
		goto f
	}
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bI
	aQ = Fn3787(m, b+576, b+560)
	a = m.M
	if aQ != 0 {
		goto f
	}
	goto b
j:
	aZ = *(*int32)(unsafe.Add(a, _consts[34]))
	R = aZ + Q*164 + -164
	S = b + 628
	if S == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	d = L
	e = K
	c = g
	s = 0
	goto d
H:
	aY = *(*int32)(unsafe.Add(a, _consts[32]))
	Q = aY
	goto j
F:
	j = r << 1
	goto G
K:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bj + -1
	cs = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cs
	ct = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ct
	goto B
c:
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ai
	aj = 4686012179831324672
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aj
	Fn1978(m, b+928, b+400, -2136182069)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	Fn3806(m, b+912, b+384, 376, 1433024)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	Fn3806(m, b+896, b+368, 154656, 1433096)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b1
	goto g
w:
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bV
	a8 = Fn3680(m, b+416)
	a = m.M
	if a8 != 0 {
		goto g
	}
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ch
	Fn3806(m, b+864, b+352, 84024, 1691792)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	ci = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cp
	Fn2469(m, b+712, b+336, b+320, b+304, b+288)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cr
	goto A
h:
	al = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	Fn3806(m, b+880, b+240, 84024, 1433168)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cd
	Fn2469(m, b+744, b+224, b+208, b+192, b+176)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cf
	goto z
y:
	if ak == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b5
	bd = Fn3680(m, b+256)
	a = m.M
	if bd == 0 {
		goto i
	}
	goto h
s:
	X = int32(cO)
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(X+4)))
	t = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = b + 628
	aa = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aa == 0 {
		goto k
	}
	if Z == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if bw == Z {
		goto L
	}
	u = 0
M:
	if u != 0 {
		bx = *(*int32)(unsafe.Add(a, uint32(b)+3116))
		by = *(*int32)(unsafe.Add(a, uint32(b)+3112))
		bz = *(*int32)(unsafe.Add(a, uint32(b)+3108))
		A = u
		h = by
		i = bz
		l = bx
		B = Y
		goto l
	}
	Fn21(m, t, Y)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	u = aa
	goto M
}
func Fn626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aD, b, aE, aF, aG, aH, aI, B, k, O, aJ, aK, P, aL, aM, aN int32
	var aO, Q, R, C, y, aP, aQ, aR, v, z, S, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, D, a2, a3, T, a4, a5, a6, a7, a8, a9, ba int32
	var U, bb, bc, bd, V, be, W, bf, bg, bh, bi, E, F, G int32
	var d, H, o, e, p, bj, bk, bl, bm, bn, bo, X, bp, bq, br, bs int64
	var bt, bu, Y, bv, bw, bx, by, bz, bA, bB, Z, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, I, bT, bU, bV int64
	var bW, bX, bY, J, bZ, b0, q, b1, b2, aa, ab, b3, b4, b5, b6, b7 int64
	var b8, ac, b9, ca, ad, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, ae, co, cp, cq, cr, cs, ct, cu, cv, cw, af, cx, cy, cz int64
	var cA, ag, cB, A, cC, cD, cE, cF, cG, cH, w, cI, cJ, r, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, K, cU, ah, cV, cW, g, h, l int64
	var cX, cY, ai, aj, ak, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var al, am, c7, f, s, c, c8, c9, da, db, dc, an, ao, ap, L, aq float64
	var ar, t, u, dd, de, as, df, dg, dh, at, di, dj, dk, au, av, N float64
	var aw, x, ax, ay, az, i, j, n, aA, aB, aC, dl float64
	_ = aH
	aD = m.G0
	b = aD - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aE-(b+960)) < 131073 {
		goto g
	}
	Fn1427(m, b+960)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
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
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	al = float64(0)
	am = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aG = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aG != 7 {
		goto q
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(c7) == 0 {
		aj = d
		ak = H
		aB = al
		aC = am
		goto r
	}
q:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[31]))
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	k = B + l2
	O = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	o = d
	e = H
	f = al
	s = am
	c = float64(0)
	p = 0
h:
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bk
	Fn3806(m, b+3008, b+720, 86328, 1480688)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if bl != 1 {
		goto i
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.F64_ne(c8, float64(5)) != 0 {
		goto i
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bn
	Fn3806(m, b+3008, b+704, 147208, 1480760)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bo
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = c9
	da = *(*float64)(unsafe.Add(a, uint32(l8)))
	P = base.I32_trunc_sat_f64_u(da)
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if X != 7 {
		goto s
	}
	if P == 0 {
		goto t
	}
s:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bq
	Fn627(m, b+912, b, b+688)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if X != 72 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B+P)+12))
	if aM == 0 {
		goto v
	}
	br = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bu
	Fn3806(m, b+3008, b+608, 88560, 1482056)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = db
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	bv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l8)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bw
	Fn2464(m, b+896, b+592, b+576, b+560)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
j:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bS
	Fn3806(m, b+3008, b+496, 135792, 1482128)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = I
	dc = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dc
	if 1 < uint64(I+-1) {
		goto w
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto d
	}
	q = e
	t = f
	u = c
c:
	a0 = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[38]))) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[39]))) = 4607182418800017408
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))))
	if a1 != 1 {
		goto k
	}
	dd = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	if base.F64_ne(dd, float64(0)) != 0 {
		goto k
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b2
l:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cn
	Fn628(m, b+3008, l2, b+320, b+304, b+288)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	dg = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = dg
	if ae != 1 {
		goto x
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cp
y:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	dh = *(*float64)(unsafe.Add(a, uint32(b)+768))
	at = base.F64_add(dh, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = at
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))) = uint8(a7)
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))) = at
	g = o
	h = q
	i = t
	j = s
	n = u
	l = p
b:
	cX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cY
	Fn3806(m, b+3008, b+32, 149136, 1484720)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ai
	*(*float64)(unsafe.Add(a, uint32(l5))) = aA
	if base.I32_wrap_i64(ai) != 7 {
		o = g
		e = h
		f = i
		s = j
		c = n
		p = l
		goto h
	}
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		o = g
		e = h
		f = i
		s = j
		c = n
		p = l
		goto h
	}
	aj = g
	ak = h
	aB = i
	aC = j
r:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aC
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi == 0 {
		goto z
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c2
	E = b + 16
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if F < 6 {
		goto m
	}
	if F&2147483519 == 67 {
		goto m
	}
	dl = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.B2i32(F != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dl) != 0) != 0 {
		G = E
		goto A
	}
m:
	G = b
A:
	c3 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c4
B:
	m.G0 = b + 3024
	return
a:
	return
i:
	cs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ct
	Fn3806(m, b+3008, b+256, 86328, 1484432)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if cu != 1 {
		goto n
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.F64_ne(di, float64(22)) != 0 {
		goto n
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cw
	Fn3806(m, b+3008, b+240, 149152, 1484504)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = af
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cx
	if base.I32_wrap_i64(af) != 7 {
		g = o
		h = e
		i = f
		j = s
		n = c
		l = p
		goto b
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(dj) != 0 {
		g = o
		h = e
		i = f
		j = s
		n = c
		l = p
		goto b
	}
n:
	cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cz
	Fn3806(m, b+3008, b+224, 86328, 1484576)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cA
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	dk = *(*float64)(unsafe.Add(a, uint32(b)+896))
	U = base.B2i32(ag == 1) & base.F64_eq(dk, float64(30))
	au = base.F64_convert_i32_u(U)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = au
	if U != 1 {
		N = au
		goto C
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cB
	A = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	av = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = av
	if 2 <= uint64(A+-1) {
		goto D
	}
	N = av
C:
	aw = float64(0)
	if base.F64_gt(N, aw)|base.F64_lt(N, aw) != 1 {
		goto e
	}
	g = o
	h = e
	i = f
	j = s
	n = c
	l = p
	goto b
d:
	ar = float64(1)
	q = 2
	t = ar
	u = ar
	goto c
t:
	ap = float64(0)
	if base.F64_gt(c, ap)|base.F64_lt(c, ap) != 0 {
		q = e
		t = f
		u = c
		goto c
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bW
	Fn627(m, b+896, b, b+464)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
	Fn3806(m, b+880, b+448, 135792, 1482200)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+880))
	J = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = L
	if 1 < uint64(J+-1) {
		goto E
	}
	aq = float64(0)
	if base.F64_gt(L, aq)|base.F64_lt(L, aq) == 1 {
		goto d
	}
	q = e
	t = f
	u = c
	goto c
u:
	bH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bK
	Fn3806(m, b+848, b+672, 88560, 1693808)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l8)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bN
	Fn2464(m, b+3008, b+656, b+640, b+624)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto j
v:
	Q = 72
	R = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[27]))))
	C = O * 12
	y = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29])))
	if uint32(aP) <= uint32(y) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28]))) = y + R
	aQ = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(y)>>4)))) = uint8(Q)
	v = y
G:
	z = B + v
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v + 16
	S = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	bA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bB
	Fn3768(m, v, S, b+544)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(v)
	bC = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bD = *(*int64)(unsafe.Add(a, uint32(l8)))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bC
	Fn1774(m, b+3008, b+528, b+512)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bG
	goto j
F:
	aR = Fn3696(m, R, Q)
	a = m.M
	v = aR
	goto G
w:
	if I == 0 {
		q = e
		t = f
		u = c
		goto c
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bU
	aW = Fn3680(m, b+480)
	a = m.M
	if aW != 0 {
		goto d
	}
	q = e
	t = f
	u = c
	goto c
E:
	if J == 0 {
		q = e
		t = f
		u = c
		goto c
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	aZ = Fn3680(m, b+432)
	a = m.M
	if aZ == 0 {
		q = e
		t = f
		u = c
		goto c
	}
	goto d
k:
	D = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if D < 6 {
		goto f
	}
	de = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.B2i32(D == 7)&base.B2i32(base.I32_trunc_sat_f64_u(de) == 0) != 0 {
		goto f
	}
	if D|128 == 195 {
		goto f
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	ab = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ab
	b3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b3
	Fn1765(m, b+3008, b+416, b+400)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b6
H:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ac
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ca
	ad = 4684815361424490496
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	Fn1710(m, b+864, b+384, b+368)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))))
	as = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = base.I64_extend_i32_u(T) & 255
	cb = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if cb != 1 {
		goto o
	}
	if T&255 != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	df = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_add(as, df)
	goto l
f:
	b7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b8
	goto H
o:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cf
	Fn1974(m, b+3008, b+352, b+336)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ch
	goto l
x:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cr
	Fn1514(m, b+768, b+272)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto y
e:
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cF
	Fn3806(m, b+3008, b+192, 146088, 1484648)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cH
	if p == 6 {
		w = o
		x = s
		goto I
	}
	bd = 0
	V = Fn3674(m, bd, 6)
	a = m.M
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	W = V + be
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 783
	w = 6
	x = base.F64_convert_i32_u(V)
I:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	cK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	cM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cT
	Fn626(m, b+3008, b+176, l2, b+160, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = K
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cU
	if 1 < uint64(K+-1) {
		goto J
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto p
	}
	g = w
	h = e
	i = f
	j = x
	n = c
	l = 6
	goto b
D:
	if A == 0 {
		goto e
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	bb = Fn3680(m, b+208)
	a = m.M
	if bb != 0 {
		g = o
		h = e
		i = f
		j = s
		n = c
		l = p
		goto b
	}
	goto e
p:
	az = float64(1)
	g = w
	h = 2
	i = az
	j = x
	n = az
	l = 6
	goto b
J:
	ah = 6
	if K == 0 {
		g = w
		h = e
		i = f
		j = x
		n = c
		l = ah
		goto b
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cW
	bg = Fn3680(m, b+48)
	a = m.M
	if bg == 0 {
		g = w
		h = e
		i = f
		j = x
		n = c
		l = ah
		goto b
	}
	goto p
z:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c6
	goto B
}
func Fn632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a7, b, a8, a9, p, c, ba, bb, bc, F, bd, be, G, H, q, s int32
	var bf, e, I, bg, J, t, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var K, br, u, L, N, bs, O, bt, v, P, Q, bu, bv, R, S, g int32
	var bw, T, bx, by, bz, bA, bB, bC, w, bD, bE, bF, bG, U, V, r int32
	var x, bH, f, W, bI, X, y, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, Y, bT, z, Z, aa, bU, ab, bV, A, ac, ad, bW, bX, bY, ae int32
	var h, bZ, af, b0, b1, b2, b3, b4, b5, b6 int32
	var d, ag, b7, ah, b8, b9, ca, cb, ai, aj, ak, cc, al, n, am, an int64
	var ao, ap, cd, ce, cf, cg, ch, ci, cj, ck, aq, ar, as, B, at, au int64
	var av, C, aw, ax, cl, cm, ay, cn, co, cp, cq, cr, cs, ct, az, cu int64
	var cv, cw, cx, cy, aA, aB, aC, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var aD, cI, cJ, cK, cL, cM, cN, cO, aE, cP, aF, o, aG, aH, aI, aJ int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, aK, aL, aM, D, aN, aO, aP, E int64
	var aQ, aR, cY, cZ, aS, c0, c1, c2, aT, c3, c4, c5, c6, c7, aU, aV int64
	var c8, c9, da, db, dc, dd, de, df, aW int64
	var dg, aX, aY, dh, di, i, aZ, j, dj, dk, a0, a1, dl, dm, a2, dn float64
	var do, dp, dq, a3, a4, dr, ds, k, l, dt, du, a5, a6, dv, dw, dx float64
	var dy, dz, dA, dB float64
	a7 = m.G0
	b = a7 - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a8-(b+1056)) < 131073 {
		goto e
	}
	Fn1427(m, b+1056)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = p + l1
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dg = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ag
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b7
	Fn3806(m, b+1024, b+640, 135392, 1209968)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(ah+-1) {
		goto v
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto f
	}
g:
	dq = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dq
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = base.I64_extend_i32_u(w)
	if w != 33 {
		goto w
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cF
	Fn1896(m, b+704, b+336)
	a = m.M
	cG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cH
	bD = Fn3786(m, b+320, 26696, 8)
	a = m.M
	a4 = base.F64_convert_i32_s(bD)
x:
	if base.F64_eq(a4, float64(0)) != 0 {
		goto b
	}
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	dr = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	cI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cI
	Fn3806(m, b+928, b+304, 135632, 1212344)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cM
	Fn2475(m, b+784, b+288, b+272)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cN
	cO = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cO
	Fn3806(m, b+784, b+256, 157960, 1212416)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ds
	aE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aE
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	l = *(*float64)(unsafe.Add(a, uint32(c)+40))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	cP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cP
	r = b + 688
	x = b + 240
	bH = m.G0
	f = bH - 48
	m.G0 = f
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if W == 6 {
		goto y
	}
	if W != 33 {
		goto z
	}
	bI = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = *(*float64)(unsafe.Add(a, uint32(x)))
	y = X + base.I32_trunc_sat_f64_u(dt)
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if bJ == bI {
		goto A
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bK != 0 {
		goto B
	}
A:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aF
c:
	aH = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(f))) = aI
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aH
	Fn1891(m, r, f)
	a = m.M
h:
	m.G0 = f + 48
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(aJ+-1) {
		goto C
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto i
	}
j:
	Fn3694(m, 42, 86776)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 0 {
		goto D
	}
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
E:
	m.G0 = b + 3104
	return
f:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	F = p + bc
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[42]))))
	if bd != 1 {
		goto F
	}
	dh = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[43])))
	if base.F64_eq(dh, float64(0)) != 0 {
		goto b
	}
F:
	ca = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ca
	cb = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cb
	Fn3806(m, b+784, b+608, 157960, 1210040)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+792))
	di = *(*float64)(unsafe.Add(a, uint32(b)+784))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = i
	aZ = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aZ
	aj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aj
	ak = base.I64_extend_i32_u(G)
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ai
	j = *(*float64)(unsafe.Add(a, uint32(c)+40))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ai
	q = b + 768
	s = b + 592
	bf = m.G0
	e = bf - 48
	m.G0 = e
	I = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if I == 6 {
		goto G
	}
	if I != 33 {
		goto H
	}
	bg = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	dj = *(*float64)(unsafe.Add(a, uint32(s)))
	t = J + base.I32_trunc_sat_f64_u(dj)
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if bh == bg {
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bi != 0 {
		goto J
	}
I:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = al
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = al
d:
	an = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(e))) = ao
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = an
	Fn1891(m, q, e)
	a = m.M
k:
	m.G0 = e + 48
	ap = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(ap+-1) {
		goto K
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto l
	}
m:
	Fn3694(m, 42, 86776)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if ah == 0 {
		goto g
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b9
	bb = Fn3680(m, b+624)
	a = m.M
	if bb == 0 {
		goto g
	}
	goto f
G:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	dk = *(*float64)(unsafe.Add(a, uint32(s)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(dk))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(bm)>>4) & 1)
	goto k
H:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto k
J:
	bj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	n = *(*int64)(unsafe.Add(a, uint32(J+bj)))
	if n == 0 {
		am = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = am
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = am
		goto d
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
		goto d
	}
	if n&4398046511104 != 0 {
		Fn3675(m, e+32, n)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto d
l:
	Fn1511(m, b+912, 4)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cg
	Fn3806(m, b+896, b+560, 376, 1210112)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ck
	Fn1786(m, b+784, b+544, b+528)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	switch G + -1 {
	case 0:
		goto L
	default:
	case 3:
		goto M
	}
N:
	B = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
n:
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = B
	switch H + -1 {
	case 0:
		goto O
	default:
	case 3:
		goto P
	}
Q:
	C = base.I64_extend_i32_u(H)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
o:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = C
	aw = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	cl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ax
	Fn2513(m, b+992, b+512, b+496, b+480, 2, b+752)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dl = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dl
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ay
	cn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+992))
	Fn3806(m, b+944, b+464, 101328, 1210184)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cq
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = base.I64_extend_i32_u(R) & 255
	S = 4
	Fn1511(m, b+784, S)
	a = m.M
	cr = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cs
	dn = *(*float64)(unsafe.Add(a, uint32(b)+896))
	g = p + base.I32_trunc_sat_f64_u(dn)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = dm
	bw = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bw)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(co)
	do = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = do
	ct = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(ct)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = a2
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	if T != 0 {
		goto R
	}
	bx = Fn3774(m, 157976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(bx)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	cu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cw
	Fn2020(m, b+784, b+448, 1066472, b+432)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
S:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cy
	Fn1868(m, b+784, b+416)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dp = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dp
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aA
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aB
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aC
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	cz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aC
	cB = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cD
	Fn621(m, b+784, bA, b+400, b+384, b+368, b+352)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
K:
	if ap == 0 {
		goto m
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ce
	bn = Fn3680(m, b+576)
	a = m.M
	if bn == 0 {
		goto m
	}
	goto l
M:
	if base.F64_ge(i, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto N
	}
T:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
U:
	B = base.I64_extend_i32_u(N) | -2212217395085312
	goto n
L:
	aq = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aq) {
		goto V
	}
	ar = aq
W:
	B = ar
	goto n
V:
	ar = 9221120237041090560
	goto W
p:
	bq = 0
	K = Fn3674(m, bq, 4)
	a = m.M
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	u = K + br
	as = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(i, float64(0))
	if uint64(as) < 4294967296 {
		goto X
	}
	L = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = L
	N = K
	goto U
X:
	L = 1
	goto Y
P:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto Q
	}
Z:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	Q = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
aa:
	C = base.I64_extend_i32_u(Q) | -2212217395085312
	goto o
O:
	at = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(at) {
		goto ab
	}
	au = at
ac:
	C = au
	goto o
ab:
	au = 9221120237041090560
	goto ac
q:
	bs = 0
	O = Fn3674(m, bs, 4)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	v = O + bt
	av = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(j, float64(0))
	if uint64(av) < 4294967296 {
		goto ad
	}
	P = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = P
	Q = O
	goto aa
ad:
	P = 1
	goto ae
R:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(T)
	goto S
w:
	if w == 6 {
		goto af
	}
	a3 = float64(0)
ag:
	a4 = a3
	goto x
af:
	a3 = float64(1)
	goto ag
y:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	du = *(*float64)(unsafe.Add(a, uint32(x)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+base.I32_trunc_sat_f64_u(du))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(int32(uint32(bO)>>4) & 1)
	goto h
z:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto h
B:
	bL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	o = *(*int64)(unsafe.Add(a, uint32(X+bL)))
	if o == 0 {
		aG = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = aG
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = aG
		goto c
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = o
		goto c
	}
	if o&4398046511104 != 0 {
		Fn3675(m, f+32, o)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto c
i:
	Fn1511(m, b+880, 4)
	a = m.M
	cS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cT
	Fn3806(m, b+864, b+208, 376, 1212488)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cX
	Fn1786(m, b+784, b+192, b+176)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	switch U + -1 {
	case 0:
		goto ah
	default:
	case 3:
		goto ai
	}
aj:
	D = base.I64_extend_i32_u(U)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
r:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = D
	switch V + -1 {
	case 0:
		goto ak
	default:
	case 3:
		goto al
	}
am:
	E = base.I64_extend_i32_u(V)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
s:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	cY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	Fn2513(m, b+992, b+160, b+144, b+128, 2, b+672)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dv
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	dw = *(*float64)(unsafe.Add(a, uint32(b)+992))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	Fn3806(m, b+784, b+112, 101328, 1212560)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+784))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	dy = *(*float64)(unsafe.Add(a, uint32(c)+56))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	ae = 4
	Fn1511(m, b+832, ae)
	a = m.M
	dz = *(*float64)(unsafe.Add(a, uint32(b)+832))
	h = p + base.I32_trunc_sat_f64_u(dz)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(c2)
	bZ = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(bY)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = dw
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = dx
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = dy
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	if af != 0 {
		goto an
	}
	b0 = Fn3774(m, 158480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(b0)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c5
	Fn2020(m, b+784, b+96, 1067552, b+80)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
ao:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	Fn1868(m, b+784, b+64)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dA = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dA
	dB = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dB
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aU
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aV
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	da = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = dd
	Fn621(m, b+784, b3, b+48, b+32, b+16, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
C:
	if aJ == 0 {
		goto j
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cR
	bP = Fn3680(m, b+224)
	a = m.M
	if bP == 0 {
		goto j
	}
	goto i
ai:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto aj
	}
ap:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	aa = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
aq:
	D = base.I64_extend_i32_u(aa) | -2212217395085312
	goto r
ah:
	aK = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(aK) {
		goto ar
	}
	aL = aK
as:
	D = aL
	goto r
ar:
	aL = 9221120237041090560
	goto as
t:
	bS = 0
	Y = Fn3674(m, bS, 4)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Y + bT
	aM = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(k, float64(0))
	if uint64(aM) < 4294967296 {
		goto at
	}
	Z = 2
au:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Z
	aa = Y
	goto aq
at:
	Z = 1
	goto au
al:
	if base.F64_ge(l, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto am
	}
av:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	ad = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
aw:
	E = base.I64_extend_i32_u(ad) | -2212217395085312
	goto s
ak:
	aN = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(aN) {
		goto ax
	}
	aO = aN
ay:
	E = aO
	goto s
ax:
	aO = 9221120237041090560
	goto ay
u:
	bU = 0
	ab = Fn3674(m, bU, 4)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	A = ab + bV
	aP = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(l, float64(0))
	if uint64(aP) < 4294967296 {
		goto az
	}
	ac = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ac
	ad = ab
	goto aw
az:
	ac = 1
	goto aA
an:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(af)
	goto ao
D:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto E
}
func Fn761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var V, b, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, l int32
	var n, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, w, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, o, p, aG, aH, aI, x, aJ int32
	var aK, y, z, aL, aM, A, aN, aO, aP, aQ, B, aR, aS, aT int32
	var c, aU, aV, h, aW, aX, aY, C, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, q, r, bi, bj, D int64
	var E, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, s, bw, bx int64
	var by, bz, bA, bB, bC, bD, t, F, d, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, G, e, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, H, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, i, j, I, J, cj, ck, cl, cm, cn, co, u int64
	var K, L, N, cp, cq, cr, cs, ct, cu, cv, cw, f, cx, cy, cz, cA int64
	var cB, cC, O int64
	var k, cD, P, Q, cE, v, R, cF, S, T, cG, cH, U, cI, cJ, cK float64
	var g float64
	_ = Z
	V = m.G0
	b = V - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(W-(b+1088)) < 131073 {
		goto f
	}
	Fn1427(m, b+1088)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	c = 0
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
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aV
	Fn3806(m, b+3136, b+864, 86328, 1252376)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	h = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	Z = base.B2i32(h != 1)
	if h != 1 {
		goto g
	}
	if base.F64_ne(k, float64(5))&base.F64_ne(k, float64(6)) != 0 {
		goto g
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aX
	Fn3806(m, b+3136, b+848, 147208, 1252448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aY
	cD = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cD
	C = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(C+-1) {
		goto n
	}
	P = *(*float64)(unsafe.Add(a, uint32(l6)))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto h
	}
i:
	b2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b3
	Fn633(m, b+3136, l2, b+624)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b5
	Fn3806(m, b+3136, b+608, 96928, 1253672)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if b6 != 1 {
		goto j
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.F64_ne(cG, float64(9)) != 0 {
		goto j
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b8
	Fn3806(m, b+1024, b+592, 149896, 1253744)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	p = b + 1024
o:
	i = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l6))) = i
	j = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	Fn3806(m, b+1008, b+512, 162680, 1254032)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cm
	Fn2464(m, b+3136, b+496, b+480, b+464)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = co
	Fn3806(m, b+3136, b+448, 163248, 1254104)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = u
	K = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = u
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	x = base.I32_trunc_sat_f64_u(cH)
	L = u & 4294967295
	if L != 7 {
		goto p
	}
	if x == 0 {
		goto k
	}
	g = float64(1)
	f = 2
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = g
q:
	cx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cA
	Fn540(m, b+3136, l2, b+384, b+368)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aQ + l2
	aR = 2
	*(*uint8)(unsafe.Add(a, uint32(B)+1472)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(B)+1464)) = 4607182418800017408
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS == 0 {
		goto r
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cC
s:
	m.G0 = b + 3152
	return
a:
	return
t:
	Fn3694(m, 42, 85048)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if h != 1 {
		goto u
	}
	if base.F64_eq(k, float64(4)) != 0 {
		goto d
	}
u:
	if h != 1 {
		goto b
	}
	if base.F64_ne(k, float64(27)) != 0 {
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	Fn540(m, b+3136, l2, b+352, b+336)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bt
	Fn3806(m, b+1056, b+320, 86568, 1254320)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	Fn756(m, b+3136, b+304)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	s = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = v
	if 1 < uint64(s+-1) {
		goto v
	}
	R = float64(0)
	if base.F64_gt(v, R)|base.F64_lt(v, R) == 1 {
		goto l
	}
b:
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bD
	Fn3806(m, b+3136, b+256, 146088, 1254464)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = t
	F = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = F
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l5))) = F
	if base.I32_wrap_i64(t) != 7 {
		goto w
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cF) == 0 {
		goto d
	}
w:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[31]))
	at = Fn3674(m, ar, 6)
	a = m.M
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	w = at + au
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 776
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	Fn761(m, b+3136, b+240, l2, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	Fn3806(m, b+3136, b+128, 149136, 1254536)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	G = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = G
	*(*float64)(unsafe.Add(a, uint32(l5))) = S
	if base.I32_wrap_i64(G) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto d
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	bS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bZ
	Fn761(m, b+3136, b+112, l2, b+96, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	Fn3806(m, b+3136, b, 149136, 1254608)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	H = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(l5))) = T
	if base.I32_wrap_i64(H) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto e
	}
	goto d
h:
	a1 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a2
	Fn633(m, b+3136, l2, b+816)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a4
	Fn3806(m, b+3136, b+800, 96928, 1253240)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if a5 != 1 {
		goto m
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.F64_ne(cE, float64(9)) != 0 {
		goto m
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a7
	Fn3806(m, b+1024, b+784, 149896, 1253312)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = b + 1024
x:
	q = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = q
	r = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	Fn3806(m, b+1008, b+704, 162664, 1253600)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bj
	D = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bn
	Fn2469(m, b+1056, b+688, b+672, b+656, b+640)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto q
n:
	if C == 0 {
		goto i
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a0
	ab = Fn3680(m, b+832)
	a = m.M
	if ab == 0 {
		goto i
	}
	goto h
m:
	a8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a9
	Fn3806(m, b+1024, b+768, 156192, 1253384)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bb
	ag = Fn3786(m, b+752, 161640, 4)
	a = m.M
	if ag == 0 {
		l = l7
		goto y
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bd
	Fn3806(m, b+992, b+736, 156784, 1253456)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bf
	Fn3806(m, b+976, b+720, 149896, 1253528)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = b + 976
y:
	bg = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bh
	n = b + 1008
	goto x
l:
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bz
	Fn3806(m, b+1040, b+272, 147208, 1254392)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l7))) = bB
	goto b
v:
	if s == 0 {
		goto b
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bx
	ao = Fn3680(m, b+288)
	a = m.M
	if ao == 0 {
		goto b
	}
	goto l
j:
	b9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ca
	Fn3806(m, b+1024, b+576, 156192, 1253816)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cc
	aD = Fn3786(m, b+560, 161640, 4)
	a = m.M
	if aD == 0 {
		o = l7
		goto z
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ce
	Fn3806(m, b+992, b+544, 156784, 1253888)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cg
	Fn3806(m, b+976, b+528, 149896, 1253960)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	o = b + 976
z:
	ch = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ci
	p = b + 1008
	goto o
k:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cq
	Fn3806(m, b+3136, b+432, 154288, 1254176)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	y = 0
	z = base.B2i32(aK != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cI) != y)
	if z == y {
		goto A
	}
	g = base.F64_convert_i32_u(z)
	f = 2
	goto c
p:
	U = float64(1)
	N = 2
	if L != 0 {
		g = U
		f = N
		goto c
	}
	if x != 0 {
		g = U
		f = N
		goto c
	}
	goto k
A:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	A = aM + l2
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(A)+3696)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cr
	cJ = *(*float64)(unsafe.Add(a, uint32(A)+3688))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cJ
	aN = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if aN == aL {
		goto t
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cv
	Fn1559(m, b+3136, b+416, 154288, b+400, 1254248, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	g = cK
	f = cw
	goto c
r:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto s
}
func Fn1048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a9, b, ba, bb, f, O, P, C, t, bc, bd, be, bf, j, bg, u int32
	var Q, R, bh, S, bi, T, U, bj, k, q, bk, bl, bm, bn, V, bo int32
	var bp, D, bq, br, W, g, X, bs, bt, bu, bv, Y, E, d, Z, bw int32
	var bx, aa, by, bz, F, bA, bB, bC, ab, bD, h, v, bE, ac, bF, bG int32
	var bH, bI, bJ, bK, bL, ad, bM, bN, ae, af, ag, G, w, bO, bP, bQ int32
	var bR, r, bS, ah, bT, ai, bU, aj, bV, ak, bW, al, am, an, bX, ao int32
	var ap, aq, bY, bZ, x, ar, s, b0, as, b1, b2, b3, b4, b5, e, at int32
	var H, b6, b7, b8, b9, ca int32
	var c, au, av, aw, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, y, ax int64
	var cl, cm, cn, ay, az, co, cp, cq, cr, cs, ct, aA, cu, cv, cw, n int64
	var cx, I, aB, cy, cz, aC, cA, cB, J, o, aD, aE, cC, cD, l, aF int64
	var cE, cF, aG, cG, cH, aH, aI, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, aJ, cS, cT, cU, cV, cW, cX, cY, aK, aL, cZ, c0, c1, c2, K int64
	var c3, c4, aM, c5, c6, c7, c8, c9, da, db, z, aN, dc, dd, de, df int64
	var dg, aO, dh, di, dj, dk, aP, dl, dm, dn, A, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, aQ, p, aR, dx, dy, dz, dA, dB, dC int64
	var dD, aS, aT, aU, aV, aW, dE, dF, dG, dH, aX, dI, aY, L, dJ, aZ float64
	var a0, i, dK, a1, a2, dL, N, a3, a4, dM, dN, a5, a6, a7, a8, dO float64
	var B, dP, dQ, dR float64
	_, _, _ = bq, b4, b9
	a9 = m.G0
	b = a9 - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ba-(b+1024)) < 131073 {
		goto m
	}
	Fn1427(m, b+1024)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
m:
	c = 0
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[27]))))
	C = O * 12
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	bc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29])))
	if uint32(bc) <= uint32(t) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28]))) = t + P
	bd = *(*int32)(unsafe.Add(a, _consts[30]))
	be = 37
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(t)>>4)))) = uint8(be)
	j = t
v:
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bg+j))) = l1
	u = j + 32
	Q = 0
w:
	R = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	S = bh + u
	*(*uint8)(unsafe.Add(a, uint32(S+-16))) = uint8(R)
	au = 0
	*(*int64)(unsafe.Add(a, uint32(S+-24))) = au
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bi + u
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(T+-8))) = au
	U = Q + 2
	if 2 != U {
		u = u + 32
		Q = U
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bj+j)+4)) = 2
	k = f + j
	dD = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = dD
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(av)
	q = base.I32_wrap_i64(av)
	if uint32(q) < 3 {
		goto x
	}
	Fn3723(m, j)
	a = m.M
x:
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aw+-1) {
		goto y
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l3)))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto n
	}
g:
	if q != 33 {
		goto z
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ci
	Fn1896(m, b+832, b+656)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ck
	bm = Fn3786(m, b+640, 26696, 8)
	a = m.M
	aW = base.F64_convert_i32_s(bm)
A:
	if base.F64_eq(aW, float64(0)) != 0 {
		goto h
	}
B:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	V = f + bn
	dE = *(*float64)(unsafe.Add(a, uint32(V)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dE
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = y
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cn
	Fn2464(m, b+992, b+624, b+608, b+592)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ay
	az = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1000)))
	if az == 72 {
		goto C
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cp
	Fn1507(m, b+976, b+576)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cr
	D = b + 560
	bq = 0
	br = m.G0
	W = 48
	g = br - W
	m.G0 = g
	dF = *(*float64)(unsafe.Add(a, uint32(D)))
	cs = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ct
	X = base.I32_trunc_sat_f64_u(dF)
	Fn3771(m, X, 4, g+16)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, _consts[32]))
	bt = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(bs - bt)
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aA
	cu = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = cu
	Fn3771(m, X, 5, g)
	a = m.M
	cv = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, _consts[48])) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, _consts[49])) = cw
	m.G0 = g + W
C:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[31]))
	dG = *(*float64)(unsafe.Add(a, uint32(b)+992))
	Y = base.I32_trunc_sat_f64_u(dG)
	E = f + Y
	d = bu
b:
	if az != 72 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if Z <= d {
		goto i
	}
	if uint32(Z) <= uint32(d) {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bw) <= uint32(d) {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = *(*int64)(unsafe.Add(a, uint32(f+bx+d<<3)))
	if n == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(n) {
		goto E
	}
	l = 1
	h = d + 1
	i = base.F64_reinterpret_i64(n)
d:
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = i
	v = base.I32_wrap_i64(l)
	if uint32(v) < 3 {
		goto F
	}
	Fn3723(m, j)
	a = m.M
F:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = f + bE
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aF
	dK = *(*float64)(unsafe.Add(a, uint32(ac)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dK
	if aF != 6 {
		goto G
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cF
	Fn1927(m, b+768, b+400)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(aG+-1) {
		goto H
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto o
	}
p:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cZ
	Fn2464(m, b+3072, b+288, b+272, b+256)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
q:
	K = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	N = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = K
	if 1 < uint64(K+-1) {
		goto I
	}
	a3 = float64(0)
	if base.F64_gt(N, a3)|base.F64_lt(N, a3) == 1 {
		d = h
		goto b
	}
r:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if l != 1 {
		goto J
	}
	if aM != 1 {
		goto e
	}
	if base.F64_eq(i, a4) != 0 {
		d = h
		goto b
	}
e:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = f + bN
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c9
	dM = *(*float64)(unsafe.Add(a, uint32(ae)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dM
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = db
	af = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[27]))))
	G = af * 12
	w = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	bO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	if uint32(bO) <= uint32(w) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[28]))) = w + ag
	bP = *(*int32)(unsafe.Add(a, _consts[30]))
	bQ = 37
	*(*uint8)(unsafe.Add(a, uint32(bP+int32(uint32(w)>>4)))) = uint8(bQ)
	r = w
L:
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bS+r))) = j
	ah = 0
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bT + r + ah
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+16)) = uint8(ah)
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bU+r)+4)) = 1
	aj = f + r
	*(*uint8)(unsafe.Add(a, uint32(aj)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(aj)+8)) = i
	bV = 0
	ak = Fn3674(m, bV, 6)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	al = ak + bW
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 5
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	an = f + am
	dN = *(*float64)(unsafe.Add(a, uint32(an)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(am)
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(an)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	dc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dg
	Fn2469(m, l5, b+192, b+176, b+160, b+144)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aO+-1) {
		goto M
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a6 = float64(0)
	ao = base.F64_gt(a5, a6) | base.F64_lt(a5, a6)
	if ao != 0 {
		goto s
	}
	if ao != 0 {
		goto N
	}
	a7 = float64(1)
O:
	B = a7
	x = 2
j:
	ar = 2
	Fn1511(m, b+864, ar)
	a = m.M
	dP = *(*float64)(unsafe.Add(a, uint32(b)+864))
	s = f + base.I32_trunc_sat_f64_u(dP)
	b0 = 6
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = B
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = base.F64_convert_i32_u(ak)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	if as != 0 {
		goto P
	}
	b1 = Fn3774(m, 84032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(b1)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	dl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	Fn2020(m, b+3072, b+96, 1052288, b+80)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
Q:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = A
	do = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dv
	Fn3633(m, b+3072, b+64, b+48, b+32, b+16, b)
	a = m.M
	b3 = m.ExcPending
	if b3 == 0 {
		d = h
		goto b
	}
a:
	return
u:
	bf = Fn3696(m, P, 37)
	a = m.M
	j = bf
	goto v
h:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dC
	m.G0 = b + 3088
	return
n:
	if q != 33 {
		goto R
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ce
	Fn1896(m, b+848, b+688)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cg
	bl = Fn3786(m, b+672, 26712, 6)
	a = m.M
	aU = base.F64_convert_i32_s(bl)
S:
	if base.F64_ne(aU, float64(0)) != 0 {
		goto B
	}
	goto g
y:
	if aw == 0 {
		goto g
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cc
	bk = Fn3680(m, b+704)
	a = m.M
	if bk == 0 {
		goto g
	}
	goto n
R:
	aU = base.F64_convert_i32_u(base.B2i32(2 < uint32(q&-5)) & base.B2i32(q&-129 != 67))
	goto S
z:
	if q == 6 {
		goto T
	}
	aV = float64(0)
U:
	aW = aV
	goto A
T:
	aV = float64(1)
	goto U
i:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if dw != 0 {
		goto V
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(dQ) == 0 {
		goto h
	}
V:
	b4 = 0
	b5 = m.G0
	e = b5 - 16
	m.G0 = e
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	dR = *(*float64)(unsafe.Add(a, _consts[49]))
	H = at + base.I32_trunc_sat_f64_u(dR)
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(b6) < 5 {
		goto W
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if 4 < uint32(b7) {
		goto X
	}
W:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(e))) = aQ
f:
	b9 = 0
	dx = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[48])) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[49])) = dy
	m.G0 = e + 16
	dz = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dA
	Fn1589(m, b+3072, b+512)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto h
D:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cB
	Fn1681(m, b+3072, b+544)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	L = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+976))
	F = f + base.I32_trunc_sat_f64_u(dJ)
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bA) < 3 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bB) <= 2 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	o = *(*int64)(unsafe.Add(a, uint32(f+bC)+16))
	if o == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(o) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = o
l:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(aE+-1) {
		goto Z
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+784))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) != 1 {
		l = J
		h = d
		i = L
		goto d
	}
	goto i
t:
	l = aC
	h = d + 1
	i = aY
	goto d
c:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(Y)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	cy = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cy
	Fn2157(m, b+3072, b+496, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	dI = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	aC = cz
	aY = dI
	goto t
E:
	if n&4398046511104 == 0 {
		goto aa
	}
	aa = b + 3072
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	dH = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	I = cx
	aX = dH
ab:
	if base.I32_wrap_i64(I) != 0 {
		aC = I
		aY = aX
		goto t
	}
	goto c
aa:
	I = int64(uint64(n)>>43) & 255
	aX = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto ab
k:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aD
	goto l
Y:
	if o&4398046511104 != 0 {
		ab = b + 784
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto l
Z:
	if aE == 0 {
		l = J
		h = d
		i = L
		goto d
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cD
	bD = Fn3680(m, b+528)
	a = m.M
	if bD != 0 {
		goto i
	}
	l = J
	h = d
	i = L
	goto d
G:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cR
	Fn3806(m, b+3072, b+480, 84024, 1668680)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dL
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	cS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cY
	Fn2469(m, b+3072, b+464, b+448, b+432, b+416)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto q
o:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	Fn3806(m, b+912, b+368, 84024, 1086848)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cM
	Fn2469(m, b+3072, b+352, b+336, b+320, b+304)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto q
H:
	if aG == 0 {
		goto p
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cH
	bF = Fn3680(m, b+384)
	a = m.M
	if bF == 0 {
		goto p
	}
	goto o
I:
	if K == 0 {
		goto r
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c4
	bL = Fn3680(m, b+240)
	a = m.M
	if bL != 0 {
		d = h
		goto b
	}
	goto r
J:
	ad = base.I32_wrap_i64(aM)
	if v&-129 != 67 {
		goto ac
	}
	if ad&-129 == 67 {
		goto ad
	}
ac:
	if v != ad {
		goto e
	}
	if base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(a4) {
		d = h
		goto b
	}
	goto e
ad:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c8
	bM = Fn3787(m, b+224, b+208)
	a = m.M
	if bM != 0 {
		d = h
		goto b
	}
	goto e
K:
	bR = Fn3696(m, ag, 37)
	a = m.M
	r = bR
	goto L
s:
	dj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dk
	Fn3806(m, b+3072, b+112, 3104, 1086920)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3080)))
	dO = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	B = dO
	x = bZ
	goto j
M:
	ap = 2
	if base.B2i32(aO == 0) == 0 {
		goto ae
	}
	B = float64(1)
	x = ap
	goto j
N:
	a7 = float64(0)
	goto O
ae:
	dh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = di
	aq = Fn3680(m, b+128)
	a = m.M
	if aq != 0 {
		goto s
	}
	if aq != 0 {
		goto af
	}
	a8 = float64(1)
ag:
	B = a8
	x = ap
	goto j
af:
	a8 = float64(0)
	goto ag
P:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(as)
	goto Q
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	p = *(*int64)(unsafe.Add(a, uint32(at+b8)+32))
	if p == 0 {
		aR = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = aR
		*(*int64)(unsafe.Add(a, uint32(e))) = aR
		goto f
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = p
		goto f
	}
	if p&4398046511104 != 0 {
		Fn3675(m, e, p)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto f
}
func Fn1095(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, b, as, at, e, c, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var f, g, h, i, a2, a3, j, k, a4, a5, l, n, a6, a7, o, p int64
	var a8, a9, q, r, ba, bb, s, t, bc, bd, u, v, be, bf, w, x int64
	var bg, bh, y, z, bi, bj, A, B, bk, bl, C, D, bm, bn, E, F int64
	var bo, bp, G, H, bq, br, I, J, bs, bt, K, L, bu, bv, N, O int64
	var bw, bx, P, Q, by, bz, R, S, bA, bB, T, U, bC, bD, V, W int64
	var bE, bF, X, Y, bG, bH, Z, aa, bI, bJ, ab, ac, bK, bL, ad, ae int64
	var bM, bN, af, ag, bO, bP, ah, ai, bQ, bR, aj, ak, bS, bT, bU, al int64
	var am, bV, bW, bX, bY, bZ, b0, an, ao, b1, b2, b3, b4, b5, ap, aq int64
	var b6, b7 int64
	var d, b8, b9 float64
	_, _ = au, av
	ar = m.G0
	b = ar - 3584
	m.G0 = b
	if 33030144 <= uint32(b+1536) {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(as-(b+1536)) < 131073 {
		goto h
	}
	Fn1427(m, b+1536)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = f
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g != 1 {
		goto i
	}
	if base.F64_eq(d, float64(1)) != 0 {
		goto b
	}
	if base.F64_eq(d, float64(2)) != 0 {
		goto b
	}
	if base.F64_eq(d, float64(4)) != 0 {
		goto b
	}
	if base.F64_ne(d, float64(8)) != 0 {
		goto g
	}
b:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b5 != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	b9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(b9, float64(250))
c:
	m.G0 = b + 3584
	return
d:
	return
g:
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = h
	i = 4634204016564240384
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h
	aw = Fn3804(m, b+992, b+976)
	a = m.M
	if aw != 0 {
		goto b
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = j
	k = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = k
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = j
	ax = Fn3804(m, b+960, b+944)
	a = m.M
	if ax != 0 {
		goto a
	}
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = l
	n = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = n
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	ay = Fn3804(m, b+928, b+912)
	a = m.M
	if ay != 0 {
		goto a
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = o
	p = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = p
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	az = Fn3804(m, b+896, b+880)
	a = m.M
	if az != 0 {
		goto a
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = q
	r = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = r
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	aA = Fn3804(m, b+864, b+848)
	a = m.M
	if aA != 0 {
		goto a
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = s
	t = 4647714815446351872
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = t
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	aB = Fn3804(m, b+832, b+816)
	a = m.M
	if aB != 0 {
		goto a
	}
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = u
	v = 4652218415073722368
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = v
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = u
	aC = Fn3804(m, b+800, b+784)
	a = m.M
	if aC != 0 {
		goto a
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = w
	x = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = x
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = w
	aD = Fn3804(m, b+768, b+752)
	a = m.M
	if aD != 0 {
		goto a
	}
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = y
	z = 4661225614328463360
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = z
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = y
	aE = Fn3804(m, b+736, b+720)
	a = m.M
	if aE != 0 {
		goto a
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = A
	B = 4665729213955833856
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = B
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	aF = Fn3804(m, b+704, b+688)
	a = m.M
	if aF != 0 {
		goto a
	}
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = C
	D = 4670232813583204352
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = D
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	aG = Fn3804(m, b+672, b+656)
	a = m.M
	if aG != 0 {
		goto a
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = E
	F = 4674736413210574848
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = F
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	aH = Fn3804(m, b+640, b+624)
	a = m.M
	if aH != 0 {
		goto a
	}
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = G
	H = 4679240012837945344
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = H
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	aI = Fn3804(m, b+608, b+592)
	a = m.M
	if aI != 0 {
		goto a
	}
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = I
	J = 4683743612465315840
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = J
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	aJ = Fn3804(m, b+576, b+560)
	a = m.M
	if aJ != 0 {
		goto a
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = K
	L = 4688247212092686336
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = L
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	aK = Fn3804(m, b+544, b+528)
	a = m.M
	if aK != 0 {
		goto a
	}
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = N
	O = 4692750811720056832
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = O
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	aL = Fn3804(m, b+512, b+496)
	a = m.M
	if aL != 0 {
		goto a
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = P
	Q = 4697254411347427328
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Q
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	aM = Fn3804(m, b+480, b+464)
	a = m.M
	if aM != 0 {
		goto a
	}
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = R
	S = 4701758010974797824
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = S
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = R
	aN = Fn3804(m, b+448, b+432)
	a = m.M
	if aN != 0 {
		goto a
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = T
	U = 4706261610602168320
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = U
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	aO = Fn3804(m, b+384, b+368)
	a = m.M
	if aO != 0 {
		goto e
	}
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = V
	W = 4710765210229538816
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = W
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	aP = Fn3804(m, b+352, b+336)
	a = m.M
	if aP != 0 {
		goto e
	}
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = X
	Y = 4715268809856909312
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Y
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	aQ = Fn3804(m, b+320, b+304)
	a = m.M
	if aQ != 0 {
		goto e
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Z
	aa = 4719772409484279808
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aa
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aR = Fn3804(m, b+288, b+272)
	a = m.M
	if aR != 0 {
		goto e
	}
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ab
	ac = 4724276009111650304
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ac
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	aS = Fn3804(m, b+256, b+240)
	a = m.M
	if aS != 0 {
		goto f
	}
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ad
	ae = 4728779608739020800
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ae
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	aT = Fn3804(m, b+224, b+208)
	a = m.M
	if aT != 0 {
		goto f
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = af
	ag = 4733283208366391296
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ag
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	aU = Fn3804(m, b+192, b+176)
	a = m.M
	if aU != 0 {
		goto f
	}
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ah
	ai = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ai
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	aV = Fn3804(m, b+160, b+144)
	a = m.M
	if aV != 0 {
		goto f
	}
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aj
	ak = 4742290407621132288
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ak
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	aW = Fn3804(m, b+128, b+112)
	a = m.M
	if aW == 0 {
		goto k
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto c
i:
	e = base.I32_trunc_sat_f64_u(d)
	c = base.I32_wrap_i64(g)
	au = base.B2i32(c != 1)
	if c != 1 {
		goto l
	}
	if e == 1 {
		goto b
	}
l:
	if c != 1 {
		goto m
	}
	if e == 2 {
		goto b
	}
m:
	av = base.B2i32(c != 1)
	if c != 1 {
		goto n
	}
	if e == 4 {
		goto b
	}
n:
	if c != 1 {
		goto g
	}
	if e == 8 {
		goto b
	}
	goto g
k:
	bX = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	Fn3806(m, b+1520, b+96, 84560, 1168856)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	Fn3806(m, b+1504, b+80, 84576, 1168928)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto d
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = an
	ao = 4684338448255942656
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	Fn2464(m, b+1008, b+64, b+48, b+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto c
a:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bU == 1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(b8, float64(5000))
		goto c
	}
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = al
	am = 4662219572839972864
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = am
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	Fn1974(m, l0, b+416, b+400)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	goto c
j:
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ap
	aq = 4643000109586448384
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aq
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn1974(m, l0, b+16, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn1106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aB, b, aC, aD, aE, aF, aG, aH, aI, f, aJ, aK, aL, t, u, aM int32
	var v, w, x, aN, aO, aP, y, z, A, aQ, B, C, D, aR, aS, aT int32
	var E, F, G, aU, H, I, J, aV, aW, K, L, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl int32
	var c, bm, bn, bo, bp, bq, br, bs, bt, N, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, O, P, Q int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, l, cb, R, cc, cd, ce, cf, cg int64
	var ch, S, ci, cj, ck, T, U, cl, cm, V, W, cn, co, cp, cq, cr int64
	var cs, ct, cu, X, cv, cw, cx, cy, cz, cA, Y, cB, cC, Z, cD, cE int64
	var cF, aa, ab, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, ac int64
	var cS, ad, cT, cU, cV, cW, ae, af, cX, cY, cZ, c0, c1, c2, ag, ah int64
	var d, ai, aj, c3, c4 int64
	var c5, ak, c6, e, al, n, am, g, an, o, ao, ap, h, aq, p, ar float64
	var i, as, q, at, au, j, av, r, aw, k, ax, s, ay, az, aA, c7 float64
	var c8 float64
	aB = m.G0
	b = aB - 3040
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aC-(b+992)) < 131073 {
		goto d
	}
	Fn1427(m, b+992)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	c = 0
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
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE == 7 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 4607182418800017408
i:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bp
	Fn3806(m, b+944, b+720, 159640, 1576520)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if aG == 0 {
		goto j
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bt
	Fn1559(m, b+928, b+704, 159640, b+688, 1576592, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
k:
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	f = aI + l1
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))) = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(l1)
	N = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = N
	ak = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = ak
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bv
	Fn3806(m, b+864, b+672, 148216, 1576664)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bx
	if N == 1 {
		e = ak
		goto l
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bz
	Fn1523(m, b+864, b+656)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	e = c6
l:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
n:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if bA == 1 {
		v = b + 944
		goto o
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bC
	Fn1523(m, b+848, b+640)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	v = b + 848
o:
	g = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
q:
	ap = base.F64_convert_i32_s(x | u)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))) = ap
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bG
	Fn3806(m, b+960, b+624, 148232, 1576736)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if bH == 1 {
		y = b + 976
		goto r
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bJ
	Fn1523(m, b+864, b+608)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	y = b + 864
r:
	h = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
t:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if bK == 1 {
		B = b + 960
		goto u
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bM
	Fn1523(m, b+848, b+592)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	B = b + 848
u:
	i = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
w:
	O = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	if D&A != 0 {
		goto e
	}
	if O != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(au) == 0 {
		goto y
	}
x:
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Q
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Q
	Fn1104(m, b+864, l1, b+576, b+560, b+544, b+528)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	Fn3806(m, b+864, b+512, 148232, 1576808)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if bZ == 1 {
		E = b + 944
		goto z
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b1
	Fn1523(m, b+864, b+496)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	E = b + 864
z:
	j = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
B:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if b2 == 1 {
		H = b + 928
		goto C
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b4
	Fn1523(m, b+848, b+480)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	H = b + 848
C:
	k = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
E:
	if J&G != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 3040
	return
a:
	return
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	ai = 4686692227773104128
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	Fn1509(m, b+816, b+400, b+384, b+368, b+352)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c4
	Fn3692(m, b+336)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn3694(m, 42, 85048)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn3694(m, 42, 85048)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn3694(m, 42, 85048)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn3694(m, 42, 85048)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn3694(m, 42, 85048)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3694(m, 42, 85048)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	c5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(c5) == 0 {
		goto k
	}
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		t = 0
		goto K
	}
	al = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), al)), e)
	if base.F64_lt(n, float64(0)) != 0 {
		goto L
	}
	am = n
M:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(am))
K:
	u = t
	goto n
L:
	am = base.F64_add(n, al)
	goto M
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		w = 0
		goto N
	}
	an = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), an)), g)
	if base.F64_lt(o, float64(0)) != 0 {
		goto O
	}
	ao = o
P:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ao))
N:
	x = w
	goto q
O:
	ao = base.F64_add(o, an)
	goto P
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		z = 0
		goto Q
	}
	aq = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aq)), h)
	if base.F64_lt(p, float64(0)) != 0 {
		goto R
	}
	ar = p
S:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
Q:
	A = z
	goto t
R:
	ar = base.F64_add(p, aq)
	goto S
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		C = 0
		goto T
	}
	as = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), as)), i)
	if base.F64_lt(q, float64(0)) != 0 {
		goto U
	}
	at = q
V:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(at))
T:
	D = C
	goto w
U:
	at = base.F64_add(q, as)
	goto V
e:
	if O != 7 {
		goto W
	}
	if base.I32_trunc_sat_f64_u(au) == 0 {
		goto c
	}
W:
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b6
	Fn3806(m, b+976, b+464, 146088, 1576880)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ca
	Fn3806(m, b+864, b+448, 146088, 1576952)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = l
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cb
	az = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+944))
	R = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if R != 1 {
		goto X
	}
	if l != 1 {
		goto b
	}
	if base.F64_ne(az, aA) != 0 {
		goto b
	}
c:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ch
	Fn3806(m, b+864, b+320, 146088, 1577024)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = S
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ci
	if base.I32_wrap_i64(S) != 7 {
		goto Y
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(c7) == 0 {
		goto g
	}
Y:
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ck
	Fn3806(m, b+864, b+304, 146088, 1577096)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = U
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l2))) = U
	cl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cm
	Fn3806(m, b+864, b+288, 150192, 1577168)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = W
	cn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	Fn1154(m, l4, l1, b+272, b+256)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a2 == 0 {
		goto J
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cs
	Fn1559(m, b+864, b+240, 146088, b+224, 1577240, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cu
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if X == 0 {
		goto I
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cy
	Fn1559(m, b+864, b+208, 5712, b+192, 1577312, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cA
	Y = X
Z:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cC
	Fn3806(m, b+864, b+176, 149136, 1577384)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Z
	cD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cD
	if base.I32_wrap_i64(Z) != 7 {
		goto aa
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.I32_trunc_sat_f64_u(c8) == 0 {
		goto ab
	}
aa:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cF
	Fn3806(m, b+864, b+160, 149136, 1577456)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ab
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l2))) = ab
	cG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cJ
	Fn3806(m, b+912, b+144, 150192, 1577528)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cN
	Fn1154(m, b+896, l1, b+128, b+112)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if a9 == 0 {
		goto H
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cR
	Fn1559(m, b+880, b+96, 149136, b+80, 1577600, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ac
	cS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cS
	ad = ac & 4294967295
	if ad == 0 {
		goto G
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	Fn1559(m, b+864, b+64, 5712, b+48, 1577672, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Y = ad
	goto Z
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		F = 0
		goto ac
	}
	av = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), av)), j)
	if base.F64_lt(r, float64(0)) != 0 {
		goto ad
	}
	aw = r
ae:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aw))
ac:
	G = F
	goto B
ad:
	aw = base.F64_add(r, av)
	goto ae
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		I = 0
		goto af
	}
	ax = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), ax)), k)
	if base.F64_lt(s, float64(0)) != 0 {
		goto ag
	}
	ay = s
ah:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
af:
	J = I
	goto E
ag:
	ay = base.F64_add(s, ax)
	goto ah
X:
	K = base.I32_wrap_i64(l)
	L = base.I32_wrap_i64(R)
	if L&-129 != 67 {
		goto ai
	}
	if K&-129 == 67 {
		goto aj
	}
ai:
	if L != K {
		goto b
	}
	if base.I32_trunc_sat_f64_u(az) == base.I32_trunc_sat_f64_u(aA) {
		goto c
	}
	goto b
aj:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cf
	aX = Fn3787(m, b+432, b+416)
	a = m.M
	if aX == 0 {
		goto b
	}
	goto c
g:
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c2
	Fn3806(m, b+864, b, 146088, 1577816)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto f
ab:
	if base.I32_wrap_i64(Y) == 0 {
		goto F
	}
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ae
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = af
	cX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX
	Fn1559(m, b+864, b+32, 149136, b+16, 1577744, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c0
	goto g
}
func Fn1475(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, aH, b, L, N, l, c, n, o, O, aI, aJ, aK, aL, aM, aN int32
	var P, aO, aP, Q, R, B, w, aQ, aR, aS, aT, e, aU, S, x, T int32
	var aV, f, U, k, aW, aX, aY, aZ, a0, a1, a2, V, W, C, y, a3 int32
	var a4, a5, u, z, X, a6, a7, Y, Z, aa, a8, a9, ab, D, E, v int32
	var ac, ba, bb, ad, bc, ae, bd, af, ag, i, j, g, h, ah, be, bf int32
	var bg, ai, bh, aj, F, bi, bj, bk, ak, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, al, am, G, an, ao, bx, H, by, bz, bA, bB int32
	var bC int32
	var d, I, bD, ap, bE, bF, bG, bH, bI, bJ, aq, r, bK, bL, bM, ar int64
	var bN, bO, bP, bQ, bR, bS, as, at, bT, bU, au, bV, bW, bX, bY, bZ int64
	var b0, b1, av, b2, b3, b4, aw, b5, b6, b7, b8, b9, J, ax, p, ca int64
	var cb, cc, cd, q, K, ce, cf, ay, cg, ch, az, ci, cj, ck, aA, aB int64
	var A, cl, cm, aC, aD, cn, co, cp, cq, cr, cs, ct, cu, aE, aF, cv int64
	var cw, cx, aG int64
	var cy, cz, cA, s, cB, cC, cD, cE float64
	_, _, _, _, _ = a7, a9, ba, bl, bt
	t = 0
	aH = m.G0
	b = aH - 5040
	m.G0 = b
	L = 33030144
	N = -1
	l = t
	c = t
	n = t
	o = t
	O = t
o:
	if N == 1 {
		i = l
		j = c
		g = n
		h = o
		ah = O
		goto e
	}
	if uint32(L) <= uint32(b+896) {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aI-(b+896)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = o
	Fn1427(m, b+896)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = I
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bD
	if I == 1 {
		goto p
	}
	if base.I32_wrap_i64(I) == 1 {
		goto g
	}
q:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if ap == 1 {
		goto r
	}
	if base.I32_wrap_i64(ap) == 1 {
		goto h
	}
s:
	P = 0
	aO = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = P
	if aO == P {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = o
	Fn1426(m, b+656)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, _consts[60])) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, _consts[61])) = bL
t:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = o
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[27]))))
	B = Q * 12
	w = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[29])))
	if uint32(aQ) <= uint32(w) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28]))) = w + R
	aR = *(*int32)(unsafe.Add(a, _consts[30]))
	aS = 72
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(w)>>4)))) = uint8(aS)
	e = w
v:
	aU = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	x = S + e
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	T = e + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, S+T, int32(0), int32(32))
	aV = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f+e))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(e)
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cA = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	k = b + 840
	s = float64(0)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = s
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ar
	if bM != ar {
		goto x
	}
	if base.F64_lt(s, cA) != 0 {
		goto i
	}
y:
	a7 = 0
	Y = *(*int32)(unsafe.Add(a, _consts[32]))
	Z = Y + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = Z
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	cC = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = J
	aa = b + 760
	a8 = *(*int32)(unsafe.Add(a, _consts[33]))
	if Y < a8 {
		ae = Z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e
	a9 = 0
	ab = *(*int32)(unsafe.Add(a, _consts[32]))
	D = *(*int32)(unsafe.Add(a, _consts[33]))
	if ab <= D {
		ac = D
		goto z
	}
	E = D
A:
	if E != 0 {
		goto B
	}
	v = 8
C:
	if v < ab {
		E = v
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = v
	ac = v
z:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[34]))
	ad = Fn1423(m, bb, ac*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = ad
	if ad != 0 {
		goto D
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	m.G0 = b + 5040
	return
b:
	goto E
a:
	bw = int32(m.ExcTag)
	cx = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bw == 0 {
		goto F
	}
	m.ExcPending = 1
G:
	return
e:
	if ah != 0 {
		goto H
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(L) <= uint32(b+2976) {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(be-(b+2976)) < 131073 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	Fn1427(m, b+2976)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
k:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ax
	bg = *(*int32)(unsafe.Add(a, _consts[63]))
	ai = base.I32_trunc_sat_f64_u(cD)
	if uint32(bg) <= uint32(ai) {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, _consts[64]))
	p = *(*int64)(unsafe.Add(a, uint32(bh+ai<<3)))
	if p == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(p) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = p
m:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cb
l:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cd
	F = g + h
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if bi == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bj == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q = *(*int64)(unsafe.Add(a, uint32(g+bk)))
	if q == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(q) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
d:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ch
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if bo != 0 {
		goto K
	}
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = base.F64_convert_i32_u(h)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	ci = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	Fn2157(m, b+832, b+152, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
K:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ck
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	cl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn1930(m, b+552, b+136, b+120, b+104)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	cn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	Fn2068(m, b+800, b+88, b+72, b+56)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	cr = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	Fn1433(m, b+504, b+40)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bu + -1
	ct = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cu
L:
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	cv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	Fn1434(m, b+448, b+24, b+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = o
	Fn1474(m, b+736)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
p:
	cy = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_ne(cy, float64(-2)) != 0 {
		goto q
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = o
	bE = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	Fn3806(m, b+864, b+424, 82000, 1051560)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = o
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bJ
	Fn2475(m, b+720, b+408, b+392)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aq
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	Fn1429(m, b+672, b+376, b+360)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
r:
	cz = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_ne(cz, float64(-1)) != 0 {
		goto s
	}
	goto h
u:
	aT = Fn3696(m, R, 72)
	a = m.M
	e = aT
	goto v
i:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bS
	cB = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aY = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cB))+12))
	if aY == 0 {
		goto M
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	Fn3806(m, b+816, b+312, 81024, 1051632)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bU
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	bV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bV
	Fn1435(m, b+768, b+296)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e
	bW = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b1
	Fn2464(m, b+864, b+280, b+264, b+248)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
N:
	s = base.F64_add(s, float64(1))
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	aW = Fn3800(m, b+344, b+328)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != -1 {
		goto y
	}
	goto i
M:
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b2
	Fn1435(m, b+816, b+232)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e
	V = 72
	W = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[27]))))
	C = U * 12
	y = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29])))
	if uint32(a3) <= uint32(y) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28]))) = y + W
	a4 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(y)>>4)))) = uint8(V)
	u = y
P:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = f
	z = f + u
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u + 16
	X = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b4
	Fn3768(m, u, X, b+216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(u)
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	Fn1774(m, b+640, b+200, b+184)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b9
	goto N
O:
	a5 = Fn3696(m, W, V)
	a = m.M
	u = a5
	goto P
j:
	bd = *(*int32)(unsafe.Add(a, _consts[34]))
	af = bd + ae*164 + -164
	ag = b + 444
	if ag == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	i = k
	j = aa
	g = f
	h = e
	ah = 0
	goto e
D:
	bc = *(*int32)(unsafe.Add(a, _consts[32]))
	ae = bc
	goto j
B:
	v = E << 1
	goto C
Q:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	goto d
H:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bm + -1
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	cE = *(*float64)(unsafe.Add(a, uint32(b)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cE
	*(*int64)(unsafe.Add(a, uint32(j))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	ce = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ce
	cf = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cf
	Fn1476(m, b+480, b+168)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto L
I:
	if p&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
		aj = b + 2960
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto m
J:
	if q&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
		ak = b + 584
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+584)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto d
F:
	al = int32(cx)
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(al+4)))
	G = *(*int32)(unsafe.Add(a, uint32(al)))
	an = b + 444
	ao = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if ao == 0 {
		goto n
	}
	if an == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if bx == an {
		goto R
	}
	H = 0
S:
	if H != 0 {
		by = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
		bz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
		bA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
		bB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		N = H
		l = bA
		c = bB
		n = bz
		o = by
		O = am
		goto o
	}
	Fn21(m, G, am)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	H = ao
	goto S
}
func Fn1758(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aV, aW, C, j, aX, aY, aZ, a0, V, W, X, Y, t, k, Z int64
	var a1, a2, a3, aa, a4, a5, D, E, a6, a7, a8, ab, a9, ba, bb, F int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, l, ac, bo, bp int64
	var bq, ad, br, bs, bt, G, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, ae, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, af, bV, bW, bX, bY, bZ, ag, b0, b1, b2 int64
	var b3, b, H, b4, b5, q, ah, b6, ai, aj, b7, b8, b9, h, ca, cb int32
	var cc, ak, cd, al, ce, I, am, J, an, ao, ap, cf, aq, ar, w, K int32
	var as, cg, L, ch, ci, cj, ck, cl, at, au, n, f, x, av, aw, N int32
	var o, ax, r, cm, cn, co, ay, cp, y, cq, cr, az, aA, aB, cs, ct int32
	var cu, aC, p, aD, aE, aF, u, g, cv, cw, cx, aG, s, cy, cz, cA int32
	var aH, cB, cC, cD, aI, z, cE, aJ, A, cF, aK, O, cG, cH, cI, aL int32
	var P, cJ, cK, cL int32
	var cM, Q, cN, R, cO, aM, i, S, cP, e, aN, B, T, cQ, aO, aP float64
	var aQ, cR, d, U, aR, cS, aS, aT, v, aU float64
	c = 0
	b3 = m.G0
	b = b3 - 832
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aW
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C == c {
		goto j
	}
	if C != 7 {
		goto w
	}
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cM) == 0 {
		goto j
	}
w:
	H = base.I32_wrap_i64(C)
	if uint32(H+-1) < 2 {
		goto k
	}
	if H == 195 {
		goto k
	}
	if H != 67 {
		goto x
	}
k:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	Fn1909(m, b+640, b+544, b+528, b+512)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
y:
	V = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Fn1541(m, l0, b+496, b+480)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 72 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(Q))+12))
	n = b6
	f = ah
b:
	cO = *(*float64)(unsafe.Add(a, uint32(b)+784))
	x = f + base.I32_trunc_sat_f64_u(cO)
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 <= av {
		goto A
	}
	aU = float64(0)
B:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aU
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn1926(m, b+816, b+16, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.G0 = b + 832
	return
j:
	Fn3694(m, 42, 4816)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	goto y
a:
	return
z:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[67]))
	if aj == 0 {
		b7 = 0
		b8 = *(*int32)(unsafe.Add(a, _consts[0]))
		n = b7
		f = b8
		goto b
	}
	b9 = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&28)+uint32(_consts[68])))
	if int32(uint32(ca)>>(uint(q)%32))&1 == b9 {
		n = ai
		f = h
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h+aj)))
	if cb == 0 {
		n = ai
		f = h
		goto b
	}
	cc = 0
	ak = *(*int32)(unsafe.Add(a, _consts[69]))
	if ak != 0 {
		al = ak
		goto C
	}
	Fn1918(m, b+816)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[69]))
	al = cd
C:
	ce = *(*int32)(unsafe.Add(a, _consts[70]))
	I = base.I32_trunc_sat_f64_u(Q)
	am = 2147483647
	if uint32(I) < uint32(am) {
		goto D
	}
	J = am
E:
	an = (int32(uint32(J)>>16) ^ J) * 2146121005
	ao = (ce + -1) & (int32(uint32(an)>>15) ^ q ^ an)
	ap = *(*int32)(unsafe.Add(a, uint32(h+al+ao<<2)))
	if ap == 0 {
		n = cc
		f = h
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, _consts[67]))
	aq = ap
	ar = ao
	w = cf
F:
	K = h + w + aq<<4
	t = *(*int64)(unsafe.Add(a, uint32(K+-8)))
	if 18444492273895866367 < uint64(t) {
		goto G
	}
	L = w
	R = base.F64_reinterpret_i64(t)
l:
	if base.I32_trunc_sat_f64_u(R) != I {
		goto m
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(K+4))))
	if q != ch {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)))
	n = ci
	f = h
	goto b
D:
	J = I
	goto E
H:
	n = cj
	f = h
	goto b
G:
	if t&4398046511104 != 0 {
		as = b + 816
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		cg = *(*int32)(unsafe.Add(a, _consts[67]))
		cN = *(*float64)(unsafe.Add(a, uint32(b)+816))
		L = cg
		R = cN
		goto l
	}
	L = w
	R = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
m:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[69]))
	cl = *(*int32)(unsafe.Add(a, _consts[70]))
	at = (cl + -1) & (ar + 1)
	au = *(*int32)(unsafe.Add(a, uint32(h+ck+at<<2)))
	if au != 0 {
		aq = au
		ar = at
		w = L
		goto F
	}
	goto H
I:
	Fn3694(m, 42, 50480)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aw = base.B2i32(q != 72) | base.B2i32(n != 0)
	N = base.I32_trunc_sat_f64_u(Q)
	aM = base.F64_convert_i32_u(N)
	o = -1
	i = float64(0)
J:
	if o != -1 {
		goto K
	}
	y = b + 768
n:
	D = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = D
	E = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	Fn1540(m, b+816, b+432)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cP, float64(0)) != 0 {
		goto L
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	Fn1760(m, b+816, b+368)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aN = base.F64_add(i, e)
	if base.F64_gt(aN, float64(9.007199254740991e+15)) != 0 {
		goto M
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	az = base.B2i32(a8&4294967295 != 72)
	if (base.F64_gt(aN, float64(4.294967295e+09))^-1|az|aw)&1 == 0 {
		goto N
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[71]))
	if ((base.F64_le(e, float64(2.147483647e+09))^-1)&base.B2i32(aB != aA)|az|aw)&1 == aA {
		goto O
	}
	if base.F64_gt(e, float64(0)) == 0 {
		v = i
		goto d
	}
	B = float64(0)
	T = i
P:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = B
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	bb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	Fn1761(m, b+816, b+128, b+112)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cQ, float64(0)) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = B
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	Fn1762(m, b+656, b+96, b+80)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	Fn1763(m, b+816, b+64, b+48, b+32)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
Q:
	aO = float64(1)
	aP = base.F64_add(T, aO)
	aQ = base.F64_add(B, aO)
	if base.F64_lt(aQ, e) != 0 {
		B = aQ
		T = aP
		goto P
	}
	v = aP
d:
	aL = o + 1
	if aL < o {
		goto R
	}
	P = aL
S:
	if P < av {
		o = P
		i = v
		goto J
	}
	aU = v
	goto B
K:
	S = base.F64_convert_i32_s(o)
	if -1 < o {
		r = o
		goto T
	}
	if base.F64_gt(S, float64(0)) != 0 {
		goto U
	}
	ax = 0
V:
	r = ax
T:
	if 2147483646 < uint32(r) {
		goto o
	}
	if base.F64_ne(S, base.F64_convert_i32_u(r)) != 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(cm) <= uint32(r) {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(cn) <= uint32(r) {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+co+r<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a5
	y = b + 720
	goto n
U:
	ax = -1
	goto V
e:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aa
	goto f
o:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = S
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	Fn1759(m, b+720, b+464, b+448)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	y = b + 720
	goto n
W:
	if k&4398046511104 != 0 {
		ay = b + 816
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
L:
	if base.F64_ge(i, float64(9.007199254740991e+15)) != 0 {
		goto I
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = i
	bV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	Fn1763(m, b+816, b+416, b+400, b+384)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	v = base.F64_add(i, float64(1))
	goto d
M:
	Fn3694(m, 42, 50480)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn3694(m, 45, 50528)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 72
	cR = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aC = base.I32_trunc_sat_f64_u(cR)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aC)
	p = f + aC
	if aB != 0 {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.F64_lt(e, base.F64_convert_i32_s(aD)) == 0 {
		u = aD
		goto p
	}
X:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto q
	}
	u = base.I32_trunc_sat_f64_s(e)
p:
	if u < 1 {
		aT = i
		goto Y
	}
	g = 0
	d = i
Z:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cv) <= uint32(g) {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cw) <= uint32(g) {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(f+cx+g<<3)))
	if bn == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	U = base.F64_convert_i32_s(g)
	if -1 < g {
		s = g
		goto aa
	}
	if base.F64_gt(U, float64(0)) != 0 {
		goto ab
	}
	aG = 0
ac:
	s = aG
aa:
	if 2147483646 < uint32(s) {
		goto r
	}
	if base.F64_ne(U, base.F64_convert_i32_u(s)) != 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cy) <= uint32(s) {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cz) <= uint32(s) {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+cA+s<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = l
i:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bK
ae:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto s
	}
	A = base.I32_trunc_sat_f64_u(d)
af:
	if 2147483646 < uint32(A) {
		goto t
	}
	if base.F64_ne(d, base.F64_convert_i32_u(A)) != 0 {
		goto t
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bM
	Fn3771(m, N, A, b+272)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bO
c:
	aS = base.F64_add(d, float64(1))
	aK = g + 1
	if aK < g {
		goto ag
	}
	O = aK
ah:
	if O < u {
		g = O
		d = aS
		goto Z
	}
	aT = aS
Y:
	v = base.F64_add(base.F64_sub(e, base.F64_convert_i32_s(u)), aT)
	goto d
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ai
	}
	aE = 2147483647
aj:
	if base.F64_ne(e, e) != 0 {
		goto ak
	}
	aF = aE
al:
	u = aF
	goto p
ai:
	aE = -2147483648
	goto aj
ak:
	aF = 0
	goto al
h:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ae
	goto i
g:
	aR = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aR
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	br = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	Fn1761(m, b+816, b+256, b+240)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cS, float64(0)) != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aM
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	Fn1759(m, b+816, b+224, b+208)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	z = base.I32_trunc_sat_f64_u(d)
am:
	if 2147483646 < uint32(z) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(z)) != 0 {
		goto v
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	Fn3771(m, N, z, b+144)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bC
	goto c
ab:
	aG = -1
	goto ac
r:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = U
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	bo = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	Fn1759(m, b+688, b+352, b+336)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto ae
ad:
	if l&4398046511104 != 0 {
		aH = b + 816
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto an
	}
	aI = 0
ao:
	z = aI
	goto am
an:
	aI = -1
	goto ao
v:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	Fn1764(m, b+672, b+192, b+176, b+160)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto c
s:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ap
	}
	aJ = 0
aq:
	A = aJ
	goto af
ap:
	aJ = -1
	goto aq
t:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	Fn1764(m, b+672, b+320, b+304, b+288)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto c
ag:
	O = 2147483647
	goto ah
R:
	P = 2147483647
	goto S
}
func Fn1763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ar, bL, bM, as, bN, bO, bP, bQ, bR, bS, bT, bU, P, at, au, bV int64
	var bW, bX, g, bY, bZ, b0, b1, Q, av, b2, b3, R, aw, ax, b4, b5 int64
	var b6, h, b7, b8, b9, ca, ay, az, cb, cc, cd, ce, i, aA, cf, aB int64
	var cg, ch, ci, cj, aC, aD, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, aE, cw, cx, aF, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aG int64
	var cW, b, cX, aH, aI, x, cY, cZ, aJ, c0, aK, S, aL, d, y, T int32
	var aM, aN, aO, aP, U, j, aQ, V, aR, aS, aT, aU, z, W, k, aV int32
	var aW, aX, X, Y, aY, aZ, a0, a1, a2, c1, a3, c2, c3, Z, a4, A int32
	var a5, c4, a6, aa, B, c5, a7, ab, a8, a9, l, ba, bb, n, bc, e int32
	var ac, c6, ad, o, bd, be, bf, bg, C, bh, c7, c8, bi, bj, p, ae int32
	var c9, bk, da, bl, bm, db, bn, D, dc, af, ag, E, bo, bp, dd, F int32
	var ah, G, de, bq, q, br, bs, df, bt, bu, dg, bv, ai, dh, di, bw int32
	var aj, bx, by, r, bz, dj, dk, ak, al, am, dl, bA, dm, f, s, bB int32
	var bC, H, an, ao, dn, do, dp, bD, I, dq, bE, dr, ds, dt, du, dv int32
	var bF, J, dw, dx, dy, bG, bH, K, dz, dA, dB int32
	var dC, dD, t, ap, dE, L, dF, aq, dG, N, bI, u, dH, v, dI, c float64
	var bJ, bK, dJ, O, dK, w float64
	ar = 0
	cW = m.G0
	b = cW - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ar
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cX != 72 {
		goto A
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bM
	Fn1927(m, b+640, b+480)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if as == 0 {
		goto B
	}
	if as != 7 {
		goto i
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(dC) != 0 {
		goto i
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	dD = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = base.I32_trunc_sat_f64_u(dD)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aH)
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto j
	}
	x = base.I32_trunc_sat_f64_u(t)
C:
	if 2147483646 < uint32(x) {
		goto k
	}
	if base.F64_ne(t, base.F64_convert_i32_u(x)) != 0 {
		goto k
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	Fn3771(m, aH, x, b)
	a = m.M
b:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	m.G0 = b + 704
	return
D:
	Fn3694(m, 42, 6160)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn3694(m, 42, 6112)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bI = *(*float64)(unsafe.Add(a, uint32(b)+624))
	bc = base.I32_trunc_sat_f64_u(bI)
	if bc == 0 {
		goto c
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+616))
	u = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bI
	cf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cf
	Fn1533(m, b+688, b+416)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = e + bc
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = c6 * 20
	o = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	bd = ad + o
	if base.I32_wrap_i64(i) != 5 {
		goto F
	}
	if ad < 1 {
		goto c
	}
	be = base.I32_trunc_sat_f64_u(u)
	bf = 2147483647
	if uint32(be) < uint32(bf) {
		goto G
	}
	bg = bf
H:
	C = o
I:
	bh = e + C
	c7 = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	if c7 != bg {
		goto J
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bh+18))))
	if c8&255 == 5 {
		f = C
		goto d
	}
J:
	bi = C + 20
	if bi < bd {
		C = bi
		goto I
	}
c:
	dI = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(dI)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	H = base.I32_trunc_sat_f64_s(c)
K:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = an + s
	dn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(dn) <= uint32(H) {
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(do) <= uint32(H) {
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cm = *(*int64)(unsafe.Add(a, uint32(an+dp+H<<3)))
	if cm == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(s)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	I = base.I32_trunc_sat_f64_u(c)
L:
	if 2147483646 < uint32(I) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(I)) != 0 {
		goto n
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = co
	Fn3771(m, s, I, b+176)
	a = m.M
	goto b
e:
	ba = (int32(uint32(l)>>15) ^ l) * -2048144777
	bb = (int32(uint32(ba)>>13) ^ ba) * -1028477379
	n = int32(uint32(bb)>>16) ^ bb
	goto f
M:
	Z = d + T
	if T < 4 {
		aa = 374761393
		B = d
		goto N
	}
	a4 = 374761393
	A = d
O:
	a5 = A + 4
	c4 = *(*int32)(unsafe.Add(a, uint32(y+4+A)))
	a6 = base.I32_rotl(c4*-1028477379+a4, int32(17)) * 668265263
	if A+8 <= Z {
		a4 = a6
		A = a5
		goto O
	}
	aa = a6
	B = a5
N:
	if Z == B {
		ab = aa
		goto P
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y+B)+4))
	a7 = -1
	ab = base.I32_rotl(c5&int32(int64(a7<<(uint((Z-B)<<3)%32))^int64(a7))*-1028477379+aa, int32(17)) * 668265263
P:
	a8 = (int32(uint32(ab)>>15) ^ ab) * -2048144777
	a9 = (int32(uint32(a8)>>13) ^ a8) * -1028477379
	n = int32(uint32(a9)>>16) ^ a9
	goto f
A:
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(R) != 7 {
		h = R
		N = aq
		goto o
	}
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		h = R
		N = aq
		goto o
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	ax = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aw
	Fn1765(m, b+672, b+576, b+560)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+672))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	h = b6
	N = dG
o:
	a3 = base.I32_wrap_i64(h)
	if a3 != 5 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = N
p:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = az
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ce
	Fn1531(m, b+688, b+528, b+512, b+496, 14)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto b
i:
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(P) != 7 {
		g = P
		L = ap
		goto q
	}
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		g = P
		L = ap
		goto q
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	au = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = au
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	Fn1765(m, b+672, b+464, b+448)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+672))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	g = bX
	L = dE
q:
	aJ = base.I32_wrap_i64(g)
	if aJ != 5 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = L
r:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Q
	av = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = av
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	aK = base.I32_wrap_i64(Q)
	if aK == 5 {
		n = 0
		goto f
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+592))
	S = base.I32_trunc_sat_f64_u(dF)
	aL = 2147483647
	if uint32(S) < uint32(aL) {
		goto S
	}
	d = aL
T:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(y+S)))
	if aK != 67 {
		goto M
	}
	aM = 1
	aN = T << (uint(aM) % 32)
	if aM <= aN {
		goto U
	}
	l = 374761393
	goto e
j:
	if base.F64_gt(t, float64(0)) != 0 {
		goto V
	}
	aI = 0
W:
	x = aI
	goto C
V:
	aI = -1
	goto W
k:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	Fn1764(m, b+608, b+48, b+32, b+16)
	a = m.M
	cY = m.ExcPending
	if cY == 0 {
		goto b
	}
a:
	return
R:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = L
	if aJ&-129 == 67 {
		bY = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = bY
		bZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = bZ
		goto r
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b1
	Fn1506(m, b+672, b+432)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto r
S:
	d = S
	goto T
U:
	aO = aN + d
	aP = 0
	U = aP
	j = d + 2
	aQ = aP
	V = 374761393
X:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(y+j+2))))
	aS = int32(int64(aR&255<<(uint(U)%32)) | int64(aQ))
	aT = U + 8
	if aT != 32 {
		z = aT
		W = aS
		k = V
		goto Y
	}
	aU = 0
	z = aU
	W = aU
	k = base.I32_rotl(aS*-1028477379+V, int32(17)) * 668265263
Y:
	aV = int32(uint32(aR) >> 8)
	if aV == 0 {
		X = z
		Y = W
		goto Z
	}
	aW = int32(int64(aV<<(uint(z)%32)) | int64(W))
	aX = z + 8
	if aX == 32 {
		goto aa
	}
	X = aX
	Y = aW
Z:
	if aO <= j {
		goto ab
	}
	a0 = X
	a1 = Y
	a2 = k
ac:
	U = a0
	j = j + 2
	aQ = a1
	V = a2
	goto X
ab:
	if X == 0 {
		l = k
		goto e
	}
	l = base.I32_rotl(Y*-1028477379+k, int32(17)) * 668265263
	goto e
aa:
	aY = base.I32_rotl(aW*-1028477379+k, int32(17)) * 668265263
	aZ = 0
	if j < aO {
		a0 = aZ
		a1 = aZ
		a2 = aY
		goto ac
	}
	l = aY
	goto e
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = N
	if a3&-129 == 67 {
		b7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = b8
		goto p
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ca
	Fn1506(m, b+672, b+544)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto p
ad:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+16)))
	if dx&2 == 0 {
		goto D
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	Fn1773(m, b+688, b+320, b+304)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = base.I32_trunc_sat_f64_u(dK)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(bG)
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto s
	}
	K = base.I32_trunc_sat_f64_u(w)
ae:
	if 2147483646 < uint32(K) {
		goto t
	}
	if base.F64_ne(w, base.F64_convert_i32_u(K)) != 0 {
		goto t
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cP
	Fn3771(m, bG, K, b+240)
	a = m.M
	goto b
d:
	if f != 0 {
		goto ad
	}
	goto c
F:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if bj&8 != 0 {
		goto af
	}
	if ad < 1 {
		goto c
	}
	p = o
ag:
	ae = e + p
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if c9 != n {
		goto ah
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if bk == base.I32_trunc_sat_f64_u(u) {
		f = p
		goto d
	}
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(ae+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(bk)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aB
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ch
	da = Fn3787(m, b+352, b+336)
	a = m.M
	if da != 0 {
		f = p
		goto d
	}
ah:
	bl = p + 20
	if bl < bd {
		p = bl
		goto ag
	}
	goto c
G:
	bg = be
	goto H
af:
	if bj&32 == 0 {
		goto ai
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cj
	bm = b + 688
	db = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = *(*float64)(unsafe.Add(a, uint32(b+400)))
	D = bn + base.I32_trunc_sat_f64_u(dH)
	dc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	af = bn + dc
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+19)))
	E = ag & 31
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	bp = int32(1) << (uint(ag) % 32)
	if bp < 16 {
		F = db
		goto u
	}
	if 15 < uint32(E) {
		goto aj
	}
	v = base.F64_convert_i32_u(int32(5) << (uint(E) % 32))
ak:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto v
	}
	F = base.I32_trunc_sat_f64_s(v)
u:
	ah = int32(int64(af) + int64(int32(20)<<(uint(ag)%32)))
	if F == 0 {
		goto al
	}
	base.MemoryFill(m, ah, int32(0), F)
al:
	if bo < 1 {
		goto am
	}
	G = 0
an:
	de = *(*int32)(unsafe.Add(a, uint32(af+G*20)))
	bq = de
ao:
	q = bq & int32(int64(int32(2)<<(uint(E)%32))+int64(int32(-1)))
	if bp < 32769 {
		goto ap
	}
	br = 2
	bs = ah + int32(uint32(q)>>(uint(br)%32))*20 + q<<(uint(br)%32)&12
	df = *(*int32)(unsafe.Add(a, uint32(bs)))
	if df != 0 {
		goto w
	}
	bt = G + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	ai = bt
aq:
	if ai != bo {
		G = ai
		goto an
	}
am:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(bm))) = aC
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = aC
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	di = dh & 223
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(di)
ai:
	bw = e + o
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+19)))
	bx = int32(int64(bw) + int64(int32(20)<<(uint(aj)%32)))
	by = n
ar:
	r = by & int32(int64(int32(2)<<(uint(aj)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aj)%32) < 32769 {
		goto as
	}
	bz = 2
	dj = *(*int32)(unsafe.Add(a, uint32(bx+int32(uint32(r)>>(uint(bz)%32))*20+r<<(uint(bz)%32)&12)))
	ak = dj
at:
	if ak == 0 {
		goto c
	}
	al = o + -20 + ak*20
	am = e + al
	dl = *(*int32)(unsafe.Add(a, uint32(am)))
	if dl != n {
		goto au
	}
	bA = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bA == base.I32_trunc_sat_f64_u(u) {
		f = al
		goto d
	}
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(am)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(bA)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aD
	ck = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cl
	dm = Fn3787(m, b+384, b+368)
	a = m.M
	if dm != 0 {
		f = al
		goto d
	}
au:
	by = r + 1
	goto ar
v:
	dd = Fn3683(m, v)
	a = m.M
	F = dd
	goto u
aj:
	v = base.F64_convert_i32_s(int32(10) << (uint(E) % 32))
	goto ak
av:
	bv = G + 1
	*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(bv)
	ai = bv
	goto aq
w:
	bq = q + 1
	goto ao
ap:
	bu = ah + q>>3*20 + q<<1&14
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if dg == 0 {
		goto av
	}
	goto w
as:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(bx+r>>3*20+r<<1&14))))
	ak = dk
	goto at
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aw
	}
	bB = 2147483647
ax:
	if base.F64_ne(c, c) != 0 {
		goto ay
	}
	bC = bB
az:
	H = bC
	goto K
aw:
	bB = -2147483648
	goto ax
ay:
	bC = 0
	goto az
g:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cv
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aE
	bE = base.I32_wrap_i64(aE)
	if bE == 7 {
		goto x
	}
	if bE != 33 {
		goto aA
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	Fn1817(m, b+688, b+160)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(aF+-1) {
		goto aB
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bK = float64(0)
	O = base.F64_convert_i32_u(base.F64_gt(bJ, bK) | base.F64_lt(bJ, bK) ^ 1)
h:
	if base.F64_ne(O, float64(0)) != 0 {
		goto E
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(s)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto y
	}
	J = base.I32_trunc_sat_f64_u(c)
aD:
	if 2147483646 < uint32(J) {
		goto z
	}
	if base.F64_ne(c, base.F64_convert_i32_u(J)) != 0 {
		goto z
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	Fn3771(m, s, J, b+64)
	a = m.M
	goto b
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aE
	}
	bD = 0
aF:
	I = bD
	goto L
aE:
	bD = -1
	goto aF
n:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	Fn1764(m, b+608, b+224, b+208, b+192)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto b
x:
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+672))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(dJ))+4)))
	O = base.F64_convert_i32_u(dv & 1)
	goto h
aA:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	Fn1767(m, b+672, b+128)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if du != 7 {
		goto aC
	}
	goto x
aB:
	if base.B2i32(aF == 0) != 0 {
		O = base.F64_convert_i32_u(int32(1))
		goto h
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	ds = Fn3680(m, b+144)
	a = m.M
	O = base.F64_convert_i32_u(base.B2i32(ds == 0))
	goto h
y:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aG
	}
	bF = 0
aH:
	J = bF
	goto aD
aG:
	bF = -1
	goto aH
z:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	Fn1764(m, b+608, b+112, b+96, b+80)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
s:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aI
	}
	bH = 0
aJ:
	K = bH
	goto ae
aI:
	bH = -1
	goto aJ
t:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cV
	Fn1764(m, b+608, b+288, b+272, b+256)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, af, ag, ah, bM, bN, ai, i, aj, ak, al, bO, H, am, an, bP int64
	var bQ, bR, u, bS, I, bT, bU, bV, bW, bX, bY, bZ, b0, b1, ao, ap int64
	var b2, b3, aq, ar, b4, b5, b6, b7, as, at, b8, b9, au, av, ca, cb int64
	var aw, cc, ax, ay, cd, ce, az, cf, cg, ch, ci, cj, aA, aB, ck, cl int64
	var aC, aD, cm, cn, co, cp, cq, cr, cs, ct, aE, cu, aF, aG, aH, cv int64
	var aI, aJ, aK, cw, aL, aM, cx, cy int64
	var cz, b, aN, aO, J, v, cA, cB, cC, cD, f, cE, w, aP, aQ, cF int32
	var aR, cG, aS, aT, cH, aU, c, g, aV, n, K, cI, d, aW, cJ, aX int32
	var L, cK, cL, cM, cN, cO, cP, cQ, cR, aY, cS, aZ, cT, cU, cV, x int32
	var a0, a1, N, y, cW, cX, cY, z, h, cZ, a2, a3, a4, a5, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, a6, a7, O, A, c8, c9, da, B, j, db int32
	var a8, a9, ba, bb, dc, dd, de, bc, P, bd, C, be, df, bf, bg, Q int32
	var R, dg, bh, S, bi, bj, bk, T, o, U, p, bl, bm, q, V, dh int32
	var bn, di, bo, W, X, D, bp, bq, br, E, Y, F, dj, bs, r, bt int32
	var bu, dk, bv, bw, dl, bx, Z, dm, dn, by, aa, bz, bA, s, bB, do int32
	var dp, ab, ac, ad, dq, bC, dr, t, bD, ds, dt, du, dv int32
	var dw, bE, dx, bF, dy, dz, dA, dB, dC, bG, dD, dE, dF, dG, l, ae float64
	var bH, bI, G, bJ, bK, bL, k float64
	_ = cU
	e = 0
	cz = m.G0
	b = cz - 768
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[27]))))
	J = aN * 12
	v = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
	cA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[29])))
	if uint32(cA) <= uint32(v) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[28]))) = v + aO
	cB = *(*int32)(unsafe.Add(a, _consts[30]))
	cC = 37
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(v)>>4)))) = uint8(cC)
	f = v
l:
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cE+f))) = 0
	w = f + 32
	aP = 0
m:
	aQ = 0
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = cF + w
	*(*uint8)(unsafe.Add(a, uint32(aR+-16))) = uint8(aQ)
	af = 0
	*(*int64)(unsafe.Add(a, uint32(aR+-24))) = af
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = cG + w
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(aS+-8))) = af
	aT = aP + 2
	if 4 != aT {
		w = w + 32
		aP = aT
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cH+f)+4)) = 4
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aU == 6 {
		goto n
	}
	if aU != 33 {
		goto o
	}
n:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = c + f
	dw = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = dw
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto p
	}
	Fn3723(m, f)
	a = m.M
p:
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ah)
	bE = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bE
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto q
	}
	Fn3723(m, f)
	a = m.M
q:
	aV = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aV)
	dx = *(*float64)(unsafe.Add(a, uint32(l1)))
	bF = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dx))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bF
	Fn3723(m, f)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bN
	n = b + 752
	K = b + 480
	cI = m.G0
	d = cI - 48
	m.G0 = d
	aW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aW == aV {
		goto r
	}
	if aW != 33 {
		goto s
	}
	cJ = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	dy = *(*float64)(unsafe.Add(a, uint32(K)))
	L = aX + base.I32_trunc_sat_f64_u(dy)
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	if cK == cJ {
		goto t
	}
	cL = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if cL != 0 {
		goto u
	}
t:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ai
c:
	ak = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ak
	Fn1891(m, n, d)
	a = m.M
f:
	m.G0 = d + 48
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[73]))
	dA = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aY = Fn3674(m, cQ, 6)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = aY + cS
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cR + base.F64_eq(dA, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aY)
	bO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	H = 6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	*(*uint8)(unsafe.Add(a, uint32(g)+64)) = uint8(H)
	dB = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = dB
	Fn3723(m, f)
	a = m.M
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	an = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = an
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = am
	Fn1777(m, b+688, b+464, b+448, -2059810993)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bR
	u = *(*int64)(unsafe.Add(a, uint32(b)+696))
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4676793599466143744
	cU = base.B2i32(u&4294967167 == 67)
	if u&4294967167 == 67 {
		goto v
	}
	bG = float64(0)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bG
	if u&4294967167 == 67 {
		goto x
	}
	I = 195
y:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	if I&4294967167 == 67 {
		goto z
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	Fn1506(m, b+752, b+432)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bW
z:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b0
	Fn1709(m, b+752, b+416, b+400)
	a = m.M
	dD = *(*float64)(unsafe.Add(a, uint32(b)+752))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	a0 = 7
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[27]))))
	N = x * 12
	y = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[28])))
	cW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[29])))
	if uint32(cW) <= uint32(y) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[28]))) = y + a1
	cX = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*uint8)(unsafe.Add(a, uint32(cX+int32(uint32(y)>>4)))) = uint8(a0)
	z = y
B:
	h = c + z
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976841730
	cZ = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cZ)
	a2 = z + 16
	a3 = 2147483647
	if uint32(a2) < uint32(a3) {
		goto C
	}
	a4 = a3
D:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a4
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dD
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(z)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	if a5 != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = -536561674351640
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = -536561674351536
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 4505042736381954
	ao = 4697255785736962048
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ao
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b3
	Fn2020(m, b+752, b+384, 1048752, b+368)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
F:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aq
	ar = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ar
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	Fn1778(m, b+752, b+352, b+336, b+320)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	at = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = at
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	Fn1779(m, b+656, b+304, b+288)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if c3 != 0 {
		goto G
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(dE) == 0 {
		goto g
	}
G:
	au = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	ca = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn1777(m, b+752, b+272, b+256, 344506837)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	cc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cc
	if base.I32_wrap_i64(aw) != 1 {
		goto g
	}
	ax = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	cd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	Fn1777(m, b+752, b+240, b+224, 344506837)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = az
	cf = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cf
	if base.I32_wrap_i64(az) != 1 {
		goto H
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+688))
	l = dF
I:
	ae = float64(0)
	if base.F64_gt(l, ae)|base.F64_lt(l, ae) != 1 {
		G = ae
		goto e
	}
	if base.F64_ne(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto J
	}
	G = l
e:
	c7 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bE))))
	bJ = base.F64_sub(G, base.F64_convert_i32_u(c7))
	if base.F64_lt(bJ, float64(0)) == 0 {
		bK = bJ
		goto K
	}
g:
	bK = float64(0)
K:
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cj
	a6 = 7
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[27]))))
	O = x * 12
	A = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28])))
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[29])))
	if uint32(c8) <= uint32(A) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28]))) = A + a7
	c9 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*uint8)(unsafe.Add(a, uint32(c9+int32(uint32(A)>>4)))) = uint8(a6)
	B = A
M:
	j = c + B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 281474976841730
	db = 513
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(db)
	a8 = B + 16
	a9 = 2147483647
	if uint32(a8) < uint32(a9) {
		goto N
	}
	ba = a9
O:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ba
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(B)
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	if bb != 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = -536561674351640
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = -536561674351536
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = 4505180175335426
	aA = 4697255923175915520
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aA
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	ck = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cl
	Fn2020(m, b+752, b+192, 1048824, b+176)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
Q:
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	aD = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aD
	cm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	co = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cp
	Fn1778(m, b+752, b+160, b+144, b+128)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cr
	Fn1767(m, b+640, b+112)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ct
	bc = 376
	P = *(*int32)(unsafe.Add(a, uint32(c)+376))
	bd = P + bc
	if P < 4 {
		Q = bc
		R = 374761393
		goto R
	}
	C = 380
	be = 374761393
S:
	df = *(*int32)(unsafe.Add(a, uint32(c+C)))
	bf = base.I32_rotl(df*-1028477379+be, int32(17)) * 668265263
	bg = C + 4
	if bg <= bd {
		C = bg
		be = bf
		goto S
	}
	Q = C + 0
	R = bf
R:
	if Q == bd {
		S = R
		goto T
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+Q)+4))
	bh = -1
	S = base.I32_rotl(dg&int32(int64(bh<<(uint(P<<3)%32))^int64(bh))*-1028477379+R, int32(17)) * 668265263
T:
	bL = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bi = base.I32_trunc_sat_f64_u(bL)
	if bi == 0 {
		goto b
	}
	bj = (int32(uint32(S)>>15) ^ S) * -2048144777
	bk = (int32(uint32(bj)>>13) ^ bj) * -1028477379
	T = int32(uint32(bk)>>16) ^ bk
	aE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	cu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	Fn1533(m, b+752, b+96)
	a = m.M
	o = c + bi
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bl&8 != 0 {
		goto U
	}
	bm = U * 20
	if bm < 1 {
		goto b
	}
	q = p
V:
	V = c + q
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if dh != T {
		goto W
	}
	bn = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if bn == 376 {
		t = q
		goto d
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(V+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bn)
	aG = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aF
	cv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	di = Fn3787(m, b+48, b+32)
	a = m.M
	if di != 0 {
		t = q
		goto d
	}
W:
	bo = q + 20
	if bo < bm+p {
		q = bo
		goto V
	}
b:
	m.G0 = b + 768
	return
k:
	cD = Fn3696(m, aO, 37)
	a = m.M
	f = cD
	goto l
o:
	Fn3694(m, 42, 47528)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	dz = *(*float64)(unsafe.Add(a, uint32(K)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+base.I32_trunc_sat_f64_u(dz))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(cP)>>4) & 1)
	goto f
s:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto f
u:
	cM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i = *(*int64)(unsafe.Add(a, uint32(aX+cM)))
	if i == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn3675(m, d+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
a:
	return
v:
	bG = dC
	goto w
x:
	I = u
	goto y
A:
	cY = Fn3696(m, a1, a0)
	a = m.M
	z = cY
	goto B
C:
	a4 = a2
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(a5)
	goto F
H:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	Fn1514(m, b+752, b+208)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+752))
	l = dG
	goto I
J:
	bH = float64(0)
	bI = base.F64_trunc(l)
	if base.F64_eq(bI, bH) != 0 {
		G = bH
		goto e
	}
	G = bI
	goto e
L:
	da = Fn3696(m, a7, a6)
	a = m.M
	B = da
	goto M
N:
	ba = a8
	goto O
P:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bb)
	goto Q
d:
	if t == 0 {
		goto b
	}
	bD = c + t
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+16)))
	dt = ds | 2
	*(*uint8)(unsafe.Add(a, uint32(bD)+16)) = uint8(dt)
	aL = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	cx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cy
	Fn1773(m, b+752, b+16, b)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
U:
	if bl&32 == 0 {
		goto X
	}
	W = c + p
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+19)))
	D = X & 31
	bp = int32(1) << (uint(X) % 32)
	if bp < 16 {
		E = 0
		goto h
	}
	if 15 < uint32(D) {
		goto Y
	}
	k = base.F64_convert_i32_u(int32(5) << (uint(D) % 32))
Z:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto i
	}
	E = base.I32_trunc_sat_f64_s(k)
h:
	Y = int32(int64(W) + int64(int32(20)<<(uint(X)%32)))
	if E == 0 {
		goto aa
	}
	base.MemoryFill(m, Y, int32(0), E)
aa:
	if U < 1 {
		goto ab
	}
	F = 0
ac:
	dj = *(*int32)(unsafe.Add(a, uint32(W+F*20)))
	bs = dj
ad:
	r = bs & int32(int64(int32(2)<<(uint(D)%32))+int64(int32(-1)))
	if bp < 32769 {
		goto ae
	}
	bt = 2
	bu = Y + int32(uint32(r)>>(uint(bt)%32))*20 + r<<(uint(bt)%32)&12
	dk = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dk != 0 {
		goto j
	}
	bv = F + 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	Z = bv
af:
	if Z != U {
		F = Z
		goto ac
	}
ab:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	dn = dm & 223
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(dn)
X:
	by = c + p
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(by)+19)))
	bz = int32(int64(by) + int64(int32(20)<<(uint(aa)%32)))
	bA = T
ag:
	s = bA & int32(int64(int32(2)<<(uint(aa)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aa)%32) < 32769 {
		goto ah
	}
	bB = 2
	do = *(*int32)(unsafe.Add(a, uint32(bz+int32(uint32(s)>>(uint(bB)%32))*20+s<<(uint(bB)%32)&12)))
	ab = do
ai:
	if ab == 0 {
		goto b
	}
	ac = p + -20 + ab*20
	ad = c + ac
	dq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dq != T {
		goto aj
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if bC == 376 {
		t = ac
		goto d
	}
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bC)
	aJ = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aI
	cw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	dr = Fn3787(m, b+80, b+64)
	a = m.M
	if dr != 0 {
		t = ac
		goto d
	}
aj:
	bA = s + 1
	goto ag
i:
	if base.F64_lt(k, float64(0)) != 0 {
		goto ak
	}
	bq = 2147483647
al:
	if base.F64_ne(k, k) != 0 {
		goto am
	}
	br = bq
an:
	E = br
	goto h
Y:
	k = base.F64_convert_i32_s(int32(10) << (uint(D) % 32))
	goto Z
ak:
	bq = -2147483648
	goto al
am:
	br = 0
	goto an
ao:
	bx = F + 1
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(bx)
	Z = bx
	goto af
j:
	bs = r + 1
	goto ad
ae:
	bw = Y + r>>3*20 + r<<1&14
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	if dl == 0 {
		goto ao
	}
	goto j
ah:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(bz+s>>3*20+s<<1&14))))
	ab = dp
	goto ai
}
func Fn1930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, J, w, a8, a9, ba, bb, bc, bd, ah, ai, be, bf, bg, bh, aj int64
	var bi, bj, bk, bl, bm, bn, bo, bp, ak, k, bq, br, bs, bt, al, bu int64
	var bv, bw, K, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var am, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, an, bW, bX int64
	var bY, L, bZ, b0, b1, ao, ap, b2, b3, b4, b5, aq, b6, b7, b8, b9 int64
	var ca int64
	var cb, b, N, cc, cd, ce, cf, cg, ch, ci, cj, ck, j, c, cl, x int32
	var ar, as, O, at, au, P, Q, cm, n, cn, co, av, R, aw, cp, ax int32
	var ay, az, cq, aA, aB, S, cr, aC, aD, cs, aE, aF, ct, cu, cv, aG int32
	var cw, cx, T, cy, cz, cA, U, cB, cC, aH, cD, cE, cF, aI, o, y int32
	var V, W, X, aJ, aK, cG, cH, Y, p, aL, aM, z, cI, cJ, cK, aN int32
	var q, cL, cM, cN, aO, cO, cP, cQ, aP, A, cR, aQ, B, cS, aR, r int32
	var C, Z, aa, ab, aS, aT, cT, cU, ac, cV, cW, cX, cY, cZ int32
	var c0, l, c1, c2, s, ad, aU, aV, D, E, aW, g, c3, c4, t, ae float64
	var aX, aY, F, G, aZ, e, af, a0, h, c5, c6, H, u, i, f, c7 float64
	var a1, a2, a3, v, ag, I, c8, a4, a5, a6, a7 float64
	d = 0
	cb = m.G0
	b = cb - 672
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == d {
		goto k
	}
	if J != 7 {
		goto F
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(c0) == 0 {
		goto k
	}
F:
	N = base.I32_wrap_i64(J)
	if uint32(N+-1) < 2 {
		goto l
	}
	if N == 195 {
		goto l
	}
	if N != 67 {
		goto G
	}
l:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	Fn1909(m, b+496, b+480, b+464, b+448)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
H:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	Fn1760(m, b+656, b+432)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ce != 1 {
		goto I
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = c1
J:
	ad = float64(0)
	if base.F64_gt(s, ad)|base.F64_lt(s, ad) != 1 {
		E = ad
		goto m
	}
	if base.F64_eq(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		D = s
		goto K
	}
	aU = float64(0)
	aV = base.F64_trunc(s)
	if base.F64_eq(aV, aU) != 0 {
		E = aU
		goto m
	}
	D = aV
K:
	if base.F64_lt(D, float64(0)) != 0 {
		goto L
	}
	E = D
m:
	if base.F64_gt(E, l) == 0 {
		g = E
		goto e
	}
	g = l
e:
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cg == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = l
	ch = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ch != 1 {
		goto N
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = c3
O:
	ae = float64(0)
	if base.F64_gt(t, ae)|base.F64_lt(t, ae) != 1 {
		G = ae
		goto n
	}
	if base.F64_eq(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		F = t
		goto P
	}
	aX = float64(0)
	aY = base.F64_trunc(t)
	if base.F64_eq(aY, aX) != 0 {
		G = aX
		goto n
	}
	F = aY
P:
	if base.F64_lt(F, float64(0)) != 0 {
		goto Q
	}
	G = F
n:
	if base.F64_gt(G, l) == 0 {
		e = G
		goto f
	}
M:
	e = l
f:
	af = float64(0)
	a0 = base.F64_sub(e, g)
	if base.F64_lt(a0, af) != 0 {
		goto R
	}
	h = a0
S:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = h
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	Fn1541(m, b+592, b+384, b+368)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if ck != 72 {
		goto g
	}
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+600)))
	if bl != 72 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	c = base.I32_trunc_sat_f64_u(c5)
	cl = *(*int32)(unsafe.Add(a, uint32(j+c)+12))
	if cl != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	x = base.I32_trunc_sat_f64_u(c6)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(x)
	H = base.F64_convert_i32_u(c)
	if base.F64_le(e, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_gt(h, float64(0)) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = e
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto o
	}
	O = base.I32_trunc_sat_f64_s(g)
T:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto p
	}
	P = base.I32_trunc_sat_f64_s(e)
U:
	if P <= O {
		goto V
	}
	Q = j + x
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = O
W:
	if uint32(cm) <= uint32(n) {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cn) <= uint32(n) {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bm = *(*int64)(unsafe.Add(a, uint32(j+co+n<<3)))
	if bm == 0 {
		goto c
	}
	av = n + 1
	if av < n {
		goto X
	}
	R = av
Y:
	if R < P {
		n = R
		goto W
	}
V:
	aw = 0
	cp = Fn3770(m, x, aw)
	a = m.M
	if base.F64_gt(h, float64(-2.147483649e+09)) == aw {
		goto q
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto q
	}
	az = base.I32_trunc_sat_f64_s(h)
Z:
	cq = Fn3770(m, c, az)
	a = m.M
	u = base.F64_mul(h, float64(8))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto r
	}
	S = base.I32_trunc_sat_f64_s(u)
aa:
	if S == 0 {
		goto ab
	}
	base.MemoryCopy(m, j+cq, j+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(g, float64(8)), base.F64_convert_i32_u(cp))), S)
ab:
	if c == 0 {
		goto b
	}
	cr = 0
	aC = *(*int32)(unsafe.Add(a, _consts[84]))
	if aC == cr {
		goto b
	}
	aD = int32(uint32(c) >> 4)
	if uint32(c) < uint32(aC) {
		goto ac
	}
	cs = *(*int32)(unsafe.Add(a, _consts[85]))
	aE = int32(uint32(c) >> 5)
	aF = cs + aE&134217472 + aE&224
	bn = *(*int64)(unsafe.Add(a, uint32(aF)))
	bo = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	if bn&(int64(1)<<(uint(base.I64_extend_i32_u(aD))%64))&(bo^-1) == 0 {
		goto ad
	}
ac:
	ct = *(*int32)(unsafe.Add(a, _consts[86]))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(c)>>9)))) = uint8(cu)
ad:
	cv = *(*int32)(unsafe.Add(a, _consts[30]))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(cv+aD))))
	if aG == 72 {
		goto b
	}
	if aG == 246 {
		goto b
	}
	cw = 72
	cx = *(*int32)(unsafe.Add(a, _consts[87]))
	T = int32(uint32(c) >> 13)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+T))))
	switch cy + -1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
b:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto s
	}
	o = base.I32_trunc_sat_f64_u(h)
ag:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	V = y + c
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(W) <= uint32(o) {
		Y = y
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(X) <= uint32(o) {
		Y = y
		goto t
	}
	if uint32(W) < uint32(X) {
		goto ah
	}
	aJ = X
ai:
	aK = (aJ - o) << 3
	if aK == 0 {
		goto aj
	}
	cG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	base.MemoryFill(m, y+cG+o<<3, int32(0), aK)
aj:
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = cH
t:
	*(*int32)(unsafe.Add(a, uint32(Y+c))) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
u:
	m.G0 = b + 672
	return
g:
	if base.F64_lt(g, e) == 0 {
		a7 = af
		goto ak
	}
	ag = float64(0)
	I = g
al:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = I
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = an
	bW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	bY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bY
	Fn1761(m, b+656, b+352, b+336)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(c8, float64(0)) != 0 {
		goto am
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = I
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b1
	Fn1762(m, b+656, b+320, b+304)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	Fn1763(m, b+656, b+288, b+272, b+256)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
am:
	a4 = float64(1)
	a5 = base.F64_add(ag, a4)
	a6 = base.F64_add(I, a4)
	if base.F64_lt(a6, e) != 0 {
		ag = a5
		I = a6
		goto al
	}
	a7 = a5
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a7
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	Fn1926(m, b+656, b+240, b+224)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
	goto u
k:
	Fn3694(m, 42, 4816)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	goto H
a:
	return
I:
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bf
	Fn1514(m, b+656, b+416)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	s = c2
	goto J
L:
	aW = base.F64_add(l, D)
	if base.F64_lt(aW, float64(0)) == 0 {
		g = aW
		goto e
	}
	g = float64(0)
	goto e
Q:
	aZ = base.F64_add(l, F)
	if base.F64_lt(aZ, float64(0)) == 0 {
		e = aZ
		goto f
	}
	e = float64(0)
	goto f
N:
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bh
	Fn1514(m, b+656, b+400)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	t = c4
	goto O
R:
	h = af
	goto S
c:
	if base.F64_lt(g, e) == 0 {
		v = float64(0)
		goto an
	}
	p = j + x
	i = float64(0)
	f = g
ao:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto v
	}
	z = base.I32_trunc_sat_f64_s(f)
ap:
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cI) <= uint32(z) {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cJ) <= uint32(z) {
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bp = *(*int64)(unsafe.Add(a, uint32(j+cK+z<<3)))
	if bp == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = H
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto w
	}
	q = base.I32_trunc_sat_f64_u(f)
aq:
	if 2147483646 < uint32(q) {
		goto x
	}
	if base.F64_ne(f, base.F64_convert_i32_u(q)) != 0 {
		goto x
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cL) <= uint32(q) {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cM) <= uint32(q) {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = *(*int64)(unsafe.Add(a, uint32(j+cN+q<<3)))
	if k == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(k) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
j:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bL
as:
	if base.F64_gt(i, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto y
	}
	B = base.I32_trunc_sat_f64_u(i)
at:
	if 2147483646 < uint32(B) {
		goto z
	}
	if base.F64_ne(i, base.F64_convert_i32_u(B)) != 0 {
		goto z
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	Fn3771(m, c, B, b+128)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bP
d:
	a1 = float64(1)
	a2 = base.F64_add(i, a1)
	a3 = base.F64_add(f, a1)
	if base.F64_lt(a3, e) != 0 {
		i = a2
		f = a3
		goto ao
	}
	v = a2
an:
	if base.F64_gt(v, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto A
	}
	r = base.I32_trunc_sat_f64_u(v)
au:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = C + c
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aa) <= uint32(r) {
		ac = C
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(ab) <= uint32(r) {
		ac = C
		goto B
	}
	if uint32(aa) < uint32(ab) {
		goto av
	}
	aS = ab
aw:
	aT = (aS - r) << 3
	if aT == 0 {
		goto ax
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	base.MemoryFill(m, C+cT+r<<3, int32(0), aT)
ax:
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = cU
B:
	*(*int32)(unsafe.Add(a, uint32(ac+c))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
	goto u
o:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ay
	}
	ar = 2147483647
az:
	if base.F64_ne(g, g) != 0 {
		goto aA
	}
	as = ar
aB:
	O = as
	goto T
ay:
	ar = -2147483648
	goto az
aA:
	as = 0
	goto aB
p:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aC
	}
	at = 2147483647
aD:
	if base.F64_ne(e, e) != 0 {
		goto aE
	}
	au = at
aF:
	P = au
	goto U
aC:
	at = -2147483648
	goto aD
aE:
	au = 0
	goto aF
X:
	R = 2147483647
	goto Y
q:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aG
	}
	ax = 2147483647
aH:
	if base.F64_ne(h, h) != 0 {
		goto aI
	}
	ay = ax
aJ:
	az = ay
	goto Z
aG:
	ax = -2147483648
	goto aH
aI:
	ay = 0
	goto aJ
r:
	if base.F64_lt(u, float64(0)) != 0 {
		goto aK
	}
	aA = 2147483647
aL:
	if base.F64_ne(u, u) != 0 {
		goto aM
	}
	aB = aA
aN:
	S = aB
	goto aa
aK:
	aA = -2147483648
	goto aL
aM:
	aB = 0
	goto aN
C:
	cF = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(c)>>4)))) = uint8(cw)
	goto b
af:
	if c&8191 != 0 {
		goto b
	}
	goto C
ae:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[88]))
	U = cA + T*12
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if cB&8 == cz {
		aH = T
		goto aO
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aH = cC
aO:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	cE = base.I32_rem_u_s(c-aH<<13, cD)
	if cE == 0 {
		goto C
	}
	goto b
s:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aP
	}
	aI = 0
aQ:
	o = aI
	goto ag
aP:
	aI = -1
	goto aQ
ah:
	aJ = W
	goto ai
v:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aR
	}
	aL = 2147483647
aS:
	if base.F64_ne(f, f) != 0 {
		goto aT
	}
	aM = aL
aU:
	z = aM
	goto ap
aR:
	aL = -2147483648
	goto aS
aT:
	aM = 0
	goto aU
i:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = am
	goto j
h:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = f
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	bu = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	bw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	Fn1761(m, b+656, b+112, b+96)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(c7, float64(0)) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = H
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	bz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = i
	Fn1759(m, b+656, b+80, b+64)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bB
	if base.F64_gt(i, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto D
	}
	A = base.I32_trunc_sat_f64_u(i)
aV:
	if 2147483646 < uint32(A) {
		goto E
	}
	if base.F64_ne(i, base.F64_convert_i32_u(A)) != 0 {
		goto E
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	Fn3771(m, c, A, b)
	a = m.M
	goto d
w:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aW
	}
	aN = 0
aX:
	q = aN
	goto aq
aW:
	aN = -1
	goto aX
x:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	Fn1759(m, b+528, b+208, b+192)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto as
ar:
	if k&4398046511104 != 0 {
		aO = b + 656
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto j
D:
	if base.F64_gt(i, float64(0)) != 0 {
		goto aY
	}
	aP = 0
aZ:
	A = aP
	goto aV
aY:
	aP = -1
	goto aZ
E:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	Fn1764(m, b+656, b+48, b+32, b+16)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto d
y:
	if base.F64_gt(i, float64(0)) != 0 {
		goto a0
	}
	aQ = 0
a1:
	B = aQ
	goto at
a0:
	aQ = -1
	goto a1
z:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bV
	Fn1764(m, b+512, b+176, b+160, b+144)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto d
A:
	if base.F64_gt(v, float64(0)) != 0 {
		goto a2
	}
	aR = 0
a3:
	r = aR
	goto au
a2:
	aR = -1
	goto a3
av:
	aS = aa
	goto aw
}
func Fn1982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aB, T, aC, aD, bX, bY, bZ, t, b0, b1, b2, b3, f, b4, U, b5 int64
	var u, b6, b7, b8, b9, ca, cb, cc, cd, aE, ce, cf, aF, cg, ch, aG int64
	var ci, cj, aH, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, V, cv int64
	var E, W, g, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, j int64
	var cN, b, cO, aI, cP, k, X, aJ, l, F, Y, aK, aL, aM, aN, Z int32
	var aO, aa, v, aP, aQ, aR, aS, G, ab, w, aT, aU, aV, ac, ad, aW int32
	var aX, aY, aZ, a0, ae, H, a1, a2, cQ, a3, I, af, cR, a4, ag, a5 int32
	var a6, x, a7, a8, h, n, a9, ba, c, cS, bb, y, cT, cU, cV, bc int32
	var d, z, ah, ai, o, bd, J, be, cW, cX, bf, bg, A, aj, cY, bh int32
	var cZ, bi, ak, al, K, bj, bk, bl, L, am, N, c0, bm, B, bn, bo int32
	var c1, bp, bq, c2, br, an, c3, c4, bs, ao, bt, bu, C, bv, c5, c6 int32
	var ap, aq, ar, c7, bw, c8, p, c9, bx, da, db, dc, O, as, dd, de int32
	var by, bz, bA, bB, bC, P, df, at, au, dg, bD, bE, dh, Q, bF, di int32
	var bG, bH, dj, bI, bJ, av, aw, dk, D, bK, bL, bM, bN, dl, dm, dn int32
	var do, dp, dq, bO, bP, bQ, dr, ds, dt, du, bR, dv, dw, bS, bT, q int32
	var bU, ax, dx, dy, dz, bV, dA, dB, dC, dD int32
	var ay, dE, R, e, dF, az, dG, i, r, dH, dI, bW, dJ, S, aA, dK float64
	var dL, s float64
	_, _ = cS, cT
	aB = 0
	cN = m.G0
	b = cN - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	ay = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(T) != 7 {
		R = ay
		t = T
		goto j
	}
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		R = ay
		t = T
		goto j
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	aD = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	Fn1765(m, b+448, b+384, b+368)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	R = dE
	t = bZ
j:
	aI = base.I32_wrap_i64(t)
	if aI != 5 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = R
k:
	f = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b4
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.I32_wrap_i64(f)
	if k == 5 {
		h = 0
		goto l
	}
	X = base.I32_trunc_sat_f64_u(e)
	aJ = 2147483647
	if uint32(X) < uint32(aJ) {
		goto y
	}
	l = aJ
z:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(F+X)))
	if k != 67 {
		goto A
	}
	aK = 1
	aL = Y << (uint(aK) % 32)
	if aK <= aL {
		goto B
	}
	x = 374761393
g:
	a7 = (int32(uint32(x)>>15) ^ x) * -2048144777
	a8 = (int32(uint32(a7)>>13) ^ a7) * -1028477379
	h = int32(uint32(a8)>>16) ^ a8
l:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b5
	if U == 0 {
		goto c
	}
	n = base.I32_trunc_sat_f64_u(e)
	a9 = 2147483647
	if uint32(n) < uint32(a9) {
		goto C
	}
	ba = a9
D:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+416))
	cS = base.B2i32(k != 5)
	az = dF
	u = U
E:
	bb = base.I32_trunc_sat_f64_u(az)
	if u != 7 {
		goto F
	}
	if bb == 0 {
		goto c
	}
F:
	y = base.I32_wrap_i64(u)
	cT = base.B2i32(y != 33)
	if y != 33 {
		goto G
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	Fn1766(m, l0, b+160, b+144, b+128)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
h:
	m.G0 = b + 480
	return
b:
	return
x:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = R
	if aI&-129 == 67 {
		b0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = b0
		b1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = b1
		goto k
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	Fn1506(m, b+448, b+352)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	goto k
y:
	l = X
	goto z
A:
	ae = Y + l
	if Y < 4 {
		I = l
		af = 374761393
		goto H
	}
	H = l
	a1 = 374761393
I:
	a2 = H + 4
	cQ = *(*int32)(unsafe.Add(a, uint32(F+4+H)))
	a3 = base.I32_rotl(cQ*-1028477379+a1, int32(17)) * 668265263
	if H+8 <= ae {
		H = a2
		a1 = a3
		goto I
	}
	I = a2
	af = a3
H:
	if ae == I {
		ag = af
		goto J
	}
	cR = *(*int32)(unsafe.Add(a, uint32(F+I)+4))
	a4 = -1
	ag = base.I32_rotl(cR&int32(int64(a4<<(uint((ae-I)<<3)%32))^int64(a4))*-1028477379+af, int32(17)) * 668265263
J:
	a5 = (int32(uint32(ag)>>15) ^ ag) * -2048144777
	a6 = (int32(uint32(a5)>>13) ^ a5) * -1028477379
	h = int32(uint32(a6)>>16) ^ a6
	goto l
B:
	aM = aL + l
	aN = 0
	Z = aN
	aO = aN
	aa = 374761393
	v = l + 2
K:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(F+v+2))))
	aQ = int32(int64(aP&255<<(uint(Z)%32)) | int64(aO))
	aR = Z + 8
	if aR != 32 {
		G = aR
		ab = aQ
		w = aa
		goto L
	}
	aS = 0
	G = aS
	ab = aS
	w = base.I32_rotl(aQ*-1028477379+aa, int32(17)) * 668265263
L:
	aT = int32(uint32(aP) >> 8)
	if aT == 0 {
		ac = G
		ad = ab
		goto M
	}
	aU = int32(int64(aT<<(uint(G)%32)) | int64(ab))
	aV = G + 8
	if aV == 32 {
		goto N
	}
	ac = aV
	ad = aU
M:
	if aM <= v {
		goto O
	}
	aY = ac
	aZ = ad
	a0 = w
P:
	Z = aY
	aO = aZ
	aa = a0
	v = v + 2
	goto K
O:
	if ac == 0 {
		x = w
		goto g
	}
	x = base.I32_rotl(ad*-1028477379+w, int32(17)) * 668265263
	goto g
N:
	aW = base.I32_rotl(aU*-1028477379+w, int32(17)) * 668265263
	aX = 0
	if v < aM {
		aY = aX
		aZ = aX
		a0 = aW
		goto P
	}
	x = aW
	goto g
c:
	if k != 1 {
		goto Q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch bS + -67 {
	case 0:
		goto m
	case 1, 2, 3, 4:
		goto R
	case 5:
		goto S
	default:
	}
	if bS == 195 {
		goto m
	}
R:
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cD
	Fn1759(m, b+464, b+16, b)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
f:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+464))
	s = dL
	j = cM
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	goto h
C:
	ba = n
	goto D
G:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cd
	Fn1767(m, b+464, b+336)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+464))
	bc = base.I32_trunc_sat_f64_u(dG)
	if bc == 0 {
		goto a
	}
	d = c + bc
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if z != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = ah * 20
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = ai + o
	if k != 5 {
		goto U
	}
	if ai < 1 {
		goto a
	}
	J = o
V:
	be = c + J
	cW = *(*int32)(unsafe.Add(a, uint32(be+4)))
	if cW != ba {
		goto W
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(be+18))))
	if cX&255 == 5 {
		p = J
		goto e
	}
W:
	bf = J + 20
	if bf < bd {
		J = bf
		goto V
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	co = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = co
	if y == 7 {
		goto n
	}
	if y != 33 {
		goto X
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cq
	Fn1769(m, b+448, b+192)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+456))
	dH = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bW = dH
	V = cr
Y:
	if base.I32_wrap_i64(V) != 0 {
		S = bW
		E = V
		goto Z
	}
aa:
	Fn1880(m, b+464, y)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	S = dJ
	E = cv
Z:
	if base.I32_trunc_sat_f64_u(S) == bb {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	if E != 0 {
		az = S
		u = E
		goto E
	}
	goto c
o:
	bL = bK & 65535
	if bL != 0 {
		goto ab
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = D * 20
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c+bM+bN+16))))
	if dl&1 == 0 {
		goto c
	}
	bO = bM
	bP = bN + 8
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	bQ = *(*int32)(unsafe.Add(a, uint32(c+bP+bO)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(bQ)
	if bQ != 0 {
		goto ad
	}
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto h
i:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	D = aw + -1
	bK = dk
	goto o
p:
	if av == 0 {
		goto a
	}
	aw = av
	goto i
q:
	if base.F64_lt(r, float64(0)) != 0 {
		goto ae
	}
	bI = 2147483647
af:
	if base.F64_ne(r, r) != 0 {
		goto ag
	}
	bJ = bI
ah:
	av = bJ
	goto p
T:
	if k != 5 {
		goto ai
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bx == 0 {
		goto a
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[89]))
	dc = *(*int32)(unsafe.Add(a, uint32(c+db+z*24)+8))
	O = c + 17 + dc
	as = da
aj:
	dd = *(*int32)(unsafe.Add(a, uint32(O+-5)))
	if dd != n {
		goto ak
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if de&255 == 5 {
		D = as
		bK = z
		goto o
	}
ak:
	by = as + 1
	if bx != by {
		O = O + 12
		as = by
		goto aj
	}
	goto a
e:
	if p == 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = base.F64_add(base.F64_div(base.F64_convert_i32_s(p-c9), float64(20)), float64(1))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto q
	}
	av = base.I32_trunc_sat_f64_s(r)
	goto p
U:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bg&8 != 0 {
		goto al
	}
	if ai < 1 {
		goto a
	}
	A = o
am:
	aj = c + A
	cY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cY != h {
		goto an
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if bh == n {
		p = A
		goto e
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(aj+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	ce = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cf
	cZ = Fn3787(m, b+256, b+240)
	a = m.M
	if cZ != 0 {
		p = A
		goto e
	}
an:
	bi = A + 20
	if bi < bd {
		A = bi
		goto am
	}
	goto a
al:
	if bg&32 == 0 {
		goto ao
	}
	ak = c + o
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+19)))
	K = al & 31
	bj = int32(1) << (uint(al) % 32)
	if bj < 16 {
		L = 0
		goto r
	}
	if 15 < uint32(K) {
		goto ap
	}
	i = base.F64_convert_i32_u(int32(5) << (uint(K) % 32))
aq:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto s
	}
	L = base.I32_trunc_sat_f64_s(i)
r:
	am = int32(int64(ak) + int64(int32(20)<<(uint(al)%32)))
	if L == 0 {
		goto ar
	}
	base.MemoryFill(m, am, int32(0), L)
ar:
	if ah < 1 {
		goto as
	}
	N = 0
at:
	c0 = *(*int32)(unsafe.Add(a, uint32(ak+N*20)))
	bm = c0
au:
	B = bm & int32(int64(int32(2)<<(uint(K)%32))+int64(int32(-1)))
	if bj < 32769 {
		goto av
	}
	bn = 2
	bo = am + int32(uint32(B)>>(uint(bn)%32))*20 + B<<(uint(bn)%32)&12
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if c1 != 0 {
		goto t
	}
	bp = N + 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	an = bp
aw:
	if an != ah {
		N = an
		goto at
	}
as:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	c4 = c3 & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(c4)
ao:
	bs = c + o
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+19)))
	bt = int32(int64(bs) + int64(int32(20)<<(uint(ao)%32)))
	bu = h
ax:
	C = bu & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ao)%32) < 32769 {
		goto ay
	}
	bv = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(bt+int32(uint32(C)>>(uint(bv)%32))*20+C<<(uint(bv)%32)&12)))
	ap = c5
az:
	if ap == 0 {
		goto a
	}
	aq = o + -20 + ap*20
	ar = c + aq
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if c7 != h {
		goto aA
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bw == n {
		p = aq
		goto e
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(bw)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aF
	cg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	c8 = Fn3787(m, b+288, b+272)
	a = m.M
	if c8 != 0 {
		p = aq
		goto e
	}
aA:
	bu = C + 1
	goto ax
s:
	if base.F64_lt(i, float64(0)) != 0 {
		goto aB
	}
	bk = 2147483647
aC:
	if base.F64_ne(i, i) != 0 {
		goto aD
	}
	bl = bk
aE:
	L = bl
	goto r
ap:
	i = base.F64_convert_i32_s(int32(10) << (uint(K) % 32))
	goto aq
aB:
	bk = -2147483648
	goto aC
aD:
	bl = 0
	goto aE
aF:
	br = N + 1
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(br)
	an = br
	goto aw
t:
	bm = B + 1
	goto au
av:
	bq = am + B>>3*20 + B<<1&14
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if c2 == 0 {
		goto aF
	}
	goto t
ay:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bt+C>>3*20+C<<1&14))))
	ap = c6
	goto az
ai:
	if z == 1 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[89]))
	bA = z * 24
	bB = bz + bA
	bC = c + bB
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+6)))
	if 11 < uint32(P) {
		goto aG
	}
	if P == 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	at = c + df + 8
	au = 0
aH:
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	if dg == h {
		goto aI
	}
	bD = au + 1
	if P != bD {
		at = at + 12
		au = bD
		goto aH
	}
	goto a
u:
	di = *(*int32)(unsafe.Add(a, uint32(c+bF+bA)+8))
	bG = c + di + Q*12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH == n {
		aw = Q
		goto i
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(bG+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(bH)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aG
	ci = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cj
	dj = Fn3787(m, b+320, b+304)
	a = m.M
	if dj == 0 {
		goto a
	}
	aw = Q
	goto i
aI:
	Q = au + 1
	bF = bz
	goto u
aG:
	bE = Fn2050(m, bB, P, h)
	a = m.M
	if bE == 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, _consts[89]))
	Q = bE
	bF = dh
	goto u
ae:
	bI = -2147483648
	goto af
ag:
	bJ = 0
	goto ah
ab:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[89]))
	do = *(*int32)(unsafe.Add(a, uint32(c+dn+bL*24)+8))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c+do+D*12+16))))
	if dp&1 == dm {
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = dq
	bP = D<<3 + D&-8 + 8
	goto ac
ad:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	Fn2475(m, l0, b+224, b+208)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	goto h
n:
	dI = *(*float64)(unsafe.Add(a, uint32(b)+464))
	bR = c + base.I32_trunc_sat_f64_u(dI)
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(bR)+5)))
	dv = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bW = base.F64_convert_i32_s(dv)
	V = cu
	goto Y
X:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	Fn1767(m, b+464, b+176)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if du != 7 {
		goto aa
	}
	goto n
m:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	Fn1679(m, b+464, b+80, b+64)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto b
	}
	goto f
Q:
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	Fn1759(m, b+464, b+112, b+96)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	goto f
S:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto v
	}
	q = base.I32_trunc_sat_f64_u(e)
aJ:
	if 2147483646 < uint32(q) {
		goto w
	}
	if base.F64_ne(e, base.F64_convert_i32_u(q)) != 0 {
		goto w
	}
	aA = float64(0)
	W = 0
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = bU + base.I32_trunc_sat_f64_u(dK)
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(dx) <= uint32(q) {
		s = aA
		j = W
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(dy) <= uint32(q) {
		s = aA
		j = W
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	g = *(*int64)(unsafe.Add(a, uint32(bU+dz+q<<3)))
	if g == 0 {
		s = aA
		j = W
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto aK
	}
	s = base.F64_reinterpret_i64(g)
	j = 1
	goto d
v:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aL
	}
	bT = 0
aM:
	q = bT
	goto aJ
aL:
	bT = -1
	goto aM
w:
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	Fn1759(m, b+464, b+48, b+32)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto b
	}
	goto f
aK:
	if g&4398046511104 != 0 {
		bV = b + 464
		*(*int64)(unsafe.Add(a, uint32(bV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	s = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	j = int64(uint64(g)>>43) & 255
	goto d
}
func Fn2090(m *base.Module, l0 float64) float64 {
	t := m.M
	var a, u, j, k, l, n, o, b, c, p, q, v, e, f, r float64
	var s, d int64
	var g, h, i int32
	a = base.F64_add(l0, float64(-1416.0996898839683))
	if base.F64_ne(a, a) != 0 {
		e = a
		goto a
	}
	s = base.I64_reinterpret_f64(a)
	g = base.I32_wrap_i64(int64(uint64(s) >> 63))
	d = int64(uint64(s)>>32) & 2147483647
	if 1082532650 < uint64(d) {
		goto c
	}
	if uint64(d) <= 1071001154 {
		goto d
	}
	if uint64(d) <= 1072734898 {
		goto e
	}
f:
	u = *(*float64)(unsafe.Add(t, uint32(g<<3)+uint32(_consts[90])))
	h = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), u))
g:
	j = base.F64_convert_i32_s(h)
	k = base.F64_add(a, base.F64_mul(j, float64(-0.6931471803691238)))
	l = base.F64_mul(j, float64(1.9082149292705877e-10))
	n = k
	i = h
	o = l
	b = base.F64_sub(k, l)
h:
	c = base.F64_mul(b, b)
	p = base.F64_sub(b, base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	q = base.F64_add(base.F64_add(n, base.F64_sub(base.F64_div(base.F64_mul(b, p), base.F64_sub(float64(2), p)), o)), float64(1))
	if i == 0 {
		e = q
		goto a
	}
	v = Fn3834(m, q, i)
	t = m.M
	f = v
b:
	r = float64(2.247116418577895e+307)
	return base.F64_mul(base.F64_mul(f, r), r)
a:
	f = e
	goto b
i:
	e = base.F64_add(a, float64(1))
	goto a
e:
	h = g ^ 1 - g
	goto g
d:
	if uint64(d) <= 1043333120 {
		goto i
	}
	n = a
	i = 0
	o = float64(0)
	b = a
	goto h
c:
	if 2146435072 < uint64(d) {
		e = a
		goto a
	}
	if base.F64_gt(a, float64(709.782712893384)) != 0 {
		f = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	if base.F64_lt(a, float64(-745.1332191019411)) == 0 {
		goto f
	}
	f = float64(0)
	goto b
}
func Fn2287(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var X, a, Y, Z, aa, ab, ac, ad, ae, af, ag, i, p, g, h, ah int32
	var ai, aj, ak, al, q, e, am, an, ao, r, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, j, aC, aD, aE, aF, s, aG int32
	var c, t, u, aH, aI, k, aJ, aK, aL, v, w, aM, aN, aO, aP, aQ int64
	var aR, aS, l, aT, aU, aV, aW, aX, aY, aZ, a0, x, y, a1, a2, n int64
	var a3, a4, a5, a6, z, a7, a8, A, a9, ba, bb, bc, B, C, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, f, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, D, E, bF, F, bG int64
	var bH, bI, bJ, bK, o, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var G, bW, bX, bY, H, I, J, K, L, bZ, b0, N, b1, b2, O, P int64
	var b3, b4, Q, R, b5, b6, b7, b8, b9, S, ca, cb, cc, cd, ce, T int64
	var cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, d, cq, cr, cs, U, V, W, ct, cu, cv, cw float64
	var cx, cy, cz float64
	_ = ah
	X = m.G0
	a = X - 3136
	m.G0 = a
	if 33030144 <= uint32(a+1088) {
		goto h
	}
	Y = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(Y-(a+1088)) < 131073 {
		goto h
	}
	Fn1427(m, a+1088)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = t
	u = 4690126689781415936
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = u
	aH = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = u
	Fn2472(m, a+1072, a+688, a+672)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = k
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aJ
	if k == 1 {
		goto u
	}
	if base.I32_wrap_i64(k) == 1 {
		goto i
	}
v:
	v = 1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = v
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = w
	aM = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = v
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aP
	Fn2467(m, a+1024, a+656, a+640, a+624)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
w:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aS
	l = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = l
	if l == 1 {
		goto x
	}
	if base.I32_wrap_i64(l) == 1 {
		goto j
	}
y:
	aT = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aW
	Fn2470(m, a+832, a+608, a+592)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aY
z:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = a0
	x = 4690153902694203392
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = y
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = y
	Fn2472(m, a+992, a+576, a+560)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = n
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = a3
	if n == 1 {
		goto A
	}
	if base.I32_wrap_i64(n) == 1 {
		goto k
	}
B:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if a6 != 1 {
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	co = *(*float64)(unsafe.Add(b, uint32(a)+992))
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_add(co, float64(3))
D:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bc
	Fn2470(m, a+976, a+512, a+496)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = B
	C = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = B
	bd = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = be
	Fn2240(m, a+960, a+480, a+464)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	cp = *(*float64)(unsafe.Add(b, uint32(a)+960))
	p = base.I32_trunc_sat_f64_u(cp)
	g = i + p
	h = *(*int32)(unsafe.Add(b, uint32(a)+968))
	ah = base.B2i32(h != 72)
	d = float64(0)
E:
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = d
	if h != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	ai = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(ai)
G:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if bj != 1 {
		goto l
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if bk != 1 {
		goto l
	}
	cq = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	cr = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	if base.F64_lt(cq, cr) != 0 {
		goto m
	}
b:
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = d
	if h != 72 {
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	aw = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(aw)
I:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if bQ != 1 {
		goto n
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if bR != 1 {
		goto n
	}
	ct = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	cu = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	if base.F64_lt(ct, cu) != 0 {
		goto o
	}
J:
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = 0
K:
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = Q
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = R
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	cw = *(*float64)(unsafe.Add(b, uint32(a)+944))
	Fn2467(m, a+832, a+96, a+80, a+64)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = S
	ca = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ca
	if S != 1 {
		goto p
	}
	if b9 != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	cx = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_add(cx, cw)
	s = 1
L:
	if s == 0 {
		goto q
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if cg != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	cy = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	cz = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(cy, cz)
c:
	m.G0 = a + 3136
	return
a:
	return
i:
	aK = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aL
	goto w
u:
	cl = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	if base.F64_ne(cl, float64(-1)) != 0 {
		goto v
	}
	goto i
j:
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = 0
	goto z
x:
	cm = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	if base.F64_ne(cm, float64(-1)) != 0 {
		goto y
	}
	goto j
k:
	a4 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a5
	goto c
A:
	cn = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	if base.F64_ne(cn, float64(-1)) != 0 {
		goto B
	}
	goto k
C:
	z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = z
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a8
	A = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = z
	Fn1974(m, a+1040, a+544, a+528)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto D
F:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bg
	Fn2465(m, a+832, a+448)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bi
	goto G
m:
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = d
	if h != 72 {
		goto M
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto r
	}
	e = base.I32_trunc_sat_f64_u(d)
N:
	if 2147483646 < uint32(e) {
		goto s
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(b, uint32(g)))
	if uint32(am) <= uint32(e) {
		goto d
	}
	an = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if uint32(an) <= uint32(e) {
		goto d
	}
	ao = *(*int32)(unsafe.Add(b, uint32(g)+4))
	f = *(*int64)(unsafe.Add(b, uint32(i+ao+e<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = f
e:
	E = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = E
	bF = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bF
	if base.I32_wrap_i64(E) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(p)
	F = 72
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = F
	bG = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bG
	Fn2157(m, a+912, a+304, e)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
P:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bI
f:
	at = *(*int32)(unsafe.Add(b, uint32(a)+936))
	if at != 72 {
		goto Q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	cs = *(*float64)(unsafe.Add(b, uint32(a)+928))
	au = *(*int32)(unsafe.Add(b, uint32(i+base.I32_trunc_sat_f64_u(cs))))
	U = base.F64_convert_i32_u(au)
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = U
	W = U
R:
	if base.F64_eq(W, float64(1)) != 0 {
		goto b
	}
t:
	d = base.F64_add(d, float64(1))
	goto E
l:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bo
	ak = Fn3800(m, a+432, a+416)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != -1 {
		goto b
	}
	goto m
d:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = D
	goto e
M:
	if h&-129 != 67 {
		goto S
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bw
	Fn1679(m, a+832, a+368, a+352)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = by
	goto f
r:
	if base.F64_gt(d, float64(0)) != 0 {
		goto T
	}
	q = 0
U:
	e = q
	goto N
T:
	q = -1
	goto U
s:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bs
	Fn2471(m, a+928, a+336, a+320)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
O:
	if f&4398046511104 != 0 {
		r = a + 832
		*(*int64)(unsafe.Add(b, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
S:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bC
	Fn2471(m, a+832, a+400, a+384)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bE
	goto f
V:
	if base.I32_wrap_i64(o) != 1 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(V) == 1 {
		goto b
	}
	goto t
Q:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bK
	Fn2465(m, a+832, a+288)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = o
	bL = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bL
	V = *(*float64)(unsafe.Add(b, uint32(a)+912))
	if o != 1 {
		goto V
	}
	W = V
	goto R
H:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bN
	Fn2465(m, a+832, a+272)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bP
	goto I
o:
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = d
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = G
	bW = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	bY = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bY
	Fn2470(m, a+832, a+224, a+208)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = I
	J = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = H
	Fn2269(m, a+896, a+192, a+176)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+904))
	if j < 6 {
		goto g
	}
	cv = *(*float64)(unsafe.Add(b, uint32(a)+896))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cv) == 0) != 0 {
		goto g
	}
	if j|128 == 195 {
		goto g
	}
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = L
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b0
	N = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	Fn1765(m, a+880, a+160, a+144)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
W:
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = O
	P = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = O
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b4
	Fn1710(m, a+944, a+128, a+112)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto K
n:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bV
	ay = Fn3800(m, a+256, a+240)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != -1 {
		goto J
	}
	goto o
g:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = b2
	goto W
p:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ce
	Fn1974(m, a+832, a+48, a+32)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = T
	cf = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cf
	s = base.B2i32(T == 1)
	goto L
q:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a))) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ck
	Fn1974(m, l0, a+16, a)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
	goto c
}

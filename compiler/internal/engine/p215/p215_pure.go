package p215

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p214"
	"math"
	"unsafe"
)

func Fn393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, ad, e, d, f, D, ae, af, ag, ah, ai int32
	var aj, ak, al, am, E, an, ao, F, ap, aq, ar, G, as, at, au, av int32
	var g, h, H, aw, ax, ay, az, I, aA, aB, aC, J, aD, aE, aF, aG int32
	var i, j, K, aH, aI, aJ, aK, aL, aM, L, aN, aO, aP, aQ, k, l int32
	var N, O, aR, aS, aT, aU, aV int32
	var c, aW, aX, aY, aZ, a0, a1, P, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, Q, bm, q, R int64
	var bn, r, bo, bp, bq, br, n, bs, s, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, S, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, T int64
	var bO, t, bP, bQ, bR, bS, o, bT, u, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, U, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, p, cj, v, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var V, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, W int64
	var w, X, cF, cG, cH, cI, x, cJ, y, cK, cL, z, cM, A, B, cN float64
	var C float64
	Y = m.G0
	b = Y - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+1120)) < 131073 {
		goto d
	}
	Fn8678(m, b+1120)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	c = 0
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
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aX
	Fn10157(m, b+1104, b+864, 214592, 4581024)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aZ
	Fn10157(m, b+1088, b+848, 165592, 4581096)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a1
	Fn10157(m, b+1072, b+832, 368, 4581168)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	w = *(*float64)(unsafe.Add(a, uint32(d)+216))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = w
	X = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	P = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if P != 1 {
		goto k
	}
	if f != 1 {
		goto b
	}
	if base.F64_eq(X, w) != 0 {
		goto c
	}
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 3184
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 97192)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bb
	Fn10157(m, b+1056, b+752, 214592, 4581240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bd
	Fn10157(m, b+1040, b+736, 368, 4581312)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bf
	Fn10157(m, b+1024, b+720, 368, 4581384)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bh
	aj = Fn10129(m, b+704, 123520, 4)
	a = m.M
	if aj != 0 {
		goto l
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bj
	ak = Fn10129(m, b+464, 605352, 6)
	a = m.M
	if ak != 0 {
		goto m
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	al = Fn10129(m, b+224, 605368, 7)
	a = m.M
	if al == 0 {
		goto b
	}
	cF = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cF
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	Fn10157(m, b+992, b+208, 605368, 4582032)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if q == 0 {
		goto n
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+992))
	E = base.I32_trunc_sat_f64_u(cG)
	if q != 7 {
		goto g
	}
	if E != 0 {
		goto g
	}
n:
	Fn10017(m, 42, 97192)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	D = base.I32_wrap_i64(P)
	if D&-129 != 67 {
		goto o
	}
	if f&127 == 67 {
		goto p
	}
o:
	if D != f {
		goto b
	}
	if f != 4 {
		goto q
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a5
	ae = Fn10146(m, b+816, b+800)
	a = m.M
	if ae == 0 {
		goto c
	}
	goto b
p:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a9
	af = Fn10130(m, b+784, b+768)
	a = m.M
	if af == 0 {
		goto b
	}
	goto c
q:
	if base.I32_trunc_sat_f64_u(X) == base.I32_trunc_sat_f64_u(w) {
		goto c
	}
	goto b
g:
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cg
	Fn10157(m, b+976, b+192, 214592, 4582104)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ci
	Fn10157(m, b+3168, b+176, 128032, 4582176)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if p == 0 {
		goto r
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if p != 7 {
		C = B
		v = p
		goto h
	}
	if base.I32_trunc_sat_f64_u(B) != 0 {
		C = B
		v = p
		goto h
	}
r:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	L = e + aM
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[2]))))
	cN = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	C = cN
	v = cj
h:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = C
	if base.I32_wrap_i64(q) != 72 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+E)+12))
	if aN == 0 {
		goto t
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	Fn10157(m, b+944, b+96, 111680, 4582248)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cr
	Fn9870(m, b+3168, b+80, b+64, b+48)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
m:
	cK = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cK
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bO
	Fn10157(m, b+992, b+448, 605352, 4581744)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if t == 0 {
		goto e
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+992))
	I = base.I32_trunc_sat_f64_u(cL)
	if t != 7 {
		goto u
	}
	if I == 0 {
		goto e
	}
u:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
	Fn10157(m, b+976, b+432, 214592, 4581816)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	Fn10157(m, b+3168, b+416, 128032, 4581888)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if o == 0 {
		goto v
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if o != 7 {
		A = z
		u = o
		goto i
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		A = z
		u = o
		goto i
	}
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	J = e + aC
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[2]))))
	cM = *(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	A = cM
	u = bT
i:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = A
	if base.I32_wrap_i64(t) != 72 {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+I)+12))
	if aD == 0 {
		goto x
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bV
	Fn10157(m, b+944, b+336, 111680, 4581960)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b1
	Fn9870(m, b+3168, b+320, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
l:
	cH = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cH
	R = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = R
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bn
	Fn10157(m, b+992, b+688, 123520, 4581456)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if r == 0 {
		goto f
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+992))
	F = base.I32_trunc_sat_f64_u(cI)
	if r != 7 {
		goto y
	}
	if F == 0 {
		goto f
	}
y:
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bp
	Fn10157(m, b+976, b+672, 214592, 4581528)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = br
	Fn10157(m, b+3168, b+656, 128032, 4581600)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if n == 0 {
		goto z
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if n != 7 {
		y = x
		s = n
		goto j
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		y = x
		s = n
		goto j
	}
z:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	G = e + ar
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[2]))))
	cJ = *(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	y = cJ
	s = bs
j:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = y
	if base.I32_wrap_i64(r) != 72 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+F)+12))
	if as == 0 {
		goto B
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bu
	Fn10157(m, b+944, b+576, 111680, 4581672)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bA
	Fn9870(m, b+3168, b+560, b+544, b+528)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
A:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bH
	Fn10157(m, b+928, b+640, 111680, 6262224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bN
	Fn9870(m, b+3168, b+624, b+608, b+592)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
B:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	g = Fn10049(m, av, 72)
	a = m.M
	h = e + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	H = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	bB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bC
	Fn10109(m, g, H, b+512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(g)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	bD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bF
	Fn9301(m, b+3168, b+496, b+480)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
w:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
	Fn10157(m, b+928, b+400, 111680, 6262296)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ce
	Fn9870(m, b+3168, b+384, b+368, b+352)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
x:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	i = Fn10049(m, aG, 72)
	a = m.M
	j = e + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	K = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	Fn10109(m, i, K, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(i)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b6
	Fn9301(m, b+3168, b+256, b+240)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
s:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cy
	Fn10157(m, b+928, b+160, 111680, 6262368)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cE
	Fn9870(m, b+3168, b+144, b+128, b+112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
t:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	k = Fn10049(m, aQ, 72)
	a = m.M
	l = e + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	N = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + N
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	cs = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	Fn10109(m, k, O, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(k)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	cu = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b))) = cw
	Fn9301(m, b+3168, b+N, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn562(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var an, b, ao, ap, d, f, aq, ar, v, h, y, as, at, au, av, w int32
	var i, z, aw, ax, A, l, ay, B, az, aA, C, n, aB, D, aC, aD int32
	var E, o, aE, F, aF, aG, aH, aI, x, j, G, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, p, aS, H, aT, aU, I, e, J, aV, aW int32
	var c, K, aX, q, L, N, aY, aZ, a0, O, a1, a2, a3, P, a4, a5 int64
	var r, Q, k, R, S, a6, a7, a8, T, a9, ba, bb, bc, U, bd, be int64
	var bf, bg, V, bh, bi, bj, bk, W, bl, bm, bn, X, bo, bp, s, Y int64
	var Z, bq, br, bs, aa, bt, bu, bv, ab, bw, bx, ac, t, by, ad, bz int64
	var g, bA, bB, u, bC, bD, bE, bF, bG, bH, bI, ae, bJ, bK, bL, bM int64
	var af, bN, bO, bP int64
	var bQ, bR, ag, bS, bT, ah, ai, aj, ak, bU, bV, al, bW, bX, bY, am float64
	var bZ float64
	an = m.G0
	b = an - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+1360)) < 131073 {
		goto b
	}
	Fn8678(m, b+1360)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	f = d + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	bQ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = K
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aX
	Fn10157(m, b+1328, b+648, 129440, 2726016)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = q
	L = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = N
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aZ
	Fn9870(m, b+1312, b+632, b+616, b+600)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	v = 2
	Fn9120(m, b+1312, v)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	h = d + base.I32_trunc_sat_f64_u(ag)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bR
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(v)
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if y != 0 {
		goto c
	}
	as = Fn10115(m, 149728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(as)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = O
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a3
	Fn9394(m, b+976, b+584, 2129136, b+568)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	bS = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bS
	P = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	Fn10157(m, b+1280, b+552, 129096, 2726088)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = r
	Q = 4683281267825836032
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Q
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = k
	R = 4683279068802580480
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k
	S = 4683280168314208256
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	Fn9933(m, b+976, b+536, b+520, b+504, b+488, b+472)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+976))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	w = 2
	Fn9120(m, b+1264, w)
	a = m.M
	ah = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	i = d + base.I32_trunc_sat_f64_u(ah)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = bT
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(w)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if z != 0 {
		goto e
	}
	aw = Fn10115(m, 149760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aw)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	Fn9394(m, b+976, b+456, 2129208, b+440)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	A = 2
	Fn9120(m, b+1248, A)
	a = m.M
	ai = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	l = d + base.I32_trunc_sat_f64_u(ai)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 0
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ay)
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if B != 0 {
		goto g
	}
	az = Fn10115(m, 149792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(az)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bf
	Fn9394(m, b+976, b+424, 2129280, b+408)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
h:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	C = 2
	Fn9120(m, b+1232, C)
	a = m.M
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	n = d + base.I32_trunc_sat_f64_u(aj)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 0
	aB = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aB)
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if D != 0 {
		goto i
	}
	aC = Fn10115(m, 149816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aC)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	Fn9394(m, b+976, b+392, 2129352, b+376)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
j:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	E = 2
	Fn9120(m, b+1216, E)
	a = m.M
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	o = d + base.I32_trunc_sat_f64_u(ak)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 0
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aE)
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if F != 0 {
		goto k
	}
	aF = Fn10115(m, 149840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aF)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	Fn9394(m, b+976, b+360, 2129424, b+344)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
l:
	bU = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = bU
	X = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	Fn10157(m, b+1184, b+328, 129440, 2726160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = s
	Y = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	Fn9870(m, b+976, b+312, b+296, b+280)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+984))
	x = 2
	Fn9120(m, b+1168, x)
	a = m.M
	al = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	j = d + base.I32_trunc_sat_f64_u(al)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bV
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(x)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if G != 0 {
		goto m
	}
	aJ = Fn10115(m, 149864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aJ)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bv
	Fn9394(m, b+976, b+264, 2129496, b+248)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
n:
	bW = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = bW
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	Fn10157(m, b+1136, b+232, 129464, 2726232)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	aN = Fn10113(m, aM+442, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aN)
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ac
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	by = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = by
	Fn9881(m, b+1104, b+216, b+200)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bX
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	Fn10157(m, b+1072, b+184, 129072, 2726520)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = -536561674252040
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = -536561674256632
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = -536561674252656
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = -536561674252448
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = -536561674252480
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bB
	Fn9895(m, b+1056, b+168, b+152, b+136, 5, b+712)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	Fn9876(m, b+976, b+120, b+104, b+88, b+72)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+984))
	Fn9120(m, b+1040, 2)
	a = m.M
	am = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	p = d + base.I32_trunc_sat_f64_u(am)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(bI)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = bY
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aS)
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if H != 0 {
		goto o
	}
	aT = Fn10115(m, 149896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+680)) = base.F64_convert_i32_u(aT)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn9394(m, b+976, b+56, 2129568, b+40)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
p:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	I = 7
	Fn9120(m, l0, I)
	a = m.M
	bZ = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = d + base.I32_trunc_sat_f64_u(bZ)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(bx)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bk)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(bM)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = ah
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ag
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ai
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = aj
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = ak
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = al
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = am
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if J != 0 {
		goto q
	}
	aV = Fn10115(m, 149960)
	a = m.M
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+664)) = base.F64_convert_i32_u(aV)
	bN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	Fn9394(m, b+976, b+24, 2129640, b+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
r:
	m.G0 = b + 3408
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(y)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(z)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(B)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(D)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(F)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(G)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(H)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(J)
	goto r
}
func Fn895(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aC, b, aD, aE, C, c, f, aF, g, u, aG, D, E, F, aH, aI int32
	var aJ, aK, aL, G, h, aM, i, v, aN, H, I, J, aO, aP, aQ, K int32
	var j, aR, k, w, aS, L, N, O, aT, aU, aV, l, n, P, aW, aX int32
	var Q, o, aY, p, x, aZ, R, S, T, a0, a1, a2, U, q, a3, r int32
	var y, a4, V, W, X, a5, a6, a7, a8, z, Y, s, a9, t, A, ba int32
	var Z, aa, ab, bb, bc, bd, be, bf, bg, bh, bi, B, e, ac, bj, bk int32
	var d, bl, bm, bn, bo, ad, ae, af, ag, bp, bq, br, bs, ah, ai, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, aj, ak, bD, bE, al, bF, bG int64
	var bH, bI, bJ, am, an, bK, bL, bM, bN, ao, ap, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, aq, ar, bY, bZ, as, at, b0, b1, au, b2, b3 int64
	var b4, b5, b6, b7, av, aw, ax, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, ay, cA, cB, cC int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, az, aA, cO, cP, aB float64
	var cQ, cR, cS float64
	aC = m.G0
	b = aC - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aD-(b+848)) < 131073 {
		goto b
	}
	Fn8678(m, b+848)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cD = *(*float64)(unsafe.Add(a, uint32(l1)))
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bl == 7 {
		goto j
	}
	f = C
k:
	if f == 0 {
		g = C
		goto l
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aF
l:
	if g == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[14])))
	if int32(uint32(u)>>16) != g {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	D = c + aG
	E = u & 65535
	F = E << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bm
	cE = *(*float64)(unsafe.Add(a, uint32(D+F+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cE
m:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ad
	Fn10157(m, b+816, b+544, 263016, 3187896)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if aJ != 72 {
		goto n
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cF))+12))
	if aK == 0 {
		goto o
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af
	Fn10157(m, b+768, b+432, 111680, 3187968)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	G = 0
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto p
	}
	h = G
q:
	if h == 0 {
		i = G
		goto r
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aM
r:
	if i == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[15])))
	if int32(uint32(v)>>16) != i {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	H = c + aN
	I = v & 65535
	J = I << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bq
	cH = *(*float64)(unsafe.Add(a, uint32(H+J+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cH
s:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ah
	Fn10157(m, b+736, b+400, 128016, 3188112)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	Fn9870(m, b+800, b+384, b+368, b+352)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
t:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
u:
	U = 0
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bU == 7 {
		goto v
	}
	q = U
w:
	if q == 0 {
		r = U
		goto x
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = a3
x:
	if r == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[16])))
	if int32(uint32(y)>>16) != r {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	V = c + a4
	W = y & 65535
	X = W << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bV
	cN = *(*float64)(unsafe.Add(a, uint32(V+X+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cN
y:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bZ
	Fn9881(m, b+720, b+240, b+224)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	at = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	Fn9906(m, b+608, b+208, b+192)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(au+-1) {
		goto z
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aA = float64(0)
	z = base.F64_gt(az, aA) | base.F64_lt(az, aA) ^ 1
f:
	Y = 0
	cO = *(*float64)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b4 == 7 {
		goto A
	}
	s = Y
B:
	if s == 0 {
		t = Y
		goto C
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = a9
C:
	if t == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[17])))
	if int32(uint32(A)>>16) != t {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	Z = c + ba
	aa = A & 65535
	ab = aa << 3
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b5
	cP = *(*float64)(unsafe.Add(a, uint32(Z+ab+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cP
D:
	aB = base.F64_convert_i32_u(z)
	av = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	Fn10157(m, b+640, b+144, 263016, 3188472)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ax
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b8
	if base.I32_wrap_i64(ax) != 72 {
		goto E
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bd = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cQ))+12))
	if bd == 0 {
		goto F
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	Fn10157(m, b+784, b+80, 212544, 3188544)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	Fn9881(m, b+640, b+64, b+48)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cg
G:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cm
H:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aB
	B = 2
	Fn9120(m, b+640, B)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	cR = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = c + base.I32_trunc_sat_f64_u(cR)
	cz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cz)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(B)
	cS = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cS
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aB
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(B)
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if ac != 0 {
		goto I
	}
	bj = Fn10115(m, 279904)
	a = m.M
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(bj)
	cA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn9394(m, b+640, b+16, 2216184, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
J:
	m.G0 = b + 2896
	return
a:
	return
j:
	f = base.I32_trunc_sat_f64_u(cD)
	goto k
c:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	Fn9162(m, b+640, b+560, 245536, 3187824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto m
n:
	am = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	Fn10157(m, b+688, b+528, 111680, 6201960)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Q = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bK == 7 {
		goto K
	}
	o = Q
L:
	if o == 0 {
		p = Q
		goto M
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aY
M:
	if p == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[19])))
	if int32(uint32(x)>>16) != p {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	R = c + aZ
	S = x & 65535
	T = S << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bL
	cL = *(*float64)(unsafe.Add(a, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cL
N:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	Fn10157(m, b+656, b+496, 128016, 6202104)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bT
	Fn9870(m, l0, b+480, b+464, b+448)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto u
o:
	K = 0
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz == 7 {
		goto O
	}
	j = K
P:
	if j == 0 {
		k = K
		goto Q
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aR
Q:
	if k == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[20])))
	if int32(uint32(w)>>16) != k {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	L = c + aS
	N = w & 65535
	O = N << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bA
	cJ = *(*float64)(unsafe.Add(a, uint32(L+O+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cJ
R:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	Fn10157(m, b+768, b+320, 128016, 3188256)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	l = Fn10049(m, aV, 72)
	a = m.M
	n = c + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	P = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	bD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bE
	Fn10109(m, l, P, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	bF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bH
	Fn9301(m, b+800, b+288, b+272)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto t
p:
	h = base.I32_trunc_sat_f64_u(cG)
	goto q
d:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	Fn9162(m, b+640, b+416, 245536, 3188040)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto s
O:
	j = base.I32_trunc_sat_f64_u(cI)
	goto P
i:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bC
	Fn9162(m, b+640, b+336, 245536, 3188184)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto R
K:
	o = base.I32_trunc_sat_f64_u(cK)
	goto L
h:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bN
	Fn9162(m, b+640, b+512, 245536, 6202032)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto N
v:
	q = base.I32_trunc_sat_f64_u(cM)
	goto w
e:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bX
	Fn9162(m, b+640, b+256, 269568, 3188328)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto y
z:
	if base.B2i32(au == 0) != 0 {
		z = 1
		goto f
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	a8 = Fn10003(m, b+176)
	a = m.M
	z = base.B2i32(a8 == 0)
	goto f
A:
	s = base.I32_trunc_sat_f64_u(cO)
	goto B
g:
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	Fn9162(m, b+640, b+160, 245536, 3188400)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto D
E:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = co
	Fn10157(m, b+704, b+128, 212544, 6202176)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	Fn9881(m, b+640, b+112, b+96)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	goto H
F:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ci
	Fn8734(m, b+640, b+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ck
	goto G
I:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ac)
	goto J
}
func Fn2241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var am, a, an, ao, ap, aq, ar, as, at, o, au, av, p, aw, ax, q int32
	var ay, az, aA, aB, aC, r, aD, s, aE, t, aF, aG, aH, h, aI, u int32
	var aJ, v, aK, aL, aM, i, aN, w, x, j, e, aO, aP, aQ, aR, d int32
	var y, aS, f, z, aT int32
	var c, A, aU, aV, B, C, aW, aX, D, E, aY, aZ, F, G, a0, a1 int64
	var H, a2, a3, a4, a5, I, J, K, a6, a7, a8, a9, ba, bb, bc, bd int64
	var L, N, O, be, bf, bg, bh, bi, bj, bk, bl, P, Q, bm, bn, bo int64
	var bp, bq, br, R, S, bs, bt, bu, bv, bw, bx, T, U, by, bz, bA int64
	var bB, bC, bD, g, k, V, W, bE, bF, bG, bH, bI, bJ, X, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, l, bS, Y, Z, bT, bU, bV, bW, bX, aa int64
	var ab, bY, bZ, b0, b1, b2, b3, b4, b5, n, b6, ac, ad, b7, b8, b9 int64
	var ca, cb, ae, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int64
	var co, cp, cq, af, ag, ah, cr, cs, ai, aj, ct, cu, cv, cw, ak, cx float64
	var cy, cz, cA, al float64
	am = m.G0
	a = am - 3072
	m.G0 = a
	if 33030144 <= uint32(a+1024) {
		goto b
	}
	an = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(an-(a+1024)) < 131073 {
		goto b
	}
	Fn8678(m, a+1024)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	A = 1
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	aU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	Fn9878(m, a+1008, a+672, a+656)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = B
	C = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = C
	aW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = B
	Fn9878(m, a+992, a+640, a+624)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	D = 1
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = D
	E = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = E
	aY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = D
	Fn9878(m, a+976, a+608, a+592)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if base.I32_wrap_i64(F) != 4 {
		goto g
	}
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = G
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a1
	H = 4636388754964724318
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = G
	Fn9070(m, a+912, 3, a+560, a+544)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = a5
	I = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if base.I32_wrap_i64(I) != 4 {
		goto i
	}
	J = 4636737291354636288
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = J
	K = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = K
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = K
	Fn9070(m, a+832, 3, a+512, a+496)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = a9
j:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bd
	L = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if base.I32_wrap_i64(L) != 4 {
		goto k
	}
	N = 4637362376909166477
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = N
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = O
	be = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = O
	Fn9070(m, a+832, 3, a+464, a+448)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bh
l:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bl
	af = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	if base.F64_gt(af, float64(0.008856)) == 0 {
		goto m
	}
	P = 4599676419421066581
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = P
	Q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = Q
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = Q
	Fn9473(m, a+832, a+432, a+416)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bp
n:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = br
	ag = *(*float64)(unsafe.Add(b, uint32(a)+992))
	if base.F64_gt(ag, float64(0.008856)) == 0 {
		goto o
	}
	R = 4599676419421066581
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = R
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = S
	bs = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = S
	Fn9473(m, a+832, a+400, a+384)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bv
p:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bx
	ah = *(*float64)(unsafe.Add(b, uint32(a)+976))
	if base.F64_gt(ah, float64(0.008856)) == 0 {
		goto q
	}
	T = 4599676419421066581
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = T
	U = 1
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = U
	by = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = U
	Fn9473(m, a+832, a+368, a+352)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bB
r:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bD
	g = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	k = g & 4294967295
	if k != 4 {
		goto s
	}
	V = 4637863191261478912
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = V
	W = 1
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = W
	bE = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bF
	Fn9070(m, a+832, 2, a+320, a+304)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bH
	cr = *(*float64)(unsafe.Add(b, uint32(a)+912))
	aj = cr
t:
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_add(aj, float64(-16))
	if k == 4 {
		goto c
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if X&4294967295 == 4 {
		goto c
	}
	if X == 1 {
		s = a + 1008
		goto u
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bL
	Fn9067(m, a+832, a+288)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	s = a + 832
u:
	ct = *(*float64)(unsafe.Add(b, uint32(s)))
	if g == 1 {
		t = a + 992
		goto v
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bN
	Fn9067(m, a+720, a+272)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	t = a + 720
v:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	cu = *(*float64)(unsafe.Add(b, uint32(t)))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_sub(ct, cu)
	h = a + 912
d:
	cw = *(*float64)(unsafe.Add(b, uint32(h)))
	ak = base.F64_mul(cw, float64(500))
	aa = 1
w:
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aa
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = ak
	if k == 4 {
		goto e
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if ab&4294967295 == 4 {
		goto e
	}
	if g == 1 {
		u = a + 992
		goto x
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bZ
	Fn9067(m, a+832, a+176)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	u = a + 832
x:
	cx = *(*float64)(unsafe.Add(b, uint32(u)))
	if ab == 1 {
		v = a + 976
		goto y
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = b1
	Fn9067(m, a+720, a+160)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	v = a + 720
y:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	cy = *(*float64)(unsafe.Add(b, uint32(v)))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_sub(cx, cy)
	i = a + 912
f:
	cA = *(*float64)(unsafe.Add(b, uint32(i)))
	ae = 1
	al = base.F64_mul(cA, float64(200))
z:
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ae
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = al
	aN = 3
	w = int32(*(*uint8)(unsafe.Add(b, _consts[21])))
	x = int32(*(*uint16)(unsafe.Add(b, uint32(w<<1)+uint32(_consts[22]))))
	j = w * 12
	e = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[23])))
	aO = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[24])))
	if uint32(aO) <= uint32(e) {
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[23]))) = e + x
	aP = *(*int32)(unsafe.Add(b, _consts[25]))
	aQ = 72
	*(*uint8)(unsafe.Add(b, uint32(aP+int32(uint32(e)>>4)))) = uint8(aQ)
	d = e
B:
	y = 0
	aS = *(*int32)(unsafe.Add(b, _consts[1]))
	f = aS + d
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = aN
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(f))) = y
	cc = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cd
	z = 0
	Fn10109(m, d, z, a+64)
	b = m.M
	ce = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cf
	Fn10109(m, d, 1, a+48)
	b = m.M
	cg = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ch
	Fn10109(m, d, 2, a+32)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_convert_i32_u(d)
	aT = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aT == z {
		goto C
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cl
	Fn10004(m, l0, a+16, a)
	b = m.M
D:
	m.G0 = a + 3072
	return
a:
	return
g:
	if F == 1 {
		o = a + 1008
		goto E
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a3
	Fn9067(m, a+832, a+576)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = a + 832
E:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	co = *(*float64)(unsafe.Add(b, uint32(o)))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_div(co, float64(95.047))
	goto h
i:
	if I == 1 {
		p = a + 992
		goto F
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bb
	Fn9067(m, a+832, a+528)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	p = a + 832
F:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	cp = *(*float64)(unsafe.Add(b, uint32(p)))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_div(cp, float64(100))
	goto j
k:
	if L == 1 {
		q = a + 976
		goto G
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bj
	Fn9067(m, a+832, a+480)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	q = a + 832
G:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	cq = *(*float64)(unsafe.Add(b, uint32(q)))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_div(cq, float64(108.883))
	goto l
m:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_add(base.F64_mul(af, float64(7.787)), float64(0.13793103448275862))
	goto n
o:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_add(base.F64_mul(ag, float64(7.787)), float64(0.13793103448275862))
	goto p
q:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_add(base.F64_mul(ah, float64(7.787)), float64(0.13793103448275862))
	goto r
s:
	if g == 1 {
		r = a + 992
		goto H
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bJ
	Fn9067(m, a+832, a+336)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	r = a + 832
H:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	cs = *(*float64)(unsafe.Add(b, uint32(r)))
	ai = base.F64_mul(cs, float64(116))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = ai
	aj = ai
	goto t
c:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bR
	Fn9070(m, a+832, 1, a+256, a+240)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = l
	bS = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bS
	if base.I32_wrap_i64(l) != 4 {
		goto I
	}
	Y = 4647503709213818880
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = Y
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Z
	bT = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bU
	Fn9070(m, a+832, 2, a+208, a+192)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+840))
	cv = *(*float64)(unsafe.Add(b, uint32(a)+832))
	ak = cv
	aa = bV
	goto w
I:
	if l == 1 {
		h = a + 912
		goto d
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bX
	Fn9067(m, a+832, a+224)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	h = a + 832
	goto d
e:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b5
	Fn9070(m, a+832, 1, a+144, a+128)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = n
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = b6
	if base.I32_wrap_i64(n) != 4 {
		goto J
	}
	ac = 4641240890982006784
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ac
	ad = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = b8
	Fn9070(m, a+832, 2, a+96, a+80)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	cz = *(*float64)(unsafe.Add(b, uint32(a)+832))
	ae = b9
	al = cz
	goto z
J:
	if n == 1 {
		i = a + 912
		goto f
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cb
	Fn9067(m, a+832, a+112)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	i = a + 832
	goto f
A:
	aR = Fn10019(m, x, 72)
	b = m.M
	d = aR
	goto B
C:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cn
	goto D
}
func Fn2467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var au, b, av, aw, t, d, f, ax, g, j, ay, u, v, w, az, aA int32
	var aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, x, aS, aT, aU, aV, k, y, aW, aX, aY, z, h, aZ, i int32
	var l, a0, A, B, C, a1, a2, a3, a4 int32
	var c, a5, a6, a7, a8, a9, ba, n, o, bb, bc, bd, be, bf, bg, bh int64
	var bi, D, bj, bk, E, bl, bm, F, bn, bo, G, H, I, J, bp, bq int64
	var br, bs, K, L, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, N int64
	var bE, bF, O, bG, bH, P, bI, bJ, Q, R, p, q, bK, bL, bM, bN int64
	var S, T, U, V, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, W int64
	var bZ, b0, b1, b2, X, Y, b3, b4, Z, b5, b6, b7, b8, b9, ca, cb int64
	var r, cc, cd, ce, cf, cg, ch, ci, aa, ab, ac, cj, ad, ae, ck, cl int64
	var cm, cn, co, cp, af int64
	var cq, cr, cs, ag, ah, ai, ct, aj, ak, cu, al, am, cv, an, ao, cw float64
	var ap, aq, cx, cy, s, cz, ar, as, at, cA, cB, cC float64
	au = m.G0
	b = au - 2944
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+880)) < 131073 {
		goto h
	}
	Fn8678(m, b+880)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
h:
	c = 0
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
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a6
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 7 {
		goto q
	}
	f = t
r:
	if f == 0 {
		g = t
		goto s
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = ax
s:
	if g == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[26])))
	if int32(uint32(j)>>16) != g {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	u = d + ay
	v = j & 65535
	w = v << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = a8
	cr = *(*float64)(unsafe.Add(a, uint32(u+w+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = cr
t:
	n = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = be
	Fn9870(m, b+2928, b+688, b+672, b+656)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bg
	Fn8863(m, b+2928, b+640)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	if base.F64_eq(cs, float64(0)) != 0 {
		goto b
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bi
	Fn2468(m, b+2928, b+624)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(D+-1) {
		goto u
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto d
	}
b:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = b + 2944
	return
a:
	return
q:
	f = base.I32_trunc_sat_f64_u(cq)
	goto r
i:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ba
	Fn9162(m, b+2928, b+704, 444072, 4000848)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto t
d:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	ai = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ai
	e = d + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = E
	ct = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ct
	if E != 9 {
		goto v
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bm
	Fn8778(m, b+752, b+528)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(F+-1) {
		goto w
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto j
	}
k:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bC
	Fn8800(m, b+2928, b+432, b+416)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
x:
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cu
y:
	N = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(N+-1) {
		goto z
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+832))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto e
	}
	goto b
u:
	if D == 0 {
		goto d
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bk
	aD = Fn10003(m, b+608)
	a = m.M
	if aD != 0 {
		goto b
	}
	goto d
v:
	K = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	Fn10157(m, b+768, b+592, 97168, 6226080)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	Fn9870(m, b+832, b+576, b+560, b+544)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto y
j:
	G = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	Fn10157(m, b+800, b+496, 97168, 4000920)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	bp = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bs
	Fn9870(m, b+2928, b+480, b+464, b+448)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto x
w:
	if F == 0 {
		goto k
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	aE = Fn10003(m, b+512)
	a = m.M
	if aE == 0 {
		goto k
	}
	goto j
e:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ai
	O = int64(*(*uint8)(unsafe.Add(a, uint32(e)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = O
	cv = *(*float64)(unsafe.Add(a, uint32(e)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cv
	if O != 9 {
		goto A
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bH
	Fn8778(m, b+736, b+320)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(P+-1) {
		goto B
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+736))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto l
	}
m:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bX
	Fn8800(m, b+2928, b+224, b+208)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
C:
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cw
D:
	W = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(W+-1) {
		goto E
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		goto f
	}
	goto b
z:
	if N == 0 {
		goto e
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bF
	aK = Fn10003(m, b+400)
	a = m.M
	if aK != 0 {
		goto b
	}
	goto e
A:
	S = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	Fn10157(m, b+2928, b+384, 97168, 6226152)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	bO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bR
	Fn9870(m, b+2928, b+368, b+352, b+336)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bT
	goto D
l:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	Fn10157(m, b+2928, b+288, 97168, 4000992)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	bK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bN
	Fn9870(m, b+2928, b+272, b+256, b+240)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto C
B:
	if P == 0 {
		goto m
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bJ
	aL = Fn10003(m, b+304)
	a = m.M
	if aL == 0 {
		goto m
	}
	goto l
f:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	cx = *(*float64)(unsafe.Add(a, uint32(l3)))
	aS = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cx))))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aS)
	k = b + 864
n:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cy = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(cy, float64(-1))
G:
	if x != 195 {
		goto c
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if b7 != 1 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_ge(s, float64(0)) == 0 {
		goto c
	}
	cz = *(*float64)(unsafe.Add(a, uint32(l3)))
	y = d + base.I32_trunc_sat_f64_u(cz)
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(s, base.F64_convert_i32_s(aW)) == 0 {
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(s))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	ar = base.F64_convert_i32_u(aX)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ar
	at = ar
H:
	if base.F64_ne(at, float64(46)) != 0 {
		goto g
	}
	goto b
E:
	if W == 0 {
		goto f
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b0
	aR = Fn10003(m, b+192)
	a = m.M
	if aR != 0 {
		goto b
	}
	goto f
F:
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b2
	Fn9872(m, b+864, b+176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if base.I32_wrap_i64(X) != 4 {
		goto I
	}
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Y
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b4
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Fn9070(m, b+848, 1, b+144, b+128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto G
I:
	if X == 1 {
		k = b + 864
		goto n
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b6
	Fn9067(m, b+2928, b+160)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	k = b + 2928
	goto n
g:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ce
	z = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto J
	}
	h = z
K:
	if h == 0 {
		i = z
		goto L
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = aZ
L:
	if i == 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[27])))
	if int32(uint32(l)>>16) != i {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	A = d + a0
	B = l & 65535
	C = B << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cg
	cB = *(*float64)(unsafe.Add(a, uint32(A+C+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = cB
p:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aa
	cC = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cC
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	cj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	Fn10157(m, b+2928, b+64, 441296, 4001136)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn10157(m, b+784, b+48, 441352, 4001208)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	co = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cm
	Fn9870(m, b+2928, b+32, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
M:
	if base.I32_wrap_i64(r) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(as) == 46 {
		goto b
	}
	goto g
c:
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	Fn9869(m, b+2928, b+112, b+96)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = r
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cc
	as = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if r != 1 {
		goto M
	}
	at = as
	goto H
J:
	h = base.I32_trunc_sat_f64_u(cA)
	goto K
o:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ci
	Fn9162(m, b+2928, b+80, 444080, 4001064)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn2980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, ar, b, t, I, A, B, C, J, as, at, r, l, au, av, aw int32
	var K, L, ax, ay, N, D, E, u, O, az, aA, P, aB, Q, aC, R int32
	var S, n, o, p, T, aD, aE, aF, aG, aH, aI, aJ, aK, c, d, e int32
	var aL, aM, aN, aO, aP, aQ, U, h, aR, V, aS, aT, aU, W, X, i int32
	var aV, Y, aW, aX, aY, x, y, Z, aZ, a0, a1, aa, j, a2, ab, a3 int32
	var a4, a5, a6, ac, ad, F, ae, af, a7, G, a8, a9, ba, bb int32
	var H, s, bc, ag, ah, q, f, z, bd, be, bf, ai, bg, bh, bi, bj float64
	var bk float64
	var g, aj, bl, ak, bm, bn, bo, bp, bq, k, br, bs, bt, bu, bv, bw int64
	var bx, by, v, bz, bA, bB, bC, bD, bE, al, am, an, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ao, bS, bT, bU, bV, bW, ap int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, aq, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg int64
	_, _, _, _, _ = aw, ay, az, aH, aJ
	w = 0
	ar = m.G0
	b = ar - 2896
	m.G0 = b
	t = b + 808
	I = -1
	A = w
	B = w
	C = w
	H = float64(0)
	J = w
i:
	if I == 1 {
		n = A
		o = B
		p = C
		q = H
		T = J
		goto e
	}
	if 33030144 <= uint32(b+816) {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+816)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = H
	Fn8678(m, b+816)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	s = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	l = r + l1
	bc = *(*float64)(unsafe.Add(a, uint32(l)+8))
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aj
	bl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	Fn10157(m, b+768, b+424, 469552, 5583048)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(ak+-1) {
		goto j
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto c
	}
k:
	aw = 0
	K = *(*int32)(unsafe.Add(a, _consts[28]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = L
	ax = *(*int32)(unsafe.Add(a, _consts[29]))
	if K < ax {
		Q = L
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = s
	ay = 0
	N = *(*int32)(unsafe.Add(a, _consts[28]))
	D = *(*int32)(unsafe.Add(a, _consts[29]))
	if N <= D {
		O = D
		goto l
	}
	E = D
m:
	if E != 0 {
		goto n
	}
	u = 8
o:
	if u < N {
		E = u
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = u
	O = u
l:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[30]))
	P = Fn8674(m, aA, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[30])) = P
	if P != 0 {
		goto p
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	m.G0 = b + 2896
	return
b:
	goto q
a:
	a6 = int32(m.ExcTag)
	ce = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a6 == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = by
	Fn10157(m, b+800, b+296, 3152, 5583264)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	if base.I32_wrap_i64(v) == 2 {
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bA
	Fn10157(m, b+640, b+280, 710344, 5583336)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bC
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN != 72 {
		goto t
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bd))+12))
	if aO == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	bD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bE
	Fn10157(m, b+624, b+168, 111680, 5583408)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	be = *(*float64)(unsafe.Add(a, uint32(d)+24))
	U = 4
	Fn9120(m, b+704, U)
	a = m.M
	bf = *(*float64)(unsafe.Add(a, uint32(b)+704))
	h = c + base.I32_trunc_sat_f64_u(bf)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(v)
	aR = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aR)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681373615151644672
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = z
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = be
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if V != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	aS = Fn10115(m, 752880)
	a = m.M
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	bF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn9394(m, b+592, b+152, 2497776, b+136)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	bI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	Fn9870(m, b+576, b+120, b+104, b+88)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bP
	goto b
c:
	c = r
	d = l
	e = t
	f = s
	goto d
e:
	if T != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = q
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bq
	Fn10157(m, b+752, b+392, 3152, 5583120)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	br = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	Fn8967(m, b+736, b+376, b+360, b+344)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if bo != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = q
	Fn10017(m, 42, 96824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if ak == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = s
	bm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	av = Fn10003(m, b+408)
	a = m.M
	if av == 0 {
		goto c
	}
	goto k
g:
	aC = *(*int32)(unsafe.Add(a, _consts[30]))
	R = aC + Q*164 + -164
	S = b + 444
	if S == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	n = r
	o = l
	p = t
	q = s
	T = 0
	goto e
p:
	aB = *(*int32)(unsafe.Add(a, _consts[28]))
	Q = aB
	goto g
n:
	u = E << 1
	goto o
z:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aK + -1
	c = n
	d = o
	e = p
	f = q
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = q
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bw
	Fn9166(m, b+720, b+328, 3152, b+312, 5583192, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aI + -1
	c = n
	d = o
	e = p
	f = q
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b3
	Fn10157(m, b+480, b+264, 111680, 6303480)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b4
	bh = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bi = *(*float64)(unsafe.Add(a, uint32(d)+24))
	aa = 4
	Fn9120(m, b+688, aa)
	a = m.M
	bj = *(*float64)(unsafe.Add(a, uint32(b)+688))
	j = c + base.I32_trunc_sat_f64_u(bj)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(v)
	a2 = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(a2)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4681373615151644672
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = z
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = bi
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if ab != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	a3 = Fn10115(m, 907936)
	a = m.M
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(a3)
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	Fn9394(m, b+448, b+248, 5583480, b+232)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cd
	Fn9870(m, b+784, b+216, b+200, b+184)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	ai = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ai
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = base.I64_extend_i32_u(W) & 255
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	X = 4
	Fn9120(m, b+560, X)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bR
	bg = *(*float64)(unsafe.Add(a, uint32(b)+720))
	i = c + base.I32_trunc_sat_f64_u(bg)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(v)
	aV = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(aV)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4681373615151644672
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = z
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = ai
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if Y != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	aW = Fn10115(m, 752928)
	a = m.M
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(aW)
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	Fn9394(m, b+528, b+72, 2497848, b+56)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	x = Fn10049(m, aY, 72)
	a = m.M
	y = c + x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x + 16
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = Z
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	bV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	Fn10109(m, x, Z, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(x)
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2888)) = f
	bX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	Fn9301(m, b+512, b+24, b+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b1
	goto b
v:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(V)
	goto w
C:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(Y)
	goto D
A:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ab)
	goto B
r:
	ac = int32(ce)
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	F = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = b + 444
	af = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if af == 0 {
		goto h
	}
	if ae == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a7 == ae {
		goto E
	}
	G = 0
F:
	if G != 0 {
		bk = *(*float64)(unsafe.Add(a, uint32(b)+2888))
		a8 = *(*int32)(unsafe.Add(a, uint32(b)+2884))
		a9 = *(*int32)(unsafe.Add(a, uint32(b)+2880))
		ba = *(*int32)(unsafe.Add(a, uint32(b)+2876))
		I = G
		A = a9
		B = ba
		C = a8
		H = bk
		J = ad
		goto i
	}
	Fn66(m, F, ad)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	G = af
	goto F
}
func Fn3651(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, e, d, Z, aa, ab, ac, ad, ae, af, p, ag, q int32
	var ah, ai, aj, h, ak, al, r, am, an, s, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, i, aA, t, aB, aC, aD, u, f, v, aE int32
	var aF, aG, aH, aI, w, x, aJ, aK, aL int32
	var c, y, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, z, aW, aX, A int64
	var B, aY, aZ, a0, a1, a2, j, C, a3, a4, a5, a6, a7, a8, a9, o int64
	var D, E, F, ba, bb, bc, bd, be, k, bf, bg, bh, bi, bj, bk, G int64
	var bl, bm, H, I, J, bn, bo, bp, bq, br, bs, bt, K, L, bu, bv int64
	var bw, bx, l, by, bz, bA, bB, bC, N, bD, bE, bF, O, bG, bH, bI int64
	var P, bJ, bK, bL, n, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, Q, b2, b3, b4, b5, b6 int64
	var g, b7, b8, R, S, b9, ca, cb, cc, cd, ce, cf, T, U, cg, ch float64
	var V, ci, cj, ck, cl, cm float64
	W = m.G0
	b = W - 3296
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+1248)) < 131073 {
		goto e
	}
	Fn8678(m, b+1248)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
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
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	b7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = b7
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aN
	Fn10157(m, b+1200, b+752, 3152, 5631144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aR
	Fn9166(m, b+1184, b+736, 3152, b+720, 5631216, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aT
	Fn10157(m, b+1232, b+704, 710344, 5631288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if ac != 72 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	ad = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(b8))))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(ad)
k:
	z = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(z+-1) {
		goto l
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto f
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = g
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	cm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = cm
	m.G0 = b + 3296
	return
a:
	return
m:
	Fn10017(m, 42, 96824)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+864))
	Fn9120(m, b+992, 2)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+992))
	i = e + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bC)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = ch
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aA)
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if t != 0 {
		goto o
	}
	aB = Fn10115(m, 757592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aB)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	bD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bF
	Fn9394(m, b+864, b+240, 2503536, b+224)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
p:
	O = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ci = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	bG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	Fn10157(m, b+944, b+208, 3152, 5631648)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	u = 2
	Fn9120(m, b+928, u)
	a = m.M
	ck = *(*float64)(unsafe.Add(a, uint32(b)+928))
	f = e + base.I32_trunc_sat_f64_u(ck)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bH)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bI)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cj
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = V
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if v != 0 {
		goto q
	}
	aE = Fn10115(m, 757616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aE)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	Fn9394(m, b+864, b+192, 2503608, b+176)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
r:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	Fn9876(m, b+912, b+160, b+144, b+128, b+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	Fn9870(m, b+896, b+96, b+80, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if p&255 == 0 {
		goto n
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	Fn9166(m, b+864, b+48, 3152, b+32, 5631720, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = g
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Q
	cl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = cl
	w = 0
	x = Fn10106(m, w, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+x))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(x)
	if Q == 0 {
		goto m
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	Fn9166(m, b+864, b+16, 710344, b, 5631792, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = l
	by = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	Fn9106(m, b+864, b+464, b+448, b+432)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
g:
	Fn10017(m, 42, 97192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aV
	Fn9872(m, b+1216, b+688)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto k
f:
	A = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	b9 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = base.I64_extend_i32_u(p) & 255
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	q = e + ag
	ca = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = g
	B = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = B
	Fn10157(m, b+1136, b+656, 721832, 5631360)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a0
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(e+ai)))
	h = e + aj
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a1
	cb = *(*float64)(unsafe.Add(a, uint32(h)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cb
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a2
	cc = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cc
	Fn9120(m, b+1072, 2)
	a = m.M
	cd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cd
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = j
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = C
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a7
	Fn9876(m, b+1040, b+640, b+624, b+608, b+592)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a9
	Fn10157(m, b+1024, b+576, 710344, 5631432)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if o == 0 {
		goto g
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	r = base.I32_trunc_sat_f64_u(ce)
	if o != 7 {
		goto s
	}
	if r == 0 {
		goto g
	}
s:
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	an = Fn10113(m, am+6366, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(an)
	s = base.I32_wrap_i64(o)
	if s == 81 {
		goto t
	}
	if s != 72 {
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+r)+12))
	if ao == 0 {
		goto v
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	Fn10157(m, b+864, b+416, 97256, 5631504)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cf
	F = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	Fn9870(m, b+864, b+400, b+384, b+368)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
l:
	if z == 0 {
		goto c
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aX
	af = Fn10003(m, b+672)
	a = m.M
	if af == 0 {
		goto c
	}
	goto f
u:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	Fn10157(m, b+960, b+304, 97256, 6309888)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bx
	Fn9870(m, b+864, b+288, b+272, b+256)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
t:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bk
	Fn8778(m, b+832, b+560)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(G+-1) {
		goto w
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+832))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto h
	}
	goto d
v:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = k
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	Fn8733(m, b+864, b+352, b+336, b+320)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
h:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	Fn10157(m, b+864, b+528, 97256, 5631576)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cg
	J = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = br
	Fn9870(m, b+864, b+512, b+496, b+480)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
w:
	if G == 0 {
		goto d
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bm
	as = Fn10003(m, b+544)
	a = m.M
	if as == 0 {
		goto d
	}
	goto h
o:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(t)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(v)
	goto r
}
func Fn5006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aa, a, ab, ac, g, p, v, ad, ae, af, ag, w, ah, q, r, x int32
	var s, d, y, ai, aj, z, ak, al, am, an, A, B, ao, ap, aq, j int32
	var i, ar, as, at, au, av, aw, ax, ay, az, aA, C, aB, aC, D, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var c, E, aR, aS, aT, aU, aV, aW, aX, aY, F, G, aZ, H, a0, a1 int64
	var a2, a3, e, a4, a5, f, I, J, a6, a7, a8, a9, ba, K, L, bb int64
	var N, bc, t, u, k, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, O, P, Q, h, R, S, T, bu, bv, bw int64
	var bx, by, bz, bA, bB, l, bC, bD, bE, bF, bG, bH, bI, bJ, bK, n int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, U, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, o, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, V int64
	var cl, cm, cn, W, X, co, Y, Z float64
	aa = m.G0
	a = aa - 3152
	m.G0 = a
	if 33030144 <= uint32(a+1040) {
		goto k
	}
	ab = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ab-(a+1040)) < 131073 {
		goto k
	}
	Fn8678(m, a+1040)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
k:
	c = 0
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
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	p = Fn10114(m, l1, 1)
	b = m.M
	v = g + p
	cl = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(v)+8)) = cl
	E = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*uint8)(unsafe.Add(b, uint32(v)+16)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto o
	}
	Fn10056(m, p)
	b = m.M
o:
	aR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aS
	Fn10157(m, a+1024, a+720, 139696, 4769664)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aU
	ae = Fn10129(m, a+704, 97744, 12)
	b = m.M
	if ae != 0 {
		goto p
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aW
	af = Fn10129(m, a+320, 104040, 13)
	b = m.M
	if af == 0 {
		goto q
	}
	aX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aY
	Fn10157(m, a+1008, a+304, 130624, 4770312)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = G
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aZ
	w = 0
	H = G & 4294967295
	if H == 72 {
		q = w
		goto r
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a1
	Fn9115(m, a+976, a+288)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a3
	Fn10116(m, a+272)
	b = m.M
	cm = *(*float64)(unsafe.Add(b, uint32(a)+976))
	q = base.I32_trunc_sat_f64_u(cm)
r:
	r = g + q
	cn = *(*float64)(unsafe.Add(b, uint32(a)+992))
	x = base.I32_trunc_sat_f64_u(cn)
	s = g + x
	d = w
s:
	if H != 72 {
		goto t
	}
	y = *(*int32)(unsafe.Add(b, uint32(s)))
	if y <= d {
		goto b
	}
	if uint32(y) <= uint32(d) {
		goto c
	}
	ai = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(ai) <= uint32(d) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(b, uint32(s)+4))
	e = *(*int64)(unsafe.Add(b, uint32(g+aj+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = e
d:
	L = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = L
	bb = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bb
	if base.I32_wrap_i64(L) != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_convert_i32_u(x)
	N = 72
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = N
	bc = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bc
	Fn9424(m, a+928, a+208, d)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
v:
	j = d + 1
	i = a + 928
e:
	t = *(*int64)(unsafe.Add(b, uint32(i)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = t
	u = *(*int64)(unsafe.Add(b, uint32(i)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = t
	Fn10157(m, a+912, a+192, 594416, 4770384)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = k
	bd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	be = *(*int64)(unsafe.Add(b, uint32(l3)))
	bf = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = k
	bg = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bg
	Fn9870(m, a+3136, a+176, a+160, a+144)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bi
	at = *(*int32)(unsafe.Add(b, uint32(a)+936))
	if at == 0 {
		goto w
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bm
	Fn9166(m, a+880, a+128, 594416, a+112, 4770456, 1)
	b = m.M
	au = m.ExcPending
	if au == 0 {
		d = j
		goto s
	}
a:
	return
x:
	Fn10017(m, 42, 96824)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(b, uint32(l0))) = V
	m.G0 = a + 3152
	return
p:
	by = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bB
	Fn10157(m, a+992, a+688, 611128, 4769736)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = l
	bC = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bC
	if l == 0 {
		goto l
	}
	co = *(*float64)(unsafe.Add(b, uint32(a)+976))
	C = base.I32_trunc_sat_f64_u(co)
	if l != 7 {
		goto y
	}
	if C == 0 {
		goto l
	}
y:
	aB = *(*int32)(unsafe.Add(b, _consts[11]))
	aC = Fn10113(m, aB+7367, p)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(aC)
	D = base.I32_wrap_i64(l)
	if D == 81 {
		goto z
	}
	if D != 72 {
		goto A
	}
	aD = *(*int32)(unsafe.Add(b, uint32(g+C)+12))
	if aD == 0 {
		goto B
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bE
	Fn10157(m, a+912, a+528, 97256, 4770096)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bK
	Fn9870(m, a+928, a+512, a+496, a+480)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
C:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bQ
m:
	aO = *(*int32)(unsafe.Add(b, uint32(a)+1016))
	if aO == 0 {
		goto x
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ck
	Fn9166(m, a+3136, a+352, 611128, a+336, 4770240, 1)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
q:
	bn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bo
	Fn10157(m, a+992, a+96, 139696, 4770528)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if bp&4294967167 != 67 {
		goto D
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = br
E:
	O = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = 4693599222379839488
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = 4681425292198150144
	Fn10143(m, a+960, 3, a+736)
	b = m.M
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = h
	R = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = S
	T = 7
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = T
	bu = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = h
	Fn9118(m, a+3136, a+64, a+48, a+32, a+16)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a))) = bx
	Fn10015(m, a)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = K
	goto d
b:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if a8 != 0 {
		goto F
	}
	if q == 0 {
		goto f
	}
F:
	Fn10117(m)
	b = m.M
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ba
	Fn9116(m, a+3136, a+224)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
t:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a5
	Fn9207(m, a+896, a+256)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(b, uint32(r)))
	if uint32(al) < 3 {
		goto g
	}
	am = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(am) <= 2 {
		goto g
	}
	an = *(*int32)(unsafe.Add(b, uint32(r)+4))
	f = *(*int64)(unsafe.Add(b, uint32(g+an)+16))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = f
h:
	J = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if 1 < uint64(J+-1) {
		goto H
	}
	W = *(*float64)(unsafe.Add(b, uint32(a)+800))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		j = d
		i = a + 896
		goto e
	}
	goto b
u:
	if e&4398046511104 != 0 {
		z = a + 3136
		*(*int64)(unsafe.Add(b, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
g:
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = I
	goto h
G:
	if f&4398046511104 != 0 {
		A = a + 800
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
H:
	B = a + 896
	if J == 0 {
		j = d
		i = B
		goto e
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a7
	ao = Fn10003(m, a+240)
	b = m.M
	if ao == 0 {
		j = d
		i = B
		goto e
	}
	goto b
D:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bt
	Fn9072(m, a+3136, a+80)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto E
n:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cg
	goto m
i:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = o
	cb = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = o
	Fn9106(m, a+928, a+576, a+560, a+544)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto n
l:
	Fn10017(m, 42, 97192)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b4
	Fn10157(m, a+880, a+416, 97256, 6272736)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ca
	Fn9870(m, a+944, a+400, a+384, a+368)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto m
z:
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bS
	Fn8778(m, a+848, a+672)
	b = m.M
	U = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if 1 < uint64(U+-1) {
		goto I
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+848))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto j
	}
	goto i
B:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = n
	bL = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = n
	Fn8733(m, a+928, a+464, a+448, a+432)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto C
j:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bW
	Fn10157(m, a+912, a+640, 97256, 4770168)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = b2
	Fn9870(m, a+928, a+624, a+608, a+592)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto n
I:
	if U == 0 {
		goto i
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bU
	aH = Fn10003(m, a+656)
	b = m.M
	if aH == 0 {
		goto i
	}
	goto j
	goto j
}
func Fn5777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var H, a, I, J, h, d, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, g, ar, as, at, au, av, aw int32
	var c, i, ax, j, k, ay, az, aA, aB, l, aC, aD, aE, aF, aG, aH int64
	var n, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, o, p, aT, aU int64
	var q, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var r, ba, s, t, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, u, bv, bw, bx, by, bz, v, bA int64
	var bB, bC, bD, bE, bF, bG, w, x, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var e, bP, bQ, bR, bS, bT, bU, bV, bW, bX, y, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, f, z, A, B int64
	var cf, cg, ch, ci, cj int64
	var C, ck, D, E, cl, cm, cn, co, F, G, cp, cq, cr, cs float64
	H = m.G0
	a = H - 3424
	m.G0 = a
	if 33030144 <= uint32(a+1376) {
		goto d
	}
	I = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(I-(a+1376)) < 131073 {
		goto d
	}
	Fn8678(m, a+1376)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	C = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 37
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	d = h + l1
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[36]))))
	ck = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = i
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ax
	Fn10157(m, a+1328, a+960, 107328, 5289936)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = k
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aB
	Fn9870(m, a+1088, a+944, a+928, a+912)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	if 1 < uint64(l+-1) {
		goto j
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	aG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aH
	Fn10157(m, a+1360, a+880, 594632, 5290008)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(a)+1368))
	if P != 7 {
		goto g
	}
	cl = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	if base.I32_trunc_sat_f64_u(cl) != 0 {
		goto g
	}
	n = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[36]))))
	cm = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aI
	Fn10157(m, a+1312, a+64, 182800, 5290080)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aK
	Fn5774(m, a+1280, l1, a+48)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a))) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aQ
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = a + 3424
	return
a:
	return
e:
	aE = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aF
	goto b
j:
	if l == 0 {
		goto f
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aD
	N = Fn10003(m, a+896)
	b = m.M
	if N == 0 {
		goto f
	}
	goto e
g:
	aR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aS
	Fn10157(m, a+1072, a+864, 594632, 5290152)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = o
	Fn10157(m, a+1344, a+848, 183536, 5290224)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aU
	Fn10157(m, a+1072, a+832, 368, 5290296)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = q
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aV
	if base.I32_wrap_i64(q) != 7 {
		goto h
	}
	cn = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	if base.I32_trunc_sat_f64_u(cn) != 0 {
		goto h
	}
	aW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aX
	Fn10157(m, a+1312, a+224, 433832, 5290368)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aZ
	Fn10157(m, a+1296, a+208, 594632, 5290440)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a1
	Fn10157(m, a+1280, a+192, 183536, 5290512)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a3
	Fn10157(m, a+1264, a+176, 593888, 5290584)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a9
	Fn9901(m, a+1072, a+160, a+144, a+128)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = C
	r = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[36]))))
	co = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = r
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ba
	Fn10157(m, a+1072, a+112, 181656, 5290656)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bc
	Fn9881(m, l0, a+96, a+80)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
h:
	bd = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = be
	Fn5774(m, a+1248, l1, a+816)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bi
	Fn10157(m, a+1296, a+800, 683784, 5290728)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bm
	Fn10157(m, a+1264, a+784, 594632, 5290800)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bo
	Fn10157(m, a+1232, a+768, 183536, 5290872)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	bs = *(*int64)(unsafe.Add(b, uint32(l2)))
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = br
	Fn9870(m, a+1056, a+752, a+736, a+720)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	if 1 < uint64(u+-1) {
		goto k
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto c
	}
i:
	bV = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bV
	cr = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = cr
	bW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bX
	Fn10157(m, a+1200, a+464, 128032, 5291232)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	g = Fn10106(m, 0, 2)
	b = m.M
	cs = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = cs
	y = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = y
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bY
	Fn10157(m, a+1168, a+448, 196040, 5291304)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = b0
	Fn10157(m, a+1152, a+432, 594632, 5291376)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b2
	Fn10157(m, a+1136, a+416, 183536, 5291448)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b4
	Fn5769(m, a+1120, l1, a+400)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cc
	Fn9876(m, a+1008, a+384, a+368, a+352, a+336)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ce
	Fn10112(m, g, 0, a+320)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(h+g))) = 1
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = f
	z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = z
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = base.F64_convert_i32_u(g)
	A = 4683242784918863872
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = B
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = z
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cj
	Fn9933(m, l0, a+304, a+288, a+272, a+256, a+240)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
c:
	bx = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bx
	cp = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = cp
	by = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bz
	Fn10157(m, a+1200, a+688, 128032, 5290944)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	cq = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = cq
	v = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = v
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bA
	Fn10157(m, a+1168, a+672, 178848, 5291016)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bC
	Fn10157(m, a+1152, a+656, 594632, 5291088)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bE
	Fn10157(m, a+1136, a+640, 183536, 5291160)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bG
	Fn5769(m, a+1120, l1, a+624)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = w
	x = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = w
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bO
	Fn9933(m, a+1104, a+608, a+592, a+576, a+560, a+544)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = e
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bU
	Fn9876(m, l0, a+528, a+512, a+496, a+480)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
k:
	if u == 0 {
		goto i
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bw
	ai = Fn10003(m, a+704)
	b = m.M
	if ai == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn5847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aQ, b, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, f, E int32
	var r, c, F, a3, a4, G, a5, s, a6, a7, a8, H, a9, ba, bb, j int32
	var l, bc, I, bd, J, t, be, bf, bg, K, L, bh, bi, bj, N, u int32
	var bk, bl, bm, bn, v, O, bo, n, q, bp, d, P, bq, br, bs, bt int32
	var bu, bv, bw, bx int32
	var e, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, Q, bK, bL int64
	var bM, bN, R, S, T, U, V, bO, bP, bQ, bR, g, bS, bT, bU, bV int64
	var h, W, X, bW, bX, bY, bZ, b0, Y, Z, b1, aa, b2, b3, w, ab int64
	var ac, b4, b5, ad, ae, x, af, b6, b7, k, i, b8, y, ag, b9, ah int64
	var ai, aj, ca, cb, ak, al, cc, cd, ce, am, an, ao, cf, z, A, cg int64
	var ch, ci, cj, ck, cl, ap, cm, cn, co, cp, aq, ar, cq, cr, cs, ct int64
	var cu, as, cv, cw, cx, cy, at, cz, cA, cB, cC, au, av, cD, cE, aw int64
	var ax, ay, cF, B, az, aA, aB, aC, cG, C, aD, aE, cH, cI int64
	var aF, aG, aH, cJ, aI, aJ, cK, cL, cM, cN, aK, cO, aL, cP, D, aM float64
	var aN, cQ, o, cR, aO, aP, p float64
	aQ = m.G0
	b = aQ - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+896)) < 131073 {
		goto n
	}
	Fn8678(m, b+896)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
n:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bB
	Fn10157(m, b+848, b+592, 639144, 4811136)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bF
	Fn6023(m, b+880, l1, b+576, b+560)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	Fn2356(m, b+832, l1, b+544)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bJ
	Fn10157(m, b+864, b+528, 639144, 4812720)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(Q+-1) {
		goto z
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto o
	}
p:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bN
	Fn10157(m, b+736, b+496, 127048, 4812792)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = R
	Fn10157(m, b+736, b+480, 622128, 4812864)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = U
	aH = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aH
	V = U & 4294967295
	if V == 72 {
		goto A
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bP
	Fn9115(m, b+800, b+464)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bR
	Fn10116(m, b+448)
	a = m.M
A:
	a2 = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	E = base.I32_trunc_sat_f64_u(aH)
	r = f + E
	c = a2
c:
	if V != 72 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if F <= c {
		goto d
	}
	if uint32(F) <= uint32(c) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(a3) <= uint32(c) {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+a4+c<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
f:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Z
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b1
	if base.I32_wrap_i64(Z) != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(E)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b2
	Fn9424(m, b+768, b+240, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
D:
	j = c + 1
g:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b3
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ab
	l = base.I32_wrap_i64(ab)
	if uint32(l+-80) < 12 {
		ah = w
		goto q
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ac = 0
	if l == 72 {
		k = ac
		goto h
	}
	if l == 195 {
		k = ac
		goto h
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b5
	Fn9115(m, b+736, b+224)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	Fn10116(m, b+208)
	a = m.M
	cM = *(*float64)(unsafe.Add(a, uint32(b)+768))
	I = base.I32_trunc_sat_f64_u(cM)
	x = *(*int64)(unsafe.Add(a, uint32(b)+776))
	af = x & 4294967295
	if af != 0 {
		goto E
	}
	if I == 0 {
		k = x
		goto h
	}
E:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	Fn9207(m, b+736, b+176)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	N = base.B2i32(af == 0) | base.B2i32(I != 0)
	ao = x
F:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	cP = *(*float64)(unsafe.Add(a, uint32(b)+736))
	u = N
	z = cf
	D = cP
	A = ao
r:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = D
	if A != 0 {
		goto G
	}
	if u == 0 {
		goto H
	}
G:
	Fn10117(m)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	Fn9116(m, b+736, b+96)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
H:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	Fn9886(m, b+640, b+80, b+64)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(ap+-1) {
		goto I
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		c = j
		goto c
	}
s:
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	aq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn9901(m, b+736, b+32, b+16, b)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		c = j
		goto c
	}
a:
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(l1)
	O = v + l1
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cq
	cQ = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cQ
	cr = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cs
	Fn10157(m, b+736, b+384, 622488, 4812936)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cu
	as = *(*int64)(unsafe.Add(a, uint32(b)+744))
	o = *(*float64)(unsafe.Add(a, uint32(b)+736))
	n = b + 624
	q = b + 368
	bp = m.G0
	d = bp - 48
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if P == 6 {
		goto J
	}
	if P != 33 {
		goto K
	}
	cv = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cw
	Fn8721(m, d+32, d+16)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = cy
	Fn8779(m, n, d)
	a = m.M
t:
	m.G0 = d + 48
	at = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(at+-1) {
		goto L
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto u
	}
v:
	Fn10017(m, 42, 243456)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	v = aY
	goto i
z:
	if Q == 0 {
		goto p
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bL
	aX = Fn10003(m, b+512)
	a = m.M
	if aX == 0 {
		goto p
	}
	goto o
e:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Y
	goto f
d:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if bY != 0 {
		goto M
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.I32_trunc_sat_f64_u(cK) == 0 {
		v = f
		goto i
	}
M:
	Fn10117(m)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b0
	Fn9116(m, b+736, b+400)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	v = f
	goto i
B:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bT
	Fn9207(m, b+736, b+432)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bV
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	s = f + base.I32_trunc_sat_f64_u(cJ)
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(a6) < 3 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(a7) <= 2 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+a8)+16))
	if h == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(h) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
k:
	X = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(X+-1) {
		goto O
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		j = c
		goto g
	}
	goto d
C:
	if g&4398046511104 != 0 {
		G = b + 736
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
j:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = W
	goto k
N:
	if h&4398046511104 != 0 {
		H = b + 704
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto k
O:
	if X == 0 {
		j = c
		goto g
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bX
	a9 = Fn10003(m, b+416)
	a = m.M
	if a9 == 0 {
		j = c
		goto g
	}
	goto d
w:
	u = 0
	z = am
	D = aL
	A = an
	goto r
q:
	if l&-129 != 67 {
		goto P
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	ca = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn9060(m, b+736, b+128, b+112)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
Q:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+744))
	cO = *(*float64)(unsafe.Add(a, uint32(b)+736))
	am = ce
	aL = cO
	an = ah
	goto w
h:
	if l != 72 {
		ah = k
		goto q
	}
	J = base.I32_trunc_sat_f64_u(cL)
	t = f + J
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if be == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bf == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+bg)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto R
	}
	am = 1
	aL = base.F64_reinterpret_i64(i)
	an = k
	goto w
b:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(J)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b9
	L = 0
	Fn9424(m, b+736, b+192, L)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	N = L
	ao = k
	goto F
R:
	if i&4398046511104 == 0 {
		goto S
	}
	K = b + 736
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	cN = *(*float64)(unsafe.Add(a, uint32(b)+736))
	y = b8
	aK = cN
T:
	if base.I32_wrap_i64(y) != 0 {
		u = 0
		z = y
		D = aK
		A = k
		goto r
	}
	goto b
S:
	y = int64(uint64(i)>>43) & 255
	aK = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto T
P:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = al
	cc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	Fn9878(m, b+736, b+160, b+144)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto Q
I:
	if ap == 0 {
		goto s
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cn
	bm = Fn10003(m, b+48)
	a = m.M
	if bm != 0 {
		c = j
		goto c
	}
	goto s
J:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	cR = *(*float64)(unsafe.Add(a, uint32(q)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+base.I32_trunc_sat_f64_u(cR))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(bs)>>4) & 1)
	goto t
K:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto t
u:
	Fn9120(m, b+816, 4)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cC
	Fn10157(m, b+736, b+336, 376, 4813008)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = av
	cD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	Fn9306(m, b+736, b+320, b+304)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aw = as + -1
	if 3 < uint64(aw) {
		goto l
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto U
	}
	ax = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ax) {
		goto V
	}
	ay = ax
W:
	B = ay
x:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	p = *(*float64)(unsafe.Add(a, uint32(b)+832))
	az = *(*int64)(unsafe.Add(a, uint32(b)+840))
	aA = az + -1
	if 3 < uint64(aA) {
		goto m
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto X
	}
	aB = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aB) {
		goto Y
	}
	aC = aB
Z:
	C = aC
y:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	aD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	cH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	Fn9895(m, l0, b+288, b+272, b+256, 2, b+608)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.G0 = b + 2944
	return
L:
	if at == 0 {
		goto v
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cA
	bt = Fn10003(m, b+352)
	a = m.M
	if bt == 0 {
		goto v
	}
	goto u
l:
	B = as<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto x
U:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto l
	}
aa:
	cF = Fn9997(m, o)
	a = m.M
	B = cF
	goto x
V:
	ay = 9221120237041090560
	goto W
m:
	C = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto y
X:
	if base.F64_ge(p, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto m
	}
ab:
	cG = Fn9997(m, p)
	a = m.M
	C = cG
	goto y
Y:
	aC = 9221120237041090560
	goto Z
}
func Fn6928(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var an, b, ao, ap, d, c, r, s, aq, ar, p, t, j, as, at, u int32
	var au, av, v, k, w, aw, ax, ay, x, y, az, z, l, aA, A, aB int32
	var aC, aD, aE, aF, B, aG, C, g, aH, D, aI, aJ, aK, aL, aM, aN int32
	var E, aO, F, i, aP, G, aQ, aR, aS, aT, aU, H, aV, I, f, aW int32
	var aX, J, aY, aZ, a0, a1, a2, a3, a4, K, L, a5, N, h, a6, O int32
	var a7, a8 int32
	var e, P, a9, ba, Q, R, bb, bc, bd, be, bf, S, T, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, q, bs, U, n, bt, bu, bv int64
	var bw, bx, by, bz, bA, V, bB, bC, bD, bE, W, bF, bG, bH, X, bI int64
	var bJ, bK, Y, bL, bM, Z, aa, bN, bO, bP, bQ, bR, ab, bS, bT, bU int64
	var bV, bW, bX, bY, bZ, ac, b0, b1, b2, b3, b4, b5, b6, ad, b7, ae int64
	var af, b8, ag, b9, ca, cb, ah, cc, cd, ce int64
	var cf, o, cg, ch, ai, aj, ci, ak, cj, ck, cl, cm, al, cn, co, cp float64
	var cq, cr, cs, am, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE float64
	an = m.G0
	b = an - 3040
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+992)) < 131073 {
		goto b
	}
	Fn8678(m, b+992)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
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
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + l1
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(r)
	s = d + r
	P = int64(*(*uint8)(unsafe.Add(a, uint32(s)+1120)))
	cf = *(*float64)(unsafe.Add(a, uint32(s)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	Fn10157(m, b+912, b+544, 487464, 5237304)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	o = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = o
	ba = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ba
	cg = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cg
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	ch = *(*float64)(unsafe.Add(a, uint32(c)+72))
	if base.I32_trunc_sat_f64_u(ch) != 0 {
		goto c
	}
	ai = float64(0)
d:
	if ar == 7 {
		goto e
	}
	aj = float64(1)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aj
	p = Fn10106(m, 0, 2)
	a = m.M
	t = 3
	Fn9120(m, b+896, t)
	a = m.M
	ci = *(*float64)(unsafe.Add(a, uint32(b)+896))
	j = d + base.I32_trunc_sat_f64_u(ci)
	as = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(as)
	at = 1799
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(at)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4688354277037441024
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = Q
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if u != 0 {
		goto g
	}
	au = Fn10115(m, 686016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(au)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = R
	bb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	Fn9394(m, b+704, b+528, 2443992, b+512)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
h:
	be = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bf
	Fn10112(m, p, 0, b+496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+p))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 72
	ak = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ak
	v = 4
	Fn9120(m, l0, v)
	a = m.M
	cj = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = d + base.I32_trunc_sat_f64_u(cj)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 122161091
	S = 0
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4693387978708353024
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = S
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if w != 0 {
		goto i
	}
	aw = Fn10115(m, 686056)
	a = m.M
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aw)
	bg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	Fn9394(m, b+704, b+480, 2444064, b+464)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	Fn9876(m, b+704, b+448, b+432, b+416, b+400)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	br = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = br
	ck = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = ck
	q = 37
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = q
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(x)
	y = d + x
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(y)+1616)))
	cl = *(*float64)(unsafe.Add(a, uint32(y)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bs
	Fn9120(m, b+912, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = o
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = U
	cm = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cm
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	bt = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	bv = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	Fn9876(m, b+704, b+384, b+368, b+352, b+336)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	z = 2
	Fn9120(m, b+864, z)
	a = m.M
	al = *(*float64)(unsafe.Add(a, uint32(b)+864))
	l = d + base.I32_trunc_sat_f64_u(al)
	aA = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4693357261102252032
	cn = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = cn
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(bA)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if A != 0 {
		goto k
	}
	aB = Fn10115(m, 686104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aB)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	bB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bD
	Fn9394(m, b+704, b+320, 2444136, b+304)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
l:
	co = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = co
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bE
	cp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cp
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = W
	cq = *(*float64)(unsafe.Add(a, uint32(c)+72))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	Fn10157(m, b+704, b+288, 593160, 5237376)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+704))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	B = d + aF
	cs = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[2]))))
	C = 5
	Fn9120(m, b+816, C)
	a = m.M
	am = *(*float64)(unsafe.Add(a, uint32(b)+816))
	g = d + base.I32_trunc_sat_f64_u(am)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(bH)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aD)
	aH = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(aH)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4681760093488807936
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cq
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4693863036451028992
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = cr
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = cs
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if D != 0 {
		goto m
	}
	aI = Fn10115(m, 686136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aI)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	bI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bK
	Fn9394(m, b+704, b+272, 2444208, b+256)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
n:
	ct = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ct
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	bL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	Fn10157(m, b+784, b+240, 430584, 5237448)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	aa = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	bN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	Fn9940(m, b+768, b+224, b+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	Fn10157(m, b+704, b+192, 111688, 5237520)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+704))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	E = d + aN
	cv = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[2]))))
	F = 4
	Fn9120(m, b+752, F)
	a = m.M
	cw = *(*float64)(unsafe.Add(a, uint32(b)+752))
	i = d + base.I32_trunc_sat_f64_u(cw)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(bR)
	aP = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(bM)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693390796206899200
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = cu
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = cv
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if G != 0 {
		goto o
	}
	aQ = Fn10115(m, 686192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aQ)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	bS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bU
	Fn9394(m, b+704, b+176, 2444280, b+160)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
p:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	Fn6915(m, b+704, aS, b+144, b+128)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+704))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	H = d + aU
	cy = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[2]))))
	I = 5
	Fn9120(m, b+736, I)
	a = m.M
	cz = *(*float64)(unsafe.Add(a, uint32(b)+736))
	f = d + base.I32_trunc_sat_f64_u(cz)
	aW = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aW)
	aX = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cx
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = cy
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if J != 0 {
		goto q
	}
	aY = Fn10115(m, 686240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aY)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	Fn9394(m, b+704, b+112, 2444352, b+96)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	Fn6915(m, b+704, a0, b+80, b+64)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cA = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cA
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	Fn10157(m, b+960, b+48, 111736, 5237592)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+960))
	Fn3499(m, b+928, a3, b+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = o
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(K)
	ag = 37
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ag
	L = d + K
	cC = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[2]))))
	N = 5
	Fn9120(m, b+704, N)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
	cD = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = d + base.I32_trunc_sat_f64_u(cD)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4693384474015039488
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4686656218767294464
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = cB
	a6 = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(a6)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(b8)
	cE = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = cE
	cb = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = cC
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if O != 0 {
		goto s
	}
	a7 = Fn10115(m, 686296)
	a = m.M
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(a7)
	cc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn9394(m, b+704, b+16, 2444424, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
t:
	m.G0 = b + 3040
	return
a:
	return
c:
	ai = float64(1)
	goto d
e:
	aj = ai
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(u)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(w)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(A)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(D)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(G)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(J)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(O)
	goto t
}
func Fn6978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aF, b, aG, aH, K, u, d, aI, L, aJ, aK, e, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU int32
	var p, aV, aW, v, w, x, aX, N, aY, aZ, a0, a1, a2, O, a3, P int64
	var a4, a5, q, Q, R, S, T, a6, y, f, U, V, W, a7, z, X int64
	var Y, Z, a8, A, a9, ba, bb, bc, bd, be, bf, bg, bh, r, aa, ab int64
	var ac, ad, bi, B, ae, af, ag, bj, C, ah, ai, aj, ak, bk, D, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, s, al, am, an, ao, bu, E, ap int64
	var aq, ar, bv, F, as, at, au, bw, G, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, t, av, aw, ax, ay, bG, H, az, aA, aB, bH, I, aC, aD int64
	var aE, bI, J, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var g, h, i, bV, bW, bX, bY, bZ, j, c, b0, k, l, b1, n, b2 float64
	var o float64
	aF = m.G0
	b = aF - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aG-(b+720)) < 131073 {
		goto n
	}
	Fn8678(m, b+720)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
n:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = p
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aW
	g = *(*float64)(unsafe.Add(a, uint32(l7)))
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	v = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	K = 5
	Fn9120(m, b+672, K)
	a = m.M
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = u + base.I32_trunc_sat_f64_u(bV)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(x)
	aI = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(w)
	aX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682174609372479488
	bW = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bW
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	if L != 0 {
		goto A
	}
	aJ = Fn10115(m, 189968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aJ)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	aY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	Fn9394(m, b+624, b+320, 2176728, b+304)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
B:
	e = u + l1
	bX = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bX
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a2
	O = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	Fn10157(m, b+624, b+288, 108240, 2810112)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bY
	P = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a4
	bZ = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bZ
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Fn10157(m, b+624, b+272, 172760, 2810184)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	j = *(*float64)(unsafe.Add(a, uint32(b)+624))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+632))
	R = Q + -1
	if 3 < uint64(R) {
		goto b
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
o:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	c = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	U = f + -1
	if 3 < uint64(U) {
		goto c
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto F
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto G
	}
	W = V
H:
	z = W
p:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674181928
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = z
	X = w + -1
	if 3 < uint64(X) {
		goto d
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto I
	}
	Y = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Y) {
		goto J
	}
	Z = Y
K:
	A = Z
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = be
	Fn9895(m, b+624, b+256, b+240, b+224, 5, b+552)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bf
	b0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b0
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	Fn10157(m, b+624, b+208, 172776, 2810256)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+632))
	ab = aa + -1
	if 3 < uint64(ab) {
		goto e
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto L
	}
	ac = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ac) {
		goto M
	}
	ad = ac
N:
	B = ad
r:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	ae = f + -1
	if 3 < uint64(ae) {
		goto f
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto O
	}
	af = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(af) {
		goto P
	}
	ag = af
Q:
	C = ag
s:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674181912
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto g
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto R
	}
	aj = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(aj) {
		goto S
	}
	ak = aj
T:
	D = ak
t:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	bl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	Fn9895(m, b+624, b+192, b+176, b+160, 5, b+480)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	br = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = br
	b1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b1
	bs = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	Fn10157(m, b+624, b+144, 172792, 2810328)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	n = *(*float64)(unsafe.Add(a, uint32(b)+624))
	al = *(*int64)(unsafe.Add(a, uint32(b)+632))
	am = al + -1
	if 3 < uint64(am) {
		goto h
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto U
	}
	an = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(an) {
		goto V
	}
	ao = an
W:
	E = ao
u:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	ap = f + -1
	if 3 < uint64(ap) {
		goto i
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto X
	}
	aq = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aq) {
		goto Y
	}
	ar = aq
Z:
	F = ar
v:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674181896
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	as = x + -1
	if 3 < uint64(as) {
		goto j
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aa
	}
	at = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(at) {
		goto ab
	}
	au = at
ac:
	G = au
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	bx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	Fn9895(m, b+624, b+128, b+112, b+96, 5, b+408)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bD
	b2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b2
	bE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	Fn10157(m, b+624, b+80, 172808, 2810400)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	av = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aw = av + -1
	if 3 < uint64(aw) {
		goto k
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ad
	}
	ax = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ax) {
		goto ae
	}
	ay = ax
af:
	H = ay
x:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	az = f + -1
	if 3 < uint64(az) {
		goto l
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ag
	}
	aA = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aA) {
		goto ah
	}
	aB = aA
ai:
	I = aB
y:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -536561674181880
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	aC = v + -1
	if 3 < uint64(aC) {
		goto m
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aj
	}
	aD = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aD) {
		goto ak
	}
	aE = aD
al:
	J = aE
z:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	Fn9895(m, b+624, b+64, b+48, b+32, 5, b+336)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aU == 0 {
		goto am
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	Fn10004(m, l0, b+16, b)
	a = m.M
an:
	m.G0 = b + 2768
	return
a:
	return
A:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(L)
	goto B
b:
	y = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
C:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ao
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
ao:
	a6 = Fn9997(m, j)
	a = m.M
	y = a6
	goto o
D:
	T = 9221120237041090560
	goto E
c:
	z = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
F:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ap:
	a7 = Fn9997(m, c)
	a = m.M
	z = a7
	goto p
G:
	W = 9221120237041090560
	goto H
d:
	A = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto q
I:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
aq:
	a8 = Fn9997(m, i)
	a = m.M
	A = a8
	goto q
J:
	Z = 9221120237041090560
	goto K
e:
	B = aa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto r
L:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ar:
	bi = Fn9997(m, k)
	a = m.M
	B = bi
	goto r
M:
	ad = 9221120237041090560
	goto N
f:
	C = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
O:
	if base.F64_ge(c, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
as:
	bj = Fn9997(m, c)
	a = m.M
	C = bj
	goto s
P:
	ag = 9221120237041090560
	goto Q
g:
	D = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto t
R:
	if base.F64_ge(l, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
at:
	bk = Fn9997(m, l)
	a = m.M
	D = bk
	goto t
S:
	ak = 9221120237041090560
	goto T
h:
	E = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto u
U:
	if base.F64_ge(n, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
au:
	bu = Fn9997(m, n)
	a = m.M
	E = bu
	goto u
V:
	ao = 9221120237041090560
	goto W
i:
	F = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
X:
	if base.F64_ge(c, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
av:
	bv = Fn9997(m, c)
	a = m.M
	F = bv
	goto v
Y:
	ar = 9221120237041090560
	goto Z
j:
	G = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto w
aa:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto j
	}
aw:
	bw = Fn9997(m, h)
	a = m.M
	G = bw
	goto w
ab:
	au = 9221120237041090560
	goto ac
k:
	H = av<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto x
ad:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto k
	}
ax:
	bG = Fn9997(m, o)
	a = m.M
	H = bG
	goto x
ae:
	ay = 9221120237041090560
	goto af
l:
	I = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
ag:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
ay:
	bH = Fn9997(m, c)
	a = m.M
	I = bH
	goto y
ah:
	aB = 9221120237041090560
	goto ai
m:
	J = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto z
aj:
	if base.F64_ge(g, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
az:
	bI = Fn9997(m, g)
	a = m.M
	J = bI
	goto z
ak:
	aE = 9221120237041090560
	goto al
am:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
	goto an
}
func Fn7034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aZ, b, a0, a1, a2, a3, N, c, h, a4, p, A, a5, O, P, Q int32
	var a6, a7, R, i, a8, q, B, a9, S, T, U, V, ba, W, r, bb int32
	var s, C, bc, X, Y, Z, bd, be, aa, j, t, bf, e, ab, bg, bh int32
	var bi, bj, bk, bl, bm, bn, ac, k, bo, u, D, bp, ad, ae, af, ag int32
	var bq, br, bs, bt, bu, ah, ai, aj, bv, ak, al, E, v, bw, bx, by int32
	var bz, f, am, bA, w, F, an, bB, l, bC, x, G, bD, ao, ap, aq int32
	var ar, bE, bF, bG, as, y, bH, z, H, bI, at, au, av, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS int32
	var d, aw, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, ax, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ay, ce, cf, cg, ch, ci, az, cj int64
	var ck, cl, cm, cn, co, cp, cq, aA, aB, aC, aD, cr, I, aE, aF, cs int64
	var ct, cu, aG, cv, cw, cx, cy, n, aH, cz, cA, J, cB, aI, aJ, cC int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, aK, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, aL, cV, cW, cX, cY, cZ, c0, aM, aN, c1, c2, c3, c4 int64
	var c5, c6, c7, c8 int64
	var aO, aP, c9, da, db, dc, dd, de, aQ, aR, o, df, dg, aS, dh, g float64
	var aT, K, aU, aV, L, aW, di, dj, aX, aY, dk, dl float64
	_ = br
	aZ = m.G0
	b = aZ - 2704
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a0-(b+624)) < 131073 {
		goto d
	}
	Fn8678(m, b+624)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
d:
	d = 0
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
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(aw+-1) {
		goto w
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 269128)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 0
	N = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	c9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bV == 7 {
		goto y
	}
	h = N
z:
	if h == 0 {
		p = N
		goto A
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	p = a4
A:
	if p == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[53])))
	if int32(uint32(A)>>16) != p {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	O = c + a5
	P = A & 65535
	Q = P << 3
	*(*int64)(unsafe.Add(a, uint32(O+Q+A&65528)+8)) = 0
	a6 = 195
	*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))) = uint8(a6)
	Fn10056(m, h)
	a = m.M
B:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b1
	R = 0
	da = *(*float64)(unsafe.Add(a, uint32(l3)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b2 == 7 {
		goto C
	}
	i = R
D:
	if i == 0 {
		q = R
		goto E
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	q = a8
E:
	if q == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[54])))
	if int32(uint32(B)>>16) != q {
		goto h
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	S = c + a9
	T = B & 65535
	U = 3
	V = T << (uint(U) % 32)
	db = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(S+V+B&65528)+8)) = db
	*(*uint8)(unsafe.Add(a, uint32(S+T+V&524224))) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < uint32(U) {
		goto i
	}
	Fn10056(m, i)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 0
	W = 0
	dc = *(*float64)(unsafe.Add(a, uint32(l3)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b7 == 7 {
		goto F
	}
	r = W
G:
	if r == 0 {
		s = W
		goto H
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bb
H:
	if s == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[55])))
	if int32(uint32(C)>>16) != s {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	X = c + bc
	Y = C & 65535
	Z = Y << 3
	*(*int64)(unsafe.Add(a, uint32(X+Z+C&65528)+8)) = 0
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))) = uint8(bd)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l1)
	aa = c + l1
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+608)))
	dd = *(*float64)(unsafe.Add(a, uint32(aa)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	ce = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ce
	j = b + 512
	t = b + 360
	bf = m.G0
	e = bf - 48
	m.G0 = e
	ab = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ab == 6 {
		goto J
	}
	if ab != 33 {
		goto K
	}
	cf = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cg
	Fn8721(m, e+32, e+16)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = ci
	Fn8779(m, j, e)
	a = m.M
k:
	m.G0 = e + 48
	az = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(az+-1) {
		goto L
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto l
	}
m:
	Fn10017(m, 42, 243456)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if aw == 0 {
		goto f
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bU
	a2 = Fn10003(m, b+472)
	a = m.M
	if a2 == 0 {
		goto f
	}
	goto e
M:
	Fn10017(m, 42, 96824)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn10017(m, 42, 96824)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	h = base.I32_trunc_sat_f64_u(c9)
	goto z
g:
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bZ
	Fn9166(m, b+2688, b+456, 97528, b+440, 3091128, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto B
C:
	i = base.I32_trunc_sat_f64_u(da)
	goto D
h:
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b6
	Fn9166(m, b+2688, b+424, 128016, b+408, 3091200, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto i
F:
	r = base.I32_trunc_sat_f64_u(dc)
	goto G
j:
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cb
	Fn9166(m, b+2688, b+392, 128040, b+376, 3091272, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto I
J:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	de = *(*float64)(unsafe.Add(a, uint32(t)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+base.I32_trunc_sat_f64_u(de))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(bi)>>4) & 1)
	goto k
K:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto k
l:
	Fn9120(m, b+560, 4)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cm
	Fn10157(m, b+544, b+328, 376, 3091344)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cq
	Fn9306(m, b+2688, b+312, b+296)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(l6)))
	aA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aB = aA + -1
	if 3 < uint64(aB) {
		goto c
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto P
	}
	aC = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(aC) {
		goto Q
	}
	aD = aC
R:
	I = aD
n:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	aE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	cs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	Fn9895(m, b+528, b+280, b+264, b+248, 1, b+504)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if bn == 0 {
		goto O
	}
	ac = 0
	df = *(*float64)(unsafe.Add(a, uint32(l3)))
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cu == 7 {
		goto S
	}
	k = ac
T:
	if k == 0 {
		u = ac
		goto U
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	u = bo
U:
	if u == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[56])))
	if int32(uint32(D)>>16) != u {
		goto o
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	bp = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ad = c + bp
	ae = D & 65535
	af = 3
	ag = ae << (uint(af) % 32)
	dg = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(ad+ag+D&65528)+8)) = dg
	*(*uint8)(unsafe.Add(a, uint32(ad+ae+ag&524224))) = uint8(aG)
	if uint32(base.I32_wrap_i64(aG)) < uint32(af) {
		goto p
	}
	Fn10056(m, k)
	a = m.M
p:
	aS = *(*float64)(unsafe.Add(a, uint32(l4)))
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	br = base.B2i32(n == 0)
	if n == 0 {
		goto V
	}
	if n != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(aS) != 0 {
		goto q
	}
V:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aH
W:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cH
	Fn9067(m, b+2688, b+152)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ah = b + 2688
X:
	g = *(*float64)(unsafe.Add(a, uint32(ah)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto Y
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	aV = base.F64_convert_i32_u(aj & 128)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aV
	L = aV
aa:
	aW = float64(0)
	if base.F64_gt(L, aW)|base.F64_lt(L, aW) != 1 {
		goto ab
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cJ
	bv = 2
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[22]))))
	E = ak * 12
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	bw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[24])))
	if uint32(bw) <= uint32(v) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23]))) = v + al
	bx = *(*int32)(unsafe.Add(a, _consts[25]))
	by = 72
	*(*uint8)(unsafe.Add(a, uint32(bx+int32(uint32(v)>>4)))) = uint8(by)
	f = v
ad:
	am = 0
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	w = bA + f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cL
	F = 0
	Fn10109(m, f, F, b+136)
	a = m.M
	an = c + f
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = -2243003720663040
	*(*int32)(unsafe.Add(a, uint32(an))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 72
	bB = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if bB == F {
		goto N
	}
	di = *(*float64)(unsafe.Add(a, uint32(l3)))
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cM == 7 {
		goto ae
	}
	l = 0
af:
	if l == 0 {
		x = F
		goto ag
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	x = bC
ag:
	if x == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[57])))
	if int32(uint32(G)>>16) != x {
		goto r
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	bD = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ao = c + bD
	ap = G & 65535
	aq = 3
	ar = ap << (uint(aq) % 32)
	dj = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(ao+ar+G&65528)+8)) = dj
	*(*uint8)(unsafe.Add(a, uint32(ao+ap+ar&524224))) = uint8(aK)
	if uint32(base.I32_wrap_i64(aK)) < uint32(aq) {
		goto s
	}
	Fn10056(m, l)
	a = m.M
s:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cS
ab:
	if n == 0 {
		goto b
	}
	if n != 7 {
		goto ah
	}
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		goto b
	}
ah:
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	Fn10157(m, b+608, b+88, 222304, 3091632)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(aL+-1) {
		goto ai
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto t
	}
b:
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c8
	m.G0 = b + 2704
	return
L:
	if az == 0 {
		goto m
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ck
	bj = Fn10003(m, b+344)
	a = m.M
	if bj == 0 {
		goto m
	}
	goto l
c:
	I = aA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto n
P:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto c
	}
aj:
	cr = Fn9997(m, o)
	a = m.M
	I = cr
	goto n
Q:
	aD = 9221120237041090560
	goto R
S:
	k = base.I32_trunc_sat_f64_u(df)
	goto T
o:
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cy
	Fn9166(m, b+2688, b+232, 128032, b+216, 3091416, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto p
q:
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cA
	Fn10157(m, b+592, b+200, 244056, 3091488)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	cB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cB
	if base.I32_wrap_i64(J) != 4 {
		goto ak
	}
	aI = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aJ
	cC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	Fn9070(m, b+2688, 6, b+184, b+168)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cF
	dh = *(*float64)(unsafe.Add(a, uint32(b)+592))
	L = dh
	goto aa
ak:
	if J == 1 {
		ah = b + 608
		goto X
	}
	goto W
Y:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		ai = 0
		goto al
	}
	aT = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aT)), g)
	if base.F64_lt(K, float64(0)) != 0 {
		goto am
	}
	aU = K
an:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
al:
	aj = ai
	goto Z
am:
	aU = base.F64_add(K, aT)
	goto an
ac:
	bz = Fn10019(m, al, 72)
	a = m.M
	f = bz
	goto ad
ae:
	l = base.I32_trunc_sat_f64_u(di)
	goto af
r:
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cQ
	Fn9166(m, b+2688, b+120, 244576, b+104, 3091560, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto s
t:
	as = 0
	dk = *(*float64)(unsafe.Add(a, uint32(l3)))
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cX == 7 {
		goto ao
	}
	y = as
ap:
	if y == 0 {
		z = as
		goto aq
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = bH
aq:
	if z == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[58])))
	if int32(uint32(H)>>16) != z {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	at = c + bI
	au = H & 65535
	av = au << 3
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cY
	dl = *(*float64)(unsafe.Add(a, uint32(at+av+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = dl
v:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aM
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c2
	Fn10157(m, b+576, b+40, 222304, 3091776)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if bL == 0 {
		goto M
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	Fn9166(m, b+2688, b+24, 222304, b+8, 3091848, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
ai:
	if aL == 0 {
		goto b
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cW
	bG = Fn10003(m, b+72)
	a = m.M
	if bG == 0 {
		goto b
	}
	goto t
ao:
	y = base.I32_trunc_sat_f64_u(dk)
	goto ap
u:
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c0
	Fn9162(m, b+2688, b+56, 128032, 3091704)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto v
	goto v
}
func Fn7513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aq, a, ar, as, f, c, at, au, av, aw, ax, ay, n, az, u, v int32
	var g, w, o, aA, aB, aC, x, aD, aE, aF, aG, aH, y, aI, aJ, z int32
	var aK, A, p, aL, aM, aN, aO, aP, aQ, aR, aS, aT, q, aU, B, j int32
	var aV, C, aW, aX int32
	var d, D, E, aY, aZ, a0, a1, a2, a3, F, G, a4, a5, H, a6, a7 int64
	var I, J, k, a8, a9, ba, bb, K, bc, h, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, L, N, bv, O int64
	var bw, bx, by, P, Q, R, S, bz, bA, T, bB, bC, U, bD, bE, V int64
	var W, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, X, Y, Z, aa, l int64
	var bP, bQ, bR, bS, ab, bT, bU, bV, r, bW, ac, ad, bX, bY, bZ, b0 int64
	var b1, b2, ae, b3, b4, b5, af, b6, b7, b8, b9, ca int64
	var s, cb, cc, cd, ce, cf, ag, t, e, i, cg, ch, ci, ah, ai, aj float64
	var ak, al, am, cj, ck, cl, cm, cn, an, ao, ap, co, cp float64
	aq = m.G0
	a = aq - 3008
	m.G0 = a
	if 33030144 <= uint32(a+960) {
		goto g
	}
	ar = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ar-(a+960)) < 131073 {
		goto g
	}
	Fn8678(m, a+960)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = d
	s = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = 37
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	c = f + l1
	D = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	cb = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = D
	E = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[59]))))
	cc = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = D
	aY = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = d
	aZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	a0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aZ
	Fn9876(m, a+896, a+656, a+640, a+624, a+608)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(b, uint32(a)+904))
	if au != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 1
	cd = *(*float64)(unsafe.Add(b, uint32(a)+896))
	av = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(cd))))
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(av)
	n = a + 880
h:
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	cf = *(*float64)(unsafe.Add(b, uint32(n)))
	ag = base.F64_add(cf, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = ag
	t = ag
m:
	if base.F64_ge(t, float64(0)) == 0 {
		goto n
	}
	e = t
	i = float64(0)
o:
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = s
	I = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = I
	cg = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = cg
	J = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = J
	ch = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = ch
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = I
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = k
	a9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = J
	bb = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bb
	Fn9876(m, a+784, a+528, a+512, a+496, a+480)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = K
	bc = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = e
	u = base.I32_wrap_i64(K)
	if u != 72 {
		goto p
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto i
	}
	g = base.I32_trunc_sat_f64_u(e)
q:
	if 2147483646 < uint32(g) {
		goto j
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto j
	}
	ci = *(*float64)(unsafe.Add(b, uint32(a)+896))
	w = base.I32_trunc_sat_f64_u(ci)
	o = f + w
	aA = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(aA) <= uint32(g) {
		goto d
	}
	aB = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(aB) <= uint32(g) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(b, uint32(o)+4))
	h = *(*int64)(unsafe.Add(b, uint32(f+aC+g<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = h
e:
	N = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = N
	bv = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bv
	if base.I32_wrap_i64(N) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(w)
	O = 72
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = O
	bw = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bw
	Fn9424(m, a+832, a+368, g)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
s:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = by
f:
	P = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = P
	Fn10157(m, a+944, a+352, 97528, 6000072)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = R
	S = 4693531946012114944
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = R
	bz = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bA
	y = Fn10151(m, a+336, a+320)
	b = m.M
	if y != 2 {
		z = y
		goto t
	}
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = T
	bB = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bC
	U = 4693531946012114944
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = T
	aI = Fn9093(m, a+304, a+288)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = aI
t:
	if z == 0 {
		goto b
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bE
	Fn10157(m, a+928, a+272, 842824, 6000144)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	ah = *(*float64)(unsafe.Add(b, uint32(l3)))
	ai = *(*float64)(unsafe.Add(b, uint32(a)+928))
	W = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if W != 1 {
		goto u
	}
	if V != 1 {
		goto b
	}
	if base.F64_eq(ai, ah) != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = i
	aj = float64(0)
	if base.F64_gt(i, aj)|base.F64_lt(i, aj) != 0 {
		ak = i
		goto v
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bO
	Fn10157(m, a+784, a+16, 97528, 6000288)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = Y
	*(*int64)(unsafe.Add(b, uint32(a))) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = X
	aO = Fn10129(m, a, 615224, 4)
	b = m.M
	ak = base.F64_convert_i32_s(aO)
v:
	al = base.F64_add(e, float64(-1))
	if base.F64_ge(al, float64(0)) != 0 {
		e = al
		i = ak
		goto o
	}
n:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
w:
	m.G0 = a + 3008
	return
a:
	return
l:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a3
	Fn9872(m, a+880, a+592)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if base.I32_wrap_i64(F) != 4 {
		goto x
	}
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = G
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a5
	H = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = G
	Fn9070(m, a+864, 1, a+560, a+544)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(b, uint32(a)+864))
	t = ce
	goto m
x:
	if F == 1 {
		n = a + 880
		goto h
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a7
	Fn9067(m, a+784, a+576)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = a + 784
	goto h
c:
	am = float64(0)
	if base.F64_gt(i, am)|base.F64_lt(i, am) != 0 {
		ap = float64(700768)
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = e
	Z = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = 37
	cj = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = s
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Z
	aa = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[59]))))
	ck = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Z
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = l
	bP = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = l
	bQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aa
	bS = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bS
	Fn9876(m, a+784, a+192, a+176, a+160, a+144)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ab
	bT = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bT
	if base.I32_wrap_i64(ab) != 72 {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	cl = *(*float64)(unsafe.Add(b, uint32(a)+864))
	aQ = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(cl))))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(aQ)
	q = a + 832
k:
	cn = *(*float64)(unsafe.Add(b, uint32(q)))
	an = base.F64_add(cn, float64(-1))
A:
	if base.F64_eq(e, an) != 0 {
		goto B
	}
	ao = float64(882704)
C:
	ap = ao
y:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = b2
	Fn10157(m, a+784, a+64, 142488, 6000216)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ae
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = b3
	co = *(*float64)(unsafe.Add(b, uint32(a)+928))
	B = 2
	Fn9120(m, a+784, B)
	b = m.M
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = b5
	cp = *(*float64)(unsafe.Add(b, uint32(a)+896))
	j = f + base.I32_trunc_sat_f64_u(cp)
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(ae)
	aV = 195
	*(*uint8)(unsafe.Add(b, uint32(j)+17)) = uint8(aV)
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = ap
	*(*float64)(unsafe.Add(b, uint32(j)+24)) = co
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(B)
	C = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[61])))
	if C != 0 {
		goto D
	}
	aW = Fn10115(m, 882840)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = base.F64_convert_i32_u(aW)
	af = 72
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = af
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = b8
	Fn9394(m, a+784, a+48, 2597208, a+32)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
E:
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ca
	goto w
d:
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = L
	goto e
p:
	if u&-129 != 67 {
		goto F
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bm
	Fn9060(m, a+784, a+432, a+416)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bo
	goto f
i:
	if base.F64_gt(e, float64(0)) != 0 {
		goto G
	}
	v = 0
H:
	g = v
	goto q
G:
	v = -1
	goto H
j:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bg
	Fn9878(m, a+784, a+400, a+384)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bi
	goto f
r:
	if h&4398046511104 != 0 {
		x = a + 784
		*(*int64)(unsafe.Add(b, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
F:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bs
	Fn9878(m, a+784, a+464, a+448)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bu
	goto f
u:
	A = base.I32_wrap_i64(V)
	p = base.I32_wrap_i64(W)
	if p&-129 != 67 {
		goto I
	}
	if A&-129 == 67 {
		goto J
	}
I:
	if p != A {
		goto b
	}
	if p != 4 {
		goto K
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bI
	aL = Fn10146(m, a+256, a+240)
	b = m.M
	if aL == 0 {
		goto c
	}
	goto b
K:
	if base.I32_trunc_sat_f64_u(ai) == base.I32_trunc_sat_f64_u(ah) {
		goto c
	}
	goto b
J:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bM
	aM = Fn10130(m, a+224, a+208)
	b = m.M
	if aM == 0 {
		goto b
	}
	goto c
z:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bV
	Fn9872(m, a+784, a+128)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = r
	bW = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bW
	if base.I32_wrap_i64(r) != 4 {
		goto L
	}
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ac
	ad = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ad
	bX = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ad
	Fn9070(m, a+784, 1, a+96, a+80)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cm = *(*float64)(unsafe.Add(b, uint32(a)+784))
	an = cm
	goto A
L:
	if r == 1 {
		q = a + 832
		goto k
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b0
	Fn9067(m, a+784, a+112)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	q = a + 784
	goto k
B:
	ao = float64(700752)
	goto C
D:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(C)
	goto E
}
func Fn7551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, b, aq, ar, i, c, A, B, as, C, e, at, D, au, av, aw int32
	var ax, ay, az, aA, aB, E, F, aC, j, p, aD, f, G, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, t, aR, aS, u, aT, aU int32
	var aV, aW, aX, H, aY int32
	var d, I, k, aZ, a0, q, J, K, a1, a2, a3, a4, a5, a6, r, a7 int64
	var a8, a9, ba, bb, bc, l, bd, be, bf, bg, bh, bi, bj, L, N, bk int64
	var bl, O, bm, P, bn, bo, bp, bq, br, Q, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, R, S, T, bC, v, U, V, W, X, bD, w, Y int64
	var Z, bE, bF, bG, bH, g, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, aa, bU, bV, bW, bX, bY, bZ, b0, b1, b2, ab, b3, b4, b5 int64
	var b6, b7, b8, b9, ac, ad, ae, ca, cb, cc, cd, ce, cf, cg int64
	var af, x, ag, n, ah, s, ch, ci, h, cj, ai, aj, ak, ck, cl, cm float64
	var al, am, o, cn, co, y, an, cp, z, ao, cq, cr float64
	_ = aM
	ap = m.G0
	b = ap - 5040
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aq-(b+912)) < 131073 {
		goto g
	}
	Fn8678(m, b+912)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	af = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = af
	x = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = x
	I = 255
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = base.I64_extend_i32_u(A) & I
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ag = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = base.I64_extend_i32_u(B) & I
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = n
	if 1 < uint64(k+-1) {
		goto s
	}
	ah = float64(0)
	if base.F64_gt(n, ah)|base.F64_lt(n, ah) != 1 {
		goto b
	}
	s = n
	q = k
h:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = s
	C = 5
	Fn9120(m, b+832, C)
	a = m.M
	ch = *(*float64)(unsafe.Add(a, uint32(b)+832))
	e = i + base.I32_trunc_sat_f64_u(ch)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = J
	at = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+19)) = uint16(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = J
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = ag
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = af
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = s
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	if D != 0 {
		goto t
	}
	au = Fn10115(m, 536504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(au)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	Fn9394(m, b+2992, b+592, 2326200, b+576)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
u:
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a4
	ci = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ci
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a6
	Fn10157(m, b+880, b+560, 46288, 2326272)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	Fn9876(m, b+2992, b+544, b+528, b+512, b+496)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	h = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if bd != 7 {
		goto v
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(cj) == 0 {
		goto w
	}
v:
	be = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bf
	Fn10157(m, b+816, b+480, 46288, 2326344)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bh
	Fn10157(m, b+2992, b+464, 439728, 2326416)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	L = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	Fn10157(m, b+2992, b+448, 451688, 2326488)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = l
	if 1 < uint64(l+-1) {
		goto x
	}
	ak = float64(0)
	if base.F64_gt(h, ak)|base.F64_lt(h, ak) == 1 {
		goto i
	}
j:
	if base.I32_wrap_i64(L) != 0 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(ai) == 0 {
		goto z
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ai
A:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b0
	if base.I32_wrap_i64(N) != 0 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto C
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aj
D:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33030144 <= uint32(b+2992) {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+2992)) < 131073 {
		goto k
	}
	Fn8678(m, b+2992)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
k:
	H = i + aV
	cr = *(*float64)(unsafe.Add(a, uint32(H)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = cr
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ac
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ad
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(H)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	ca = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	Fn7544(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
E:
	m.G0 = b + 5040
	return
a:
	return
b:
	s = float64(0)
	q = 195
	goto h
s:
	if k == 0 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a0
	as = Fn10003(m, b+608)
	a = m.M
	if as != 0 {
		s = n
		q = k
		goto h
	}
	goto b
t:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(D)
	goto u
c:
	Fn10017(m, 42, 243456)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96968)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(E)
	F = i + E
	O = int64(*(*uint8)(unsafe.Add(a, uint32(F)+256)))
	ck = *(*float64)(unsafe.Add(a, uint32(F)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	bm = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	Fn10157(m, b+2992, b+416, 438432, 4460280)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cl
	P = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	bn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	j = b + 672
	p = b + 400
	aD = m.G0
	f = aD - 48
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if G == 6 {
		goto F
	}
	if G != 33 {
		goto G
	}
	bo = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bp
	Fn8721(m, f+32, f+16)
	a = m.M
	bq = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = br
	Fn8779(m, j, f)
	a = m.M
l:
	m.G0 = f + 48
	Q = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(Q+-1) {
		goto H
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+672))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto m
	}
	goto c
x:
	if l == 0 {
		goto j
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	aB = Fn10003(m, b+432)
	a = m.M
	if aB == 0 {
		goto j
	}
	goto i
F:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	cm = *(*float64)(unsafe.Add(a, uint32(p)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(cm))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(aG)>>4) & 1)
	goto l
G:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto l
m:
	Fn9120(m, b+2992, 4)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	Fn10157(m, b+800, b+368, 376, 4460352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bB
	Fn9306(m, b+2992, b+352, b+336)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	R = l + -1
	if 3 < uint64(R) {
		goto d
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto I
	}
	S = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(S) {
		goto J
	}
	T = S
K:
	v = T
n:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = v
	o = *(*float64)(unsafe.Add(a, uint32(b)+816))
	U = *(*int64)(unsafe.Add(a, uint32(b)+824))
	V = U + -1
	if 3 < uint64(V) {
		goto e
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto L
	}
	W = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(W) {
		goto M
	}
	X = W
N:
	w = X
o:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	Y = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	bE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	Fn9895(m, b+784, b+320, b+304, b+288, 2, b+656)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bG
	cn = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cn
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bH
	co = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = co
	aL = *(*int32)(unsafe.Add(a, _consts[11]))
	aM = Fn10113(m, aL+4728, l1)
	a = m.M
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	bK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	Fn7550(m, l0, b+272, aN, b+256, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto E
H:
	if Q == 0 {
		goto c
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bt
	aH = Fn10003(m, b+384)
	a = m.M
	if aH == 0 {
		goto c
	}
	goto m
d:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
I:
	if base.F64_ge(h, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
O:
	bC = Fn9997(m, h)
	a = m.M
	v = bC
	goto n
J:
	T = 9221120237041090560
	goto K
e:
	w = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto o
L:
	if base.F64_ge(o, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto e
	}
P:
	bD = Fn9997(m, o)
	a = m.M
	w = bD
	goto o
M:
	X = 9221120237041090560
	goto N
z:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = x
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	y = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = base.I64_extend_i32_u(t) & 255
	if 1 < uint32((t+-1)&255) {
		goto Q
	}
	an = float64(0)
	if base.F64_gt(y, an)|base.F64_lt(y, an) == 1 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 0
R:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bY
	goto A
p:
	cp = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cp
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	bU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	Fn9878(m, b+864, b+144, b+128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto R
Q:
	if t&255 == 0 {
		goto q
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	aR = Fn10003(m, b+160)
	a = m.M
	if aR == 0 {
		goto q
	}
	goto p
C:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = x
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	z = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = base.I64_extend_i32_u(u) & 255
	if 1 < uint32((u+-1)&255) {
		goto S
	}
	ao = float64(0)
	if base.F64_gt(z, ao)|base.F64_lt(z, ao) == 1 {
		goto f
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 0
T:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b9
	goto D
f:
	cq = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cq
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
	Fn9889(m, b+2992, b+96, b+80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b7
	goto T
S:
	if u&255 == 0 {
		goto r
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b2
	aT = Fn10003(m, b+112)
	a = m.M
	if aT == 0 {
		goto r
	}
	goto f
	goto f
}
func Fn8738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, a3, a4, a5, a6, a7, a8, a9, ba, ae, bb, bc, bd, be, bf, bg int64
	var bh, bi, af, k, bj, bk, bl, bm, ag, bn, bo, bp, I, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, ah, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, ai, bP, bQ, bR, J, bS, bT, bU, aj int64
	var ak, bV, bW, bX, bY, al, bZ, b0, b1, b2, b3 int64
	var b4, b, b5, b6, b7, b8, b9, ca, cb, cc, cd, j, c, ce, w, am int32
	var an, K, ao, ap, L, N, cf, n, cg, ch, aq, O, ar, ci, as, at int32
	var au, cj, av, aw, P, ck, ax, ay, cl, az, aA, cm, cn, co, aB, cp int32
	var cq, Q, cr, cs, ct, R, cu, cv, aC, cw, cx, cy, aD, o, x, S int32
	var T, U, aE, aF, cz, cA, V, p, aG, aH, y, cB, cC, cD, aI, q int32
	var cE, cF, cG, aJ, cH, cI, cJ, aK, z, cK, aL, A, cL, aM, r, B int32
	var W, X, Y, aN, aO, cM, cN, Z, cO, cP, cQ, cR int32
	var l, cS, cT, s, aa, aP, aQ, C, D, aR, f, cU, cV, t, ab, aS float64
	var aT, E, F, aU, d, ac, aV, h, cW, cX, G, u, i, e, cY, aW float64
	var aX, aY, v, ad, H, cZ, aZ, a0, a1, a2 float64
	g = 0
	b4 = m.G0
	b = b4 - 608
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	Fn8723(m, b+576, b+448)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	Fn9188(m, b+592, b+432)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+592))
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b7 != 1 {
		goto D
	}
	cS = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = cS
E:
	aa = float64(0)
	if base.F64_gt(s, aa)|base.F64_lt(s, aa) != 1 {
		D = aa
		goto k
	}
	if base.F64_eq(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		C = s
		goto F
	}
	aP = float64(0)
	aQ = base.F64_trunc(s)
	if base.F64_eq(aQ, aP) != 0 {
		D = aP
		goto k
	}
	C = aQ
F:
	if base.F64_lt(C, float64(0)) != 0 {
		goto G
	}
	D = C
k:
	if base.F64_gt(D, l) == 0 {
		f = D
		goto e
	}
	f = l
e:
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b9 == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = l
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ca != 1 {
		goto I
	}
	cU = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = cU
J:
	ab = float64(0)
	if base.F64_gt(t, ab)|base.F64_lt(t, ab) != 1 {
		F = ab
		goto l
	}
	if base.F64_eq(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		E = t
		goto K
	}
	aS = float64(0)
	aT = base.F64_trunc(t)
	if base.F64_eq(aT, aS) != 0 {
		F = aS
		goto l
	}
	E = aT
K:
	if base.F64_lt(E, float64(0)) != 0 {
		goto L
	}
	F = E
l:
	if base.F64_gt(F, l) == 0 {
		d = F
		goto f
	}
H:
	d = l
f:
	ac = float64(0)
	aV = base.F64_sub(d, f)
	if base.F64_lt(aV, ac) != 0 {
		goto M
	}
	h = aV
N:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = h
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	Fn9145(m, b+544, b+384, b+368)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if cd != 72 {
		goto g
	}
	be = int64(*(*uint32)(unsafe.Add(a, uint32(b)+552)))
	if be != 72 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	cW = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = base.I32_trunc_sat_f64_u(cW)
	ce = *(*int32)(unsafe.Add(a, uint32(j+c)+12))
	if ce != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 72
	cX = *(*float64)(unsafe.Add(a, uint32(b)+576))
	w = base.I32_trunc_sat_f64_u(cX)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(w)
	G = base.F64_convert_i32_u(c)
	if base.F64_le(d, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_gt(h, float64(0)) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = d
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto m
	}
	K = base.I32_trunc_sat_f64_s(f)
O:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto n
	}
	L = base.I32_trunc_sat_f64_s(d)
P:
	if L <= K {
		goto Q
	}
	N = j + w
	cf = *(*int32)(unsafe.Add(a, uint32(N)))
	n = K
R:
	if uint32(cf) <= uint32(n) {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(cg) <= uint32(n) {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bf = *(*int64)(unsafe.Add(a, uint32(j+ch+n<<3)))
	if bf == 0 {
		goto c
	}
	aq = n + 1
	if aq < n {
		goto S
	}
	O = aq
T:
	if O < L {
		n = O
		goto R
	}
Q:
	ar = 0
	ci = Fn10111(m, w, ar)
	a = m.M
	if base.F64_gt(h, float64(-2.147483649e+09)) == ar {
		goto o
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto o
	}
	au = base.I32_trunc_sat_f64_s(h)
U:
	cj = Fn10111(m, c, au)
	a = m.M
	u = base.F64_mul(h, float64(8))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto p
	}
	P = base.I32_trunc_sat_f64_s(u)
V:
	if P == 0 {
		goto W
	}
	base.MemoryCopy(m, j+cj, j+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(f, float64(8)), base.F64_convert_i32_u(ci))), P)
W:
	if c == 0 {
		goto b
	}
	ck = 0
	ax = *(*int32)(unsafe.Add(a, _consts[63]))
	if ax == ck {
		goto b
	}
	ay = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ax) {
		goto X
	}
	cl = *(*int32)(unsafe.Add(a, _consts[64]))
	az = int32(uint32(c) >> 5)
	aA = cl + az&134217472 + az&224
	bg = *(*int64)(unsafe.Add(a, uint32(aA)))
	bh = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	if bg&(int64(1)<<(uint(base.I64_extend_i32_u(ay))%64))&(bh^-1) == 0 {
		goto Y
	}
X:
	cm = *(*int32)(unsafe.Add(a, _consts[65]))
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(c)>>9)))) = uint8(cn)
Y:
	co = *(*int32)(unsafe.Add(a, _consts[25]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(co+ay))))
	if aB == 72 {
		goto b
	}
	if aB == 246 {
		goto b
	}
	cp = 72
	cq = *(*int32)(unsafe.Add(a, _consts[66]))
	Q = int32(uint32(c) >> 13)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq+Q))))
	switch cr + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
b:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_u(h)
ab:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	S = x + c
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(T) <= uint32(o) {
		V = x
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(U) <= uint32(o) {
		V = x
		goto r
	}
	if uint32(T) < uint32(U) {
		goto ac
	}
	aE = U
ad:
	aF = (aE - o) << 3
	if aF == 0 {
		goto ae
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)+4))
	base.MemoryFill(m, x+cz+o<<3, int32(0), aF)
ae:
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	V = cA
r:
	*(*int32)(unsafe.Add(a, uint32(V+c))) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = G
s:
	m.G0 = b + 608
	return
a:
	return
D:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a8
	Fn9062(m, b+592, b+416)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+592))
	s = cT
	goto E
G:
	aR = base.F64_add(l, C)
	if base.F64_lt(aR, float64(0)) == 0 {
		f = aR
		goto e
	}
	f = float64(0)
	goto e
L:
	aU = base.F64_add(l, E)
	if base.F64_lt(aU, float64(0)) == 0 {
		d = aU
		goto f
	}
	d = float64(0)
	goto f
I:
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ba
	Fn9062(m, b+592, b+400)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+592))
	t = cV
	goto J
M:
	h = ac
	goto N
g:
	if base.F64_lt(f, d) == 0 {
		a2 = ac
		goto af
	}
	ad = float64(0)
	H = f
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = H
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	bP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	bR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bR
	Fn9189(m, b+592, b+352, b+336)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(cZ, float64(0)) != 0 {
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = H
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	bS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	bU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bU
	Fn9193(m, b+592, b+320, b+304)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ak
	bV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	Fn9291(m, b+592, b+288, b+272, b+256)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
ah:
	aZ = float64(1)
	a0 = base.F64_add(ad, aZ)
	a1 = base.F64_add(H, aZ)
	if base.F64_lt(a1, d) != 0 {
		ad = a0
		H = a1
		goto ag
	}
	a2 = a0
af:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a2
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = al
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b1
	Fn9236(m, b+592, b+240, b+224)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
	goto s
c:
	if base.F64_lt(f, d) == 0 {
		v = float64(0)
		goto ai
	}
	p = j + w
	i = float64(0)
	e = f
aj:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto t
	}
	y = base.I32_trunc_sat_f64_s(e)
ak:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cB) <= uint32(y) {
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cC) <= uint32(y) {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = *(*int64)(unsafe.Add(a, uint32(j+cD+y<<3)))
	if bi == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = G
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = e
	if base.F64_gt(e, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto u
	}
	q = base.I32_trunc_sat_f64_u(e)
al:
	if 2147483646 < uint32(q) {
		goto v
	}
	if base.F64_ne(e, base.F64_convert_i32_u(q)) != 0 {
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cE) <= uint32(q) {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cF) <= uint32(q) {
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = *(*int64)(unsafe.Add(a, uint32(j+cG+q<<3)))
	if k == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(k) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
j:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
an:
	if base.F64_gt(i, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto w
	}
	A = base.I32_trunc_sat_f64_u(i)
ao:
	if 2147483646 < uint32(A) {
		goto x
	}
	if base.F64_ne(i, base.F64_convert_i32_u(A)) != 0 {
		goto x
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bG
	Fn10112(m, c, A, b+128)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bI
d:
	aW = float64(1)
	aX = base.F64_add(i, aW)
	aY = base.F64_add(e, aW)
	if base.F64_lt(aY, d) != 0 {
		i = aX
		e = aY
		goto aj
	}
	v = aX
ai:
	if base.F64_gt(v, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto y
	}
	r = base.I32_trunc_sat_f64_u(v)
ap:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	W = B + c
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(X) <= uint32(r) {
		Z = B
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(Y) <= uint32(r) {
		Z = B
		goto z
	}
	if uint32(X) < uint32(Y) {
		goto aq
	}
	aN = Y
ar:
	aO = (aN - r) << 3
	if aO == 0 {
		goto as
	}
	cM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	base.MemoryFill(m, B+cM+r<<3, int32(0), aO)
as:
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = cN
z:
	*(*int32)(unsafe.Add(a, uint32(Z+c))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = G
	goto s
m:
	if base.F64_lt(f, float64(0)) != 0 {
		goto at
	}
	am = 2147483647
au:
	if base.F64_ne(f, f) != 0 {
		goto av
	}
	an = am
aw:
	K = an
	goto O
at:
	am = -2147483648
	goto au
av:
	an = 0
	goto aw
n:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ax
	}
	ao = 2147483647
ay:
	if base.F64_ne(d, d) != 0 {
		goto az
	}
	ap = ao
aA:
	L = ap
	goto P
ax:
	ao = -2147483648
	goto ay
az:
	ap = 0
	goto aA
S:
	O = 2147483647
	goto T
o:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aB
	}
	as = 2147483647
aC:
	if base.F64_ne(h, h) != 0 {
		goto aD
	}
	at = as
aE:
	au = at
	goto U
aB:
	as = -2147483648
	goto aC
aD:
	at = 0
	goto aE
p:
	if base.F64_lt(u, float64(0)) != 0 {
		goto aF
	}
	av = 2147483647
aG:
	if base.F64_ne(u, u) != 0 {
		goto aH
	}
	aw = av
aI:
	P = aw
	goto V
aF:
	av = -2147483648
	goto aG
aH:
	aw = 0
	goto aI
A:
	cy = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(c)>>4)))) = uint8(cp)
	goto b
aa:
	if c&8191 != 0 {
		goto b
	}
	goto A
Z:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[67]))
	R = ct + Q*12
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if cu&8 == cs {
		aC = Q
		goto aJ
	}
	cv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aC = cv
aJ:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	cx = base.I32_rem_u_s(c-aC<<13, cw)
	if cx == 0 {
		goto A
	}
	goto b
q:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aK
	}
	aD = 0
aL:
	o = aD
	goto ab
aK:
	aD = -1
	goto aL
ac:
	aE = T
	goto ad
t:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aM
	}
	aG = 2147483647
aN:
	if base.F64_ne(e, e) != 0 {
		goto aO
	}
	aH = aG
aP:
	y = aH
	goto ak
aM:
	aG = -2147483648
	goto aN
aO:
	aH = 0
	goto aP
i:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
	goto j
h:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = e
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	bn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	Fn9189(m, b+592, b+112, b+96)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(cY, float64(0)) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = G
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	bq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	bs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = i
	Fn9290(m, b+592, b+80, b+64)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bu
	if base.F64_gt(i, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto B
	}
	z = base.I32_trunc_sat_f64_u(i)
aQ:
	if 2147483646 < uint32(z) {
		goto C
	}
	if base.F64_ne(i, base.F64_convert_i32_u(z)) != 0 {
		goto C
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	Fn10112(m, c, z, b)
	a = m.M
	goto d
u:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aR
	}
	aI = 0
aS:
	q = aI
	goto al
aR:
	aI = -1
	goto aS
v:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	Fn9290(m, b+480, b+208, b+192)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto an
am:
	if k&4398046511104 != 0 {
		aJ = b + 592
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto j
B:
	if base.F64_gt(i, float64(0)) != 0 {
		goto aT
	}
	aK = 0
aU:
	z = aK
	goto aQ
aT:
	aK = -1
	goto aU
C:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	Fn9292(m, b+592, b+48, b+32, b+16)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto d
w:
	if base.F64_gt(i, float64(0)) != 0 {
		goto aV
	}
	aL = 0
aW:
	A = aL
	goto ao
aV:
	aL = -1
	goto aW
x:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	Fn9292(m, b+464, b+176, b+160, b+144)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto d
y:
	if base.F64_gt(v, float64(0)) != 0 {
		goto aX
	}
	aM = 0
aY:
	r = aM
	goto ap
aX:
	aM = -1
	goto aY
aq:
	aN = X
	goto ar
}
func Fn8892(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, S, c, y, b, d, e, T, z, l, f, g, n, o, p, A int32
	var B, U, V, q, C, D, E, r, h, i, s, t, u, F, G, W int32
	var H, X, v, Y, I, j, Z, J, K, aa, ab, ac, L, ad, w, ae int32
	var af, ag, x, ah, ai, N, aj, ak, al int32
	var am, k float64
	var O, an, P, ao, ap, aq, Q int64
	R = 0
	S = m.G0
	c = S - 32
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(am)
	d = y + b
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(y+e)))
	if T == R {
		goto a
	}
	z = 0
	l = Fn10106(m, z, 4)
	a = m.M
	k = base.F64_convert_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = k
	O = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	Fn10112(m, e, z, c)
	a = m.M
	f = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	n = g + e
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(o) <= uint32(f) {
		q = g
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(p) <= uint32(f) {
		q = g
		goto b
	}
	if uint32(o) < uint32(p) {
		goto e
	}
	A = p
f:
	B = (A - f) << 3
	if B == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	base.MemoryFill(m, g+U+8, int32(0), B)
g:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	q = V
b:
	*(*int32)(unsafe.Add(a, uint32(q+e))) = f
	if -1 < l {
		E = l
		goto h
	}
	if base.F64_lt(k, float64(0)) != 0 {
		goto i
	}
	C = 2147483647
j:
	if base.F64_ne(k, k) != 0 {
		goto k
	}
	D = C
l:
	E = D
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r == 0 {
		goto m
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	s = i + r
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(t) <= uint32(h) {
		v = i
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(u) <= uint32(h) {
		v = i
		goto c
	}
	if uint32(t) < uint32(u) {
		goto n
	}
	F = u
o:
	G = (F - h) << 3
	if G == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+4))
	H = 0
	base.MemoryFill(m, i+W+H, H, G)
p:
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	v = X
c:
	*(*int32)(unsafe.Add(a, uint32(v+r))) = h
m:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	if b == 0 {
		goto a
	}
	Y = 0
	I = *(*int32)(unsafe.Add(a, _consts[63]))
	if I == Y {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j = base.I32_wrap_i64(ao)
	if uint32(b) < uint32(I) {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, _consts[64]))
	J = int32(uint32(b) >> 5)
	K = Z + J&134217472 + J&224
	ap = *(*int64)(unsafe.Add(a, uint32(K)))
	aq = *(*int64)(unsafe.Add(a, uint32(K)+16))
	if ap&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aq^-1) == 0 {
		goto r
	}
q:
	aa = *(*int32)(unsafe.Add(a, _consts[65]))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(b)>>9)))) = uint8(ab)
r:
	if j < 1 {
		goto a
	}
	if uint32(j+-196) < 52 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[25]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(b)>>4)))))
	if L == j&255 {
		goto a
	}
	if L == 246 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[66]))
	w = int32(uint32(b) >> 13)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+w))))
	switch ae + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
a:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = c + 32
	return
e:
	A = o
	goto f
i:
	C = -2147483648
	goto j
k:
	D = 0
	goto l
n:
	F = t
	goto o
d:
	al = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(b)>>4)))) = uint8(j)
	goto a
t:
	if b&8191 != 0 {
		goto a
	}
	goto d
s:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[67]))
	x = ag + w*12
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if ah&8 == af {
		N = w
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)+8))
	N = ai
u:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	ak = base.I32_rem_u_s(b-N<<13, aj)
	if ak == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn8984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, aP, b, V, d, e, f, g, h, i, w, W, H, X, aQ, aR int32
	var aS, aT, I, Y, aU, aV, Z, J, A, aa, ab, aW, c, B, ac, aX int32
	var aY, ad, K, l, L, aZ, a0, N, a1, a2, a3, ae, a4, a5, af, a6 int32
	var a7, O, ag, p, q, n, r, s, t, u, P, ah, a8, a9, ba, bb int32
	var ai, bc, bd, aj, ak, be, bf, al, Q, R, C, am, bg, bh, an, bi int32
	var ao, bj, ap, aq, bk, bl, bm, bn, bo, bp, bq, br, ar, as, S, at int32
	var au, bs, T, bt, bu, bv, bw, bx, by, bz, bA int32
	var j, bB, bC, bD, bE, av, aw, bF, D, ax, bG, ay, az, aA, E, aB float64
	var o, aC, aD, bH float64
	var k, bI, bJ, aE, aF, aG, bK, bL, bM, bN, bO, bP, F, bQ, bR, bS int64
	var bT, aH, bU, bV, aI, bW, bX, bY, bZ, b0, x, y, aJ, aK, aL, aM int64
	var U, b1, b2, b3, b4, b5, z, aN, b6, b7, aO, b8, b9, ca, cb, G int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu int64
	_, _, _, _, _ = bd, bf, bg, bl, bn
	v = 0
	aP = m.G0
	b = aP - 576
	m.G0 = b
	V = -1
	j = float64(0)
	d = v
	e = v
	f = v
	g = v
	h = v
	i = v
	w = v
	W = v
s:
	if V != 1 {
		goto t
	}
	ag = 1
	aB = j
	p = d
	q = e
	n = f
	r = g
	s = h
	t = i
	u = w
u:
	P = ag
	o = aB
	ah = W
i:
	switch P {
	case 0:
		goto v
	default:
	}
	if ah != 0 {
		goto w
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cb
	*(*int64)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	ce = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cj
	Fn9933(m, b+296, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = bm + -1
	ck = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cl
	P = 0
	o = base.F64_add(o, float64(1))
	goto i
b:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	m.G0 = b + 576
	return
j:
	goto x
a:
	br = int32(m.ExcTag)
	cs = int64(m.ExcVals[0])
	m.ExcPending = 0
	if br == 0 {
		goto y
	}
	m.ExcPending = 1
z:
	return
c:
	O = l + K
	ag = 0
	aB = E
	p = b + 432
	q = b + 400
	n = b + 320
	r = O + 4
	s = O + 8
	t = O
	u = l
	goto u
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	if 1 < uint64(U+-1) {
		goto A
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+424))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto k
	}
	E = float64(1)
	goto c
f:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	goto d
e:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	E = float64(0)
	goto c
l:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	goto e
t:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H&-129 == 67 {
		goto m
	}
	if H < 6 {
		goto m
	}
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = 0
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bB) == X) == X {
		goto B
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	Fn10017(m, 42, 60712)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
B:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aR == 6 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bJ
	Fn8980(m, b+472, b+240)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	Fn10017(m, 42, 60752)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
C:
	bC = *(*float64)(unsafe.Add(a, uint32(l3)))
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	if I&-129 == 67 {
		goto n
	}
	if I < 6 {
		goto n
	}
	Y = 0
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bD) == Y) == Y {
		goto D
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	Fn10017(m, 42, 60800)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
D:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	aG = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	Fn9303(m, b+520, b+224, b+208, 1083501751)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	Z = b + 488
	J = b + 192
	A = b + 176
	aa = 1
	ab = 0
	aW = m.G0
	c = aW - 128
	m.G0 = c
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = F
	B = Fn10106(m, ab, 6)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bR
	Fn10112(m, B, ab, c+64)
	a = m.M
	bS = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bT
	Fn10112(m, B, aa, c+48)
	a = m.M
	aH = 2
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = aH
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aH
	Fn10112(m, B, 2, c+32)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if ac != 54 {
		goto E
	}
	bE = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.I32_trunc_sat_f64_u(bE) == 89768 {
		goto F
	}
	av = float64(0)
G:
	aX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aX == 6 {
		goto H
	}
	aw = float64(0)
I:
	D = aw
J:
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto o
	}
	ad = base.I32_trunc_sat_f64_s(D)
K:
	if ad&1 != 0 {
		goto L
	}
	ax = base.F64_convert_i32_s(aa)
M:
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = ax
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aI
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aI
	bW = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c))) = bW
	Fn10112(m, B, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(B)
	m.G0 = c + 128
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 72
	bG = *(*float64)(unsafe.Add(a, uint32(b)+488))
	K = base.I32_trunc_sat_f64_u(bG)
	*(*float64)(unsafe.Add(a, uint32(b)+456)) = base.F64_convert_i32_u(K)
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	L = l + base.I32_trunc_sat_f64_u(bC)
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if aZ != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
	bX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bY
	Fn9207(m, b+360, b+160)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b0
	N = l + K
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(a1) < 3 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(a2) <= 2 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	x = *(*int64)(unsafe.Add(a, uint32(l+a3)+16))
	if x == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(x) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	goto d
E:
	bU = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bV
	Fn9024(m, c+80, ac, c+16)
	a = m.M
	bF = *(*float64)(unsafe.Add(a, uint32(c)+80))
	D = bF
	goto J
F:
	av = float64(1)
	goto G
H:
	aw = av
	goto I
o:
	aY = Fn10005(m, D)
	a = m.M
	ad = aY
	goto K
L:
	ax = float64(4)
	goto M
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if a4 == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	y = *(*int64)(unsafe.Add(a, uint32(l+a5)))
	if y == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(y) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	goto e
O:
	if x&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
		ae = b + 344
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto d
P:
	if y&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
		af = b + 328
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
	Fn10017(m, 42, 63336)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
A:
	aA = float64(1)
	if U == 0 {
		E = aA
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b3
	a6 = Fn10003(m, b+144)
	a = m.M
	if a6 == 0 {
		E = aA
		goto c
	}
	goto k
v:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	Fn9207(m, b+408, b+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(a9) < 3 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(ba) <= 2 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	z = *(*int64)(unsafe.Add(a, uint32(u+bb)+16))
	if z != 0 {
		goto Q
	}
p:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
g:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b7
	aO = *(*int64)(unsafe.Add(a, uint32(p)))
	if 1 < uint64(aO+-1) {
		goto R
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+424))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto h
	}
	goto j
Q:
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(n))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
		goto g
	}
	if z&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
		ai = b + 312
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto g
h:
	bd = 0
	aj = *(*int32)(unsafe.Add(a, _consts[28]))
	ak = aj + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = ak
	be = *(*int32)(unsafe.Add(a, _consts[29]))
	if aj < be {
		ao = ak
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	bf = 0
	al = *(*int32)(unsafe.Add(a, _consts[28]))
	Q = *(*int32)(unsafe.Add(a, _consts[29]))
	if al <= Q {
		am = Q
		goto S
	}
	R = Q
T:
	if R != 0 {
		goto U
	}
	C = 8
V:
	if C < al {
		R = C
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = C
	am = C
S:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[30]))
	an = Fn8674(m, bh, am*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[30])) = an
	if an != 0 {
		goto W
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if aO == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
	bc = Fn10003(m, b)
	a = m.M
	if bc != 0 {
		goto j
	}
	goto h
q:
	bj = *(*int32)(unsafe.Add(a, _consts[30]))
	ap = bj + ao*164 + -164
	aq = b + 260
	if aq == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	P = 1
	ah = 0
	goto i
W:
	bi = *(*int32)(unsafe.Add(a, _consts[28]))
	ao = bi
	goto q
U:
	C = R << 1
	goto V
X:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = bo + -1
	cm = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cn
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	co = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	Fn8983(m, b+264, b+128)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	cq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	Fn10015(m, b+112)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
y:
	ar = int32(cs)
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	S = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = b + 260
	au = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if au == 0 {
		goto r
	}
	if at == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if bs == at {
		goto Y
	}
	T = 0
Z:
	if T != 0 {
		bt = *(*int32)(unsafe.Add(a, uint32(b)+572))
		bu = *(*int32)(unsafe.Add(a, uint32(b)+568))
		bv = *(*int32)(unsafe.Add(a, uint32(b)+564))
		bw = *(*int32)(unsafe.Add(a, uint32(b)+560))
		bx = *(*int32)(unsafe.Add(a, uint32(b)+556))
		by = *(*int32)(unsafe.Add(a, uint32(b)+552))
		bz = *(*int32)(unsafe.Add(a, uint32(b)+548))
		bH = *(*float64)(unsafe.Add(a, uint32(b)+536))
		V = T
		j = bH
		d = bz
		e = by
		f = bx
		g = bw
		h = bv
		i = bu
		w = bt
		W = as
		goto s
	}
	Fn66(m, S, as)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	T = au
	goto Z
}
func Fn9191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, ao, U, i, bd, be, bf, bg, ap, aq, bh, bi, ar, V, as, bj int64
	var bk, bl, bm, at, bn, bo, bp, bq, br, W, l, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, f, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, X, bT, n, bU, bV, bW, bX, au, bY int64
	var bZ, b0, av, b1, b2, b3, aw, b4, b5, b6, b7, b8, b9, ca, cb, ax int64
	var cc, cd, ay, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, b, cn, Y, co, cp, cq, cr, o, x, cs, y, az, aA, ct, Z int32
	var aB, aC, cu, aD, E, cv, F, G, aE, z, aF, aG, A, aa, cw, ab int32
	var ac, cx, aH, aI, aJ, q, cy, cz, cA, aK, cB, cC, cD, cE, aL, aM int32
	var cF, aN, H, aO, aP, cG, aQ, I, cH, J, K, aR, B, aS, aT, C int32
	var ad, cI, ae, af, cJ, aU, aV, cK, cL, cM, ag, cN, cO, cP, aW, ah int32
	var r, aX, D, cQ, aY, aZ, L, cR, cS, cT, a0, s, cU, cV, cW, a1 int32
	var cX, cY, cZ, ai, c0, c1, aj, c2, c3 int32
	var c4, N, t, c5, c6, u, ak, a2, a3, al, O, P, a4, v, c7, a5 float64
	var d, c8, p, c9, Q, da, R, j, am, db, a6, dc, S, dd, T, k float64
	var de, g, a7, a8, a9, df, an, c, dg, ba, bb, bc, e, w float64
	_ = cQ
	h = 0
	cm = m.G0
	b = cm - 672
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn != 0 {
		goto K
	}
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l3))) = ao
K:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		goto o
	}
	if U != 7 {
		goto L
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(c4) == 0 {
		goto o
	}
L:
	Y = base.I32_wrap_i64(U)
	if uint32(Y+-1) < 2 {
		goto p
	}
	if Y == 195 {
		goto p
	}
	if Y != 67 {
		goto M
	}
p:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	Fn8968(m, b+560, b+528, b+512, b+496)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
N:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	Fn9188(m, b+656, b+480)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	N = float64(-1)
	t = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(t, float64(0)) != 0 {
		w = N
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cq != 1 {
		goto O
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	u = c5
P:
	ak = float64(0)
	if base.F64_gt(u, ak)|base.F64_lt(u, ak) != 1 {
		O = ak
		goto q
	}
	if base.F64_eq(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		al = u
		goto Q
	}
	a2 = float64(0)
	a3 = base.F64_trunc(u)
	if base.F64_eq(a3, a2) != 0 {
		O = a2
		goto q
	}
	al = a3
Q:
	if base.F64_eq(al, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		w = N
		goto f
	}
	O = al
q:
	if base.F64_eq(O, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto R
	}
	P = O
S:
	if base.F64_lt(P, float64(0)) == 0 {
		v = P
		goto r
	}
	a4 = base.F64_add(t, P)
	if base.F64_lt(a4, float64(0)) == 0 {
		v = a4
		goto r
	}
	v = float64(0)
r:
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+632)))
	if ar == 72 {
		goto T
	}
	if base.F64_lt(v, t) == 0 {
		w = N
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	x = o + base.I32_trunc_sat_f64_u(c7)
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	y = base.I32_wrap_i64(ar)
	az = 67
	aA = base.I32_wrap_i64(V)
	d = v
U:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = d
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = as
	bj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	Fn9189(m, b+656, b+448, b+432)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(c8, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = d
	if 80 < y {
		goto V
	}
	if y == az {
		goto s
	}
	if base.B2i32(y == 72) == 0 {
		goto t
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	q = base.I32_trunc_sat_f64_u(d)
W:
	if 2147483646 < uint32(q) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(q)) != 0 {
		goto v
	}
	am = float64(0)
	W = 0
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(cy) <= uint32(q) {
		f = W
		g = am
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(cz) <= uint32(q) {
		f = W
		g = am
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = *(*int64)(unsafe.Add(a, uint32(o+cA+q<<3)))
	if l == 0 {
		f = W
		g = am
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto X
	}
	f = 1
	g = base.F64_reinterpret_i64(l)
d:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	if f != 1 {
		goto Y
	}
	a7 = g
Z:
	if V != 1 {
		goto e
	}
	if base.F64_eq(a7, a5) != 0 {
		e = d
		goto c
	}
e:
	a9 = base.F64_add(d, float64(1))
	if base.F64_lt(a9, t) != 0 {
		d = a9
		goto U
	}
aa:
	w = float64(-1)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 672
	return
c:
	w = e
	goto f
T:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 72
	df = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aW = base.I32_trunc_sat_f64_u(df)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aW)
	if base.F64_lt(v, t) == 0 {
		w = N
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	r = ah + aW
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = base.I32_trunc_sat_f64_u(an)
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = base.I32_wrap_i64(X)
	cQ = base.B2i32(D&-129 == 67)
	c = v
ab:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto w
	}
	L = base.I32_trunc_sat_f64_s(c)
ac:
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cR) <= uint32(L) {
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(cS) <= uint32(L) {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bT = *(*int64)(unsafe.Add(a, uint32(ah+cT+L<<3)))
	if bT == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto x
	}
	s = base.I32_trunc_sat_f64_u(c)
ad:
	if 2147483646 < uint32(s) {
		goto y
	}
	if base.F64_ne(c, base.F64_convert_i32_u(s)) != 0 {
		goto y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cU) <= uint32(s) {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(cV) <= uint32(s) {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = *(*int64)(unsafe.Add(a, uint32(ah+cW+s<<3)))
	if n == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(n) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n
k:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cd
af:
	bb = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if ay != 1 {
		goto ag
	}
	if X != 1 {
		goto a
	}
	if base.F64_ne(bb, an) != 0 {
		goto a
	}
	e = c
	goto c
o:
	Fn10017(m, 42, 4816)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	goto N
b:
	return
O:
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	Fn9062(m, b+656, b+464)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	u = c6
	goto P
R:
	P = float64(0)
	goto S
ah:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bS
	cO = Fn10130(m, b+240, b+224)
	a = m.M
	if cO != 0 {
		e = d
		goto c
	}
	goto e
z:
	if base.I32_trunc_sat_f64_u(a8) != base.I32_trunc_sat_f64_u(a5) {
		goto e
	}
	e = d
	goto c
A:
	if base.B2i32(V&4294967295 == 0) == 0 {
		goto e
	}
	a8 = float64(0)
	goto z
Y:
	ag = base.I32_wrap_i64(f)
	if ag&-129 != 67 {
		goto ai
	}
	if aA&-129 == az {
		goto ah
	}
ai:
	if ag != aA {
		goto e
	}
	if ag != 4 {
		a8 = g
		goto z
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	cN = Fn10146(m, b+272, b+256)
	a = m.M
	if cN == 0 {
		e = d
		goto c
	}
	goto e
l:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	de = *(*float64)(unsafe.Add(a, uint32(b)+656))
	f = bK
	g = de
	goto d
t:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bJ
	Fn9290(m, b+656, b+304, b+288)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	goto l
aj:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto B
	}
	H = base.I32_trunc_sat_f64_u(d)
ak:
	if base.F64_ne(d, base.F64_convert_i32_u(H)) != 0 {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if aO != -1 {
		aV = aO
		goto al
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	aP = b + 416
	S = float64(0)
	cG = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	dd = *(*float64)(unsafe.Add(a, uint32(aP)))
	I = aQ + base.I32_trunc_sat_f64_u(dd)
	cH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	K = *(*int32)(unsafe.Add(a, uint32(aQ+(cH-J)+-4)))
	if K < cG {
		k = S
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if -1 < aR {
		af = aR
		goto C
	}
	bF = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	B = base.I32_wrap_i64(bF)
	if 83 <= B {
		goto am
	}
	C = 1
m:
	ad = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if -1 < ad {
		goto an
	}
	if K < J {
		k = S
		goto g
	}
	T = base.F64_floor(base.F64_div(base.F64_convert_i32_s(K-J), base.F64_convert_i32_u(C)))
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto D
	}
	ae = base.I32_trunc_sat_f64_s(T)
ao:
	if ae < 0 {
		k = S
		goto g
	}
	af = ae
C:
	k = base.F64_convert_i32_u(af)
g:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto E
	}
	aU = base.I32_trunc_sat_f64_s(k)
ap:
	aV = aU
al:
	if uint32(aV) <= uint32(H) {
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(o+cK+H)+4)))
	a7 = base.F64_convert_i32_u(cL)
	goto Z
F:
	if (base.F64_lt(p, float64(0))|base.F64_ge(p, base.F64_convert_i32_s(aI))^-1)&base.F64_eq(base.F64_trunc(a6), p) != 0 {
		goto aq
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	Fn9290(m, b+640, b+368, b+352)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	dc = *(*float64)(unsafe.Add(a, uint32(b)+640))
	f = bC
	g = dc
	goto d
G:
	db = *(*float64)(unsafe.Add(a, uint32(b)+656))
	a6 = db
	goto F
ar:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	Fn9062(m, b+656, b+384)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	goto G
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto as
	}
	aJ = 0
at:
	q = aJ
	goto W
s:
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+632)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	p = *(*float64)(unsafe.Add(a, uint32(b)+576))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	Z = base.I32_trunc_sat_f64_u(c9)
	aB = *(*int32)(unsafe.Add(a, uint32(o+Z)))
	if aB != -1 {
		aI = aB
		goto au
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	aC = b + 400
	Q = float64(0)
	cu = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	da = *(*float64)(unsafe.Add(a, uint32(aC)))
	E = aD + base.I32_trunc_sat_f64_u(da)
	cv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	G = *(*int32)(unsafe.Add(a, uint32(aD+(cv-F)+-4)))
	if G < cu {
		j = Q
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if -1 < aE {
		ac = aE
		goto H
	}
	bp = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	z = base.I32_wrap_i64(bp)
	if 83 <= z {
		goto av
	}
	A = 1
n:
	aa = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if -1 < aa {
		goto aw
	}
	if G < F {
		j = Q
		goto h
	}
	R = base.F64_floor(base.F64_div(base.F64_convert_i32_s(G-F), base.F64_convert_i32_u(A)))
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto I
	}
	ab = base.I32_trunc_sat_f64_s(R)
ax:
	if ab < 0 {
		j = Q
		goto h
	}
	ac = ab
H:
	j = base.F64_convert_i32_u(ac)
h:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aH = base.I32_trunc_sat_f64_s(j)
ay:
	aI = aH
au:
	if at == 1 {
		a6 = p
		goto F
	}
	if base.I32_wrap_i64(at) != 1 {
		goto ar
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = br
	goto G
V:
	if y == 81 {
		goto aj
	}
	if base.B2i32(y == 195) == 0 {
		goto t
	}
	goto s
av:
	if !(85 <= uint32(z)) {
		A = 2
		goto n
	}
	if !(87 <= uint32(z)) {
		A = 4
		goto n
	}
	if z == 90 {
		goto az
	}
	aF = 8
aA:
	if z == 89 {
		goto aB
	}
	aG = aF
aC:
	A = aG
	goto n
az:
	aF = 4
	goto aA
aB:
	aG = 2
	goto aC
I:
	cw = Fn10005(m, R)
	a = m.M
	ab = cw
	goto ax
aw:
	if aa*A+F <= G {
		ac = aa
		goto H
	}
	j = Q
	goto h
J:
	cx = Fn10005(m, j)
	a = m.M
	aH = cx
	goto ay
as:
	aJ = -1
	goto at
v:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bv
	Fn9290(m, b+656, b+336, b+320)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	goto l
X:
	if l&4398046511104 != 0 {
		aK = b + 656
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto l
	}
	f = int64(uint64(l)>>43) & 255
	g = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto d
aq:
	if bm == 195 {
		cE = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(base.F64_add(p, base.F64_convert_i32_u(Z))))+4)))
		f = 195
		g = base.F64_convert_i32_u(cE<<3 + 704)
		goto d
	}
	aL = Fn10049(m, cs, 67)
	a = m.M
	aM = o + aL
	*(*int32)(unsafe.Add(a, uint32(aM))) = 1
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(p, p), base.F64_convert_i32_u(Z))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(aM)+4)) = uint16(cF)
	f = 67
	g = base.F64_convert_i32_u(aL)
	goto d
B:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aD
	}
	aN = 0
aE:
	H = aN
	goto ak
aD:
	aN = -1
	goto aE
am:
	if !(85 <= uint32(B)) {
		C = 2
		goto m
	}
	if !(87 <= uint32(B)) {
		C = 4
		goto m
	}
	if B == 90 {
		goto aF
	}
	aS = 8
aG:
	if B == 89 {
		goto aH
	}
	aT = aS
aI:
	C = aT
	goto m
aF:
	aS = 4
	goto aG
aH:
	aT = 2
	goto aI
D:
	cI = Fn10005(m, T)
	a = m.M
	ae = cI
	goto ao
an:
	if ad*C+J <= K {
		af = ad
		goto C
	}
	k = S
	goto g
E:
	cJ = Fn10005(m, k)
	a = m.M
	aU = cJ
	goto ap
w:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aJ
	}
	aY = 2147483647
aK:
	if base.F64_ne(c, c) != 0 {
		goto aL
	}
	aZ = aY
aM:
	L = aZ
	goto ac
aJ:
	aY = -2147483648
	goto aK
aL:
	aZ = 0
	goto aM
a:
	bc = base.F64_add(c, float64(1))
	if base.F64_lt(bc, t) != 0 {
		c = bc
		goto ab
	}
	goto aa
j:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ax
	goto k
i:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = c
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = au
	bY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b0
	Fn9189(m, b+656, b+112, b+96)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(dg, float64(0)) != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = c
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	Fn9290(m, b+544, b+80, b+64)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto b
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if aw != 1 {
		goto aN
	}
	if X != 1 {
		goto a
	}
	if base.F64_ne(ba, an) != 0 {
		goto a
	}
	e = c
	goto c
x:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aO
	}
	a0 = 0
aP:
	s = a0
	goto ad
aO:
	a0 = -1
	goto aP
y:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bX
	Fn9290(m, b+576, b+208, b+192)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	goto af
ae:
	if n&4398046511104 != 0 {
		a1 = b + 656
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto k
aN:
	ai = base.I32_wrap_i64(aw)
	if ai&-129 != 67 {
		goto aQ
	}
	if D&-129 == 67 {
		goto aR
	}
aQ:
	if ai != D {
		goto a
	}
	if ai != 4 {
		goto aS
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	c0 = Fn10146(m, b+48, b+32)
	a = m.M
	if c0 != 0 {
		goto a
	}
	e = c
	goto c
aR:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cb
	c1 = Fn10130(m, b+16, b)
	a = m.M
	if c1 != 0 {
		e = c
		goto c
	}
	goto a
aS:
	if base.I32_trunc_sat_f64_u(ba) != aX {
		goto a
	}
	e = c
	goto c
ag:
	aj = base.I32_wrap_i64(ay)
	if aj&-129 != 67 {
		goto aT
	}
	if D&-129 == 67 {
		goto aU
	}
aT:
	if aj != D {
		goto a
	}
	if aj != 4 {
		goto aV
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ch
	c2 = Fn10146(m, b+176, b+160)
	a = m.M
	if c2 != 0 {
		goto a
	}
	e = c
	goto c
aU:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cl
	c3 = Fn10130(m, b+144, b+128)
	a = m.M
	if c3 != 0 {
		e = c
		goto c
	}
	goto a
aV:
	if base.I32_trunc_sat_f64_u(bb) != aX {
		goto a
	}
	e = c
	goto c
}
func Fn9280(m *base.Module) int32 {
	a := m.M
	var gv, gw, b, k, c, h, gx, gy, gz, gA, gB, gC, gD, b0, b1, g int32
	var a7, b2, gE, b3, gF, gG, t, aI, b4, b5, a8, gH, b6, u, b7, b8 int32
	var gI, gJ, gK, b9, ca, cb, v, gL, a9, gM, gN, gO, w, aJ, cc, cd int32
	var ba, gP, ce, x, cf, cg, gQ, gR, gS, ch, ci, cj, y, z, gT, gU int32
	var gV, gW, gX, gY, gZ, ck, cl, bb, cm, g0, cn, g1, g2, g3, A, aK int32
	var co, cp, bc, g4, cq, B, cr, cs, g5, g6, g7, ct, cu, cv, C, g8 int32
	var g9, ha, hb, D, aL, cw, cx, bd, hc, cy, E, cz, cA, hd, he, hf int32
	var cB, cC, cD, F, hg, hh, hi, hj, G, hk, hl, hm, hn, ho, hp, hq int32
	var cE, cF, i, hr, hs, ht, hu, hv, hw, hx, hy, cG, aM, hz, hA, hB int32
	var H, l, cH, cI, be, hC, cJ, I, cK, cL, hD, hE, hF, cM, cN, cO int32
	var J, bf, hG, hH, cP, cQ, aN, hI, hJ, hK, K, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, cR, cS, hT, hU, aO, hV, hW, hX, hY, hZ, h0, h1, cT int32
	var aP, h2, cU, h3, h4, L, o, cV, cW, bg, h5, cX, N, cY, cZ, h6 int32
	var h7, h8, c0, c1, c2, O, bh, h9, ia, c3, c4, aQ, ib, ic, id, P int32
	var ie, ig, ih, ii, ij, ik, il, im, c5, c6, in, io, bi, ip, iq, c7 int32
	var ir, is, Q, R, c8, c9, bj, it, da, S, db, dc, iu, iv, iw, dd int32
	var de, df, T, dg, bk, ix, dh, aR, iy, iz, iA, p, iB, iC, iD, iE int32
	var iF, iG, iH, iI, di, dj, iJ, iK, dk, f, U, V, iL, iM, iN, iO int32
	var iP, iQ, iR, dl, W, bl, X, dm, dn, do, bm, iS, aS, iT, iU, dp int32
	var dq, dr, iV, bn, iW, ds, aT, iX, Y, iY, iZ, i0, i1, i2, i3, i4 int32
	var i5, dt, du, i6, i7, i8, dv, dw, dx, i9, ja, Z, aa, dy, dz, bo int32
	var jb, dA, ab, dB, dC, jc, jd, je, dD, dE, dF, ac, dG, bp, jf, dH int32
	var aU, jg, jh, ji, q, jj, jk, jl, jm, jn, jo, jp, jq, dI, dJ, jr int32
	var js, jt, ju, jv, jw, jx, dK, jy, jz, jA, jB, jC, jD, ad, aV, dL int32
	var dM, bq, jE, dN, ae, dO, dP, jF, jG, jH, dQ, dR, dS, af, jI, d int32
	var dT, jJ, ag, dU, br, jK, dV, ah, jL, jM, dW, dX, jN, jO, ai, jP int32
	var dY, dZ, d0, jQ, d1, d2, jR, aj, d3, bs, jS, d4, ak, jT, jU, d5 int32
	var d6, jV, jW, jX, d7, d8, d9, jY, ea, eb, jZ, al, ec, bt, j0, ed int32
	var am, j1, j2, ee, ef, j3, j4, j5, eg, eh, ei, j6, j7, ej, j8, bu int32
	var bv, ek, r, bw, el, j9, em, an, en, eo, ep, eq, er, es, et, ka int32
	var eu, ev, bx, ew, ex, ey, ez, eA, by, kb, aW, aX, eB, aY, s, eC int32
	var bz, bA, eD, eE, eF, kc, eG, eH, eI, eJ, eK, eL, eM, eN, ao, eO int32
	var bB, bC, kd, ke, aZ, bD, kf, eP, a0, bE, bF, eQ, eR, eS, kg, kh int32
	var eT, eU, eV, eW, eX, ki, kj, eY, a1, eZ, e0, bG, a2, bH, kk, kl int32
	var km, e1, e2, e3, e4, kn, ko, e5, e6, bI, e7, e8, e9, kp, kq, kr int32
	var ap, aq, fa, fb, bJ, ks, fc, ar, fd, fe, kt, ku, kv, ff, fg, fh int32
	var as, fi, fj, kw, kx, ky, fk, kz, kA, kB, kC, kD, kE, kF, fl, fm int32
	var n, bK, kG, kH, bL, a3, kI, kJ, kK, kL, kM, kN, kO, fn, bM, fo int32
	var at, j, kP, kQ, bN, kR, kS, kT, a4, a5, kU, fp, fq, fr, fs, kV int32
	var kW, bO, kX, ft, fu, kY, kZ, k0, fv, fw, fx, k1, fy, fz, k2, k3 int32
	var e, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, au, lf int32
	var fA, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, fB, ls, fC int64
	var lt, fD, lu, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var lv, lw, lx, ly, av, bP, f2, f3, lz, aw, bQ, f4, f5, lA, lB, lC float64
	var lD, ax, bR, f6, f7, lE, ay, bS, f8, f9, lF, lG, lH, lI, lJ, lK float64
	var lL, az, bT, ga, gb, lM, lN, lO, lP, lQ, lR, lS, lT, aA, bU, gc float64
	var gd, lU, lV, lW, lX, lY, aB, bV, ge, gf, lZ, l0, l1, l2, l3, a6 float64
	var l4, l5, l6, l7, l8, l9, ma, mb, aC, bW, gg, gh, mc, md, me, mf float64
	var mg, mh, aD, bX, gi, gj, aE, gk, gl, mi, aF, gm, gn, mj, aG, gp float64
	var gq, mk, ml, mm, mn, bY, gr, gs, mo, mp, mq, aH, bZ, gt, gu, mr float64
	var ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gv, gy, gB, gE, gI, gJ, gL, gQ, gR, gU, gX, g0, g5, g6, g8, hd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = he, hl, ho, hr, ht, hw, hz, hD, hE, hH, hK, hN, hQ, hW, hZ, h3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h6, h7, ia, id, ih, ik, io, iu, iv, iA, iD, iG, iM, iP, iS, iU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iX, i0, i3, jc, jd, ji, jl, jo, jF, jG, jI, jN, jO, jQ, jV, jW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jY, j3, j4, j6, j8, kb, kg, ki, kk, kn, kt, ku, kA, kD, kJ, kM
	_, _ = kP, kT
	gv = 0
	gw = m.G0
	b = gw - 432
	m.G0 = b
	fA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fA
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	c = *(*int32)(unsafe.Add(a, _consts[72]))
	h = *(*int32)(unsafe.Add(a, _consts[73]))
	if h <= c {
		g = -1
		goto al
	}
	gx = *(*int32)(unsafe.Add(a, _consts[73]))
	if gx <= c {
		b0 = -1
		goto g
	}
	lv = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(lv, float64(0)) != 0 {
		goto am
	}
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[1]))
	lw = *(*float64)(unsafe.Add(a, _consts[75]))
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(gz+base.I32_trunc_sat_f64_u(lw)+c<<1)+4)))
	b1 = gA
an:
	g = b1
al:
	a7 = k & 144
	b2 = k << 2 & 16
	if 90 < g {
		goto ao
	}
	switch g + -36 {
	case 0:
		goto ap
	case 1, 2, 3, 5, 8, 9:
		goto e
	case 4:
		goto aq
	case 6, 7:
		goto h
	case 10:
		goto ar
	default:
	}
	if g == 63 {
		goto h
	}
e:
	if a7 == 0 {
		goto i
	}
	if g&-33 == 93 {
		goto as
	}
i:
	fk = *(*int32)(unsafe.Add(a, _consts[73]))
	if fk <= c {
		n = -1
		goto at
	}
	kz = *(*int32)(unsafe.Add(a, _consts[73]))
	if kz <= c {
		fl = -1
		goto j
	}
	mt = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(mt, float64(0)) != 0 {
		goto au
	}
	kA = 0
	kB = *(*int32)(unsafe.Add(a, _consts[1]))
	mu = *(*float64)(unsafe.Add(a, _consts[75]))
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(kB+base.I32_trunc_sat_f64_u(mu)+c<<1)+4)))
	fm = kC
av:
	n = fm
at:
	bK = 1
	*(*int32)(unsafe.Add(a, _consts[76])) = bK
	if n&-1024 != 55296 {
		at = bK
		j = n
		goto d
	}
	kG = 0
	kH = *(*int32)(unsafe.Add(a, _consts[71]))
	if kH&144 == kG {
		at = bK
		j = n
		goto d
	}
	bL = 1
	a3 = c + bL
	if fk <= a3 {
		at = bL
		j = n
		goto d
	}
	kI = *(*int32)(unsafe.Add(a, _consts[73]))
	if kI <= a3 {
		fn = -1
		goto k
	}
	mw = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(mw, float64(0)) != 0 {
		goto aw
	}
	kJ = 0
	kK = *(*int32)(unsafe.Add(a, _consts[1]))
	mx = *(*float64)(unsafe.Add(a, _consts[75]))
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(kK+base.I32_trunc_sat_f64_u(mx)+a3<<1)+4)))
	bM = kL
ax:
	if bM&-1024 != 56320 {
		at = bL
		j = n
		goto d
	}
	fo = 2
	*(*int32)(unsafe.Add(a, _consts[76])) = fo
	at = fo
	j = n<<10 + bM + -56613888
d:
	kP = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = at + c
	kQ = m.G0
	bN = kQ - 16
	m.G0 = bN
	kR = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if kR&2 != 0 {
		goto ay
	}
	kS = *(*int32)(unsafe.Add(a, _consts[1]))
	fx = kS
az:
	k1 = 0
	fy = Fn8843(m, 1, k1)
	a = m.M
	mC = *(*float64)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(fx+fy*24+base.I32_trunc_sat_f64_u(mC))+4)) = j
	fz = fy
aA:
	m.G0 = bN + 16
	k2 = Fn9278(m, fz)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	e = k2
b:
	m.G0 = b + 432
	return e
g:
	b1 = b0
	goto an
am:
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[1]))
	lx = *(*float64)(unsafe.Add(a, _consts[75]))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC+base.I32_trunc_sat_f64_u(lx)+c)+4)))
	b0 = gD
	goto g
c:
	f0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f0
	f1 = 4676369187977822208
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f0
	Fn9243(m, au, b+16)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fY
	fZ = 4676408770396422144
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fY
	Fn9243(m, g, b+160)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	fW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fW
	fX = 4676414267954561024
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fX
	*(*int64)(unsafe.Add(a, uint32(b))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fW
	Fn9243(m, g, b)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	fU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fU
	fV = 4676408770396422144
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fU
	Fn9243(m, g, b+192)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	fS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fS
	fT = 4676414267954561024
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fS
	Fn9243(m, g, b+176)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fQ
	fR = 4676359292373172224
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fQ
	Fn9243(m, q, b+144)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fO
	fP = 4676359292373172224
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fO
	Fn9243(m, aT, b+32)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	fM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fM
	fN = 4676380183094099968
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fM
	Fn9243(m, f, b+48)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	fK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fK
	fL = 4676373586024333312
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fK
	Fn9243(m, f, b+64)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fI
	fJ = 4676359292373172224
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fI
	Fn9243(m, p, b+96)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fG
	fH = 4676359292373172224
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fG
	Fn9243(m, o, b+128)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fE
	fF = 4676359292373172224
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fE
	Fn9243(m, l, b+80)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if g != 123 {
		goto e
	}
	if a7 != 0 {
		goto aC
	}
	Fn9279(m, b+416)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	ms = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ne(ms, float64(0)) != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = c
	goto i
ar:
	jA = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = c + 1
	if k&8 == jA {
		goto aG
	}
	jB = 3
	jC = 0
	jD = m.G0
	ad = jD - 16
	m.G0 = ad
	aV = *(*int32)(unsafe.Add(a, _consts[78]))
	dL = aV + 1
	dM = dL * 24
	bq = *(*int32)(unsafe.Add(a, _consts[79]))
	if bq < dM {
		goto aH
	}
	mh = *(*float64)(unsafe.Add(a, _consts[77]))
	gj = mh
aI:
	jG = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = dL
	jH = *(*int32)(unsafe.Add(a, _consts[1]))
	dQ = aV*24 + base.I32_trunc_sat_f64_u(gj)
	dR = 2147483647
	if uint32(dQ) < uint32(dR) {
		goto aJ
	}
	dS = dR
aK:
	af = jH + dS
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(af)+1)) = uint8(jC)
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(jB)
	m.G0 = ad + 16
	fj = aV
aL:
	kw = Fn9278(m, fj)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	e = kw
	goto b
aM:
	jt = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = c + 1
	if k&128 == jt {
		goto aN
	}
	ju = Fn9277(m)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	dK = ju
aO:
	jy = Fn9278(m, dK)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	e = jy
	goto b
aq:
	G = c + 1
	if h <= G {
		goto q
	}
	hk = *(*int32)(unsafe.Add(a, _consts[73]))
	if hk <= G {
		cE = -1
		goto r
	}
	lF = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(lF, float64(0)) != 0 {
		goto aP
	}
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[1]))
	lG = *(*float64)(unsafe.Add(a, _consts[75]))
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(hm+base.I32_trunc_sat_f64_u(lG)+G<<1)+4)))
	cF = hn
aQ:
	if cF != 63 {
		goto q
	}
	i = c + 2
	hr = base.B2i32(h <= i)
	if h <= i {
		goto s
	}
	hs = *(*int32)(unsafe.Add(a, _consts[73]))
	if hs <= i {
		cG = -1
		goto t
	}
	lI = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(lI, float64(0)) != 0 {
		goto aR
	}
	ht = 0
	hu = *(*int32)(unsafe.Add(a, _consts[1]))
	lJ = *(*float64)(unsafe.Add(a, _consts[75]))
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(hu+base.I32_trunc_sat_f64_u(lJ)+i<<1)+4)))
	aM = hv
aS:
	switch aM + -60 {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
	}
	if aM != 33 {
		goto s
	}
aU:
	hz = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = c + 3
	hA = 7
	hB = m.G0
	H = hB - 16
	m.G0 = H
	l = *(*int32)(unsafe.Add(a, _consts[78]))
	cH = l + 1
	cI = cH * 24
	be = *(*int32)(unsafe.Add(a, _consts[79]))
	if be < cI {
		goto aV
	}
	lL = *(*float64)(unsafe.Add(a, _consts[77]))
	gb = lL
aW:
	hE = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = cH
	hF = *(*int32)(unsafe.Add(a, _consts[1]))
	cM = l*24 + base.I32_trunc_sat_f64_u(gb)
	cN = 2147483647
	if uint32(cM) < uint32(cN) {
		goto aX
	}
	cO = cN
aY:
	J = hF + cO
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(base.B2i32(aM == 33))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(hA)
	m.G0 = H + 16
	bf = Fn8844(m)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	hH = 0
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	lM = *(*float64)(unsafe.Add(a, _consts[77]))
	cQ = base.I32_trunc_sat_f64_u(lM)
	aN = cP + l*24 + cQ
	hI = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if hI != -1 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bf
a0:
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = bf
	hK = 0
	K = *(*int32)(unsafe.Add(a, _consts[72]))
	hL = *(*int32)(unsafe.Add(a, _consts[73]))
	if hL <= K {
		goto p
	}
	hM = *(*int32)(unsafe.Add(a, _consts[73]))
	if hM <= K {
		cR = -1
		goto u
	}
	lN = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(lN, float64(0)) != 0 {
		goto a1
	}
	hN = 0
	hO = *(*int32)(unsafe.Add(a, _consts[1]))
	lO = *(*float64)(unsafe.Add(a, _consts[75]))
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(hO+base.I32_trunc_sat_f64_u(lO)+K<<1)+4)))
	cS = hP
a2:
	if cS != 41 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = K + 1
	if a7 != 0 {
		e = l
		goto b
	}
	hT = Fn9278(m, l)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	e = hT
	goto b
a3:
	z = c + 1
	if h <= z {
		bb = -1
		goto a4
	}
	gT = *(*int32)(unsafe.Add(a, _consts[73]))
	if gT <= z {
		ck = -1
		goto v
	}
	lA = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(lA, float64(0)) != 0 {
		goto a5
	}
	gU = 0
	gV = *(*int32)(unsafe.Add(a, _consts[1]))
	lB = *(*float64)(unsafe.Add(a, _consts[75]))
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(gV+base.I32_trunc_sat_f64_u(lB)+z<<1)+4)))
	cl = gW
a6:
	bb = cl
a4:
	cm = k << 3 & 16
	if bb == 66 {
		goto a7
	}
	if bb != 98 {
		goto a8
	}
	g0 = 0
	cn = 2
	*(*int32)(unsafe.Add(a, _consts[72])) = c + cn
	g1 = 4
	g2 = cm | cn
	g3 = m.G0
	A = g3 - 16
	m.G0 = A
	aK = *(*int32)(unsafe.Add(a, _consts[78]))
	co = aK + 1
	cp = co * 24
	bc = *(*int32)(unsafe.Add(a, _consts[79]))
	if bc < cp {
		goto a9
	}
	lD = *(*float64)(unsafe.Add(a, _consts[77]))
	f7 = lD
ba:
	g6 = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = co
	g7 = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = aK*24 + base.I32_trunc_sat_f64_u(f7)
	cu = 2147483647
	if uint32(ct) < uint32(cu) {
		goto bb
	}
	cv = cu
bc:
	C = g7 + cv
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(g2)
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(g1)
	m.G0 = A + 16
	e = aK
	goto b
ap:
	gL = 0
	a9 = 1
	*(*int32)(unsafe.Add(a, _consts[72])) = c + a9
	gM = 4
	gN = b2 | a9
	gO = m.G0
	w = gO - 16
	m.G0 = w
	aJ = *(*int32)(unsafe.Add(a, _consts[78]))
	cc = aJ + a9
	cd = cc * 24
	ba = *(*int32)(unsafe.Add(a, _consts[79]))
	if ba < cd {
		goto bd
	}
	lz = *(*float64)(unsafe.Add(a, _consts[77]))
	f5 = lz
be:
	gR = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = cc
	gS = *(*int32)(unsafe.Add(a, _consts[1]))
	ch = aJ*24 + base.I32_trunc_sat_f64_u(f5)
	ci = 2147483647
	if uint32(ch) < uint32(ci) {
		goto bf
	}
	cj = ci
bg:
	y = gS + cj
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(gN)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(gM)
	m.G0 = w + 16
	e = aJ
	goto b
ao:
	switch g + -91 {
	case 0:
		goto aM
	case 1:
		goto a3
	case 2:
		goto e
	case 3:
	default:
		goto aF
	}
	gE = 0
	b3 = 1
	*(*int32)(unsafe.Add(a, _consts[72])) = c + b3
	gF = 4
	gG = m.G0
	t = gG - 16
	m.G0 = t
	aI = *(*int32)(unsafe.Add(a, _consts[78]))
	b4 = aI + b3
	b5 = b4 * 24
	a8 = *(*int32)(unsafe.Add(a, _consts[79]))
	if a8 < b5 {
		goto bh
	}
	ly = *(*float64)(unsafe.Add(a, _consts[77]))
	f3 = ly
bi:
	gJ = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = b4
	gK = *(*int32)(unsafe.Add(a, _consts[1]))
	b9 = aI*24 + base.I32_trunc_sat_f64_u(f3)
	ca = 2147483647
	if uint32(b9) < uint32(ca) {
		goto bj
	}
	cb = ca
bk:
	v = gK + cb
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(gF)
	m.G0 = t + 16
	e = aI
	goto b
bh:
	if a8 != 0 {
		goto bl
	}
	av = float64(8192)
bm:
	if base.F64_gt(av, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(av, float64(2.147483648e+09)) == 0 {
		goto w
	}
	b6 = base.I32_trunc_sat_f64_s(av)
bn:
	u = b6
bo:
	if u < b5 {
		u = u << 1
		goto bo
	}
	Fn8829(m, t, u)
	a = m.M
	lg = *(*int64)(unsafe.Add(a, uint32(t)+8))
	bP = *(*float64)(unsafe.Add(a, uint32(t)))
	f2 = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(f2, float64(0)) != 0 {
		goto x
	}
	b7 = aI * 24
	if b7 == 0 {
		goto x
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, b8+base.I32_trunc_sat_f64_u(bP), b8+base.I32_trunc_sat_f64_u(f2), b7)
x:
	*(*int64)(unsafe.Add(a, _consts[80])) = lg
	gI = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = bP
	*(*int32)(unsafe.Add(a, _consts[79])) = u
	f3 = bP
	goto bi
w:
	gH = Fn10005(m, av)
	a = m.M
	b6 = gH
	goto bn
bl:
	av = base.F64_convert_i32_s(a8)
	goto bm
bj:
	cb = b9
	goto bk
bd:
	if ba != 0 {
		goto bp
	}
	aw = float64(8192)
bq:
	if base.F64_gt(aw, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(aw, float64(2.147483648e+09)) == 0 {
		goto y
	}
	ce = base.I32_trunc_sat_f64_s(aw)
br:
	x = ce
bs:
	if x < cd {
		x = x << 1
		goto bs
	}
	Fn8829(m, w, x)
	a = m.M
	lh = *(*int64)(unsafe.Add(a, uint32(w)+8))
	bQ = *(*float64)(unsafe.Add(a, uint32(w)))
	f4 = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(f4, float64(0)) != 0 {
		goto z
	}
	cf = aJ * 24
	if cf == 0 {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cg+base.I32_trunc_sat_f64_u(bQ), cg+base.I32_trunc_sat_f64_u(f4), cf)
z:
	*(*int64)(unsafe.Add(a, _consts[80])) = lh
	gQ = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = bQ
	*(*int32)(unsafe.Add(a, _consts[79])) = x
	f5 = bQ
	goto be
y:
	gP = Fn10005(m, aw)
	a = m.M
	ce = gP
	goto br
bp:
	aw = base.F64_convert_i32_s(ba)
	goto bq
bf:
	cj = ch
	goto bg
v:
	cl = ck
	goto a6
a5:
	gX = 0
	gY = *(*int32)(unsafe.Add(a, _consts[1]))
	lC = *(*float64)(unsafe.Add(a, _consts[75]))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY+base.I32_trunc_sat_f64_u(lC)+z)+4)))
	ck = gZ
	goto v
a8:
	*(*int32)(unsafe.Add(a, _consts[72])) = z
	hg = Fn9267(m)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	hi = Fn9278(m, hg)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	e = hi
	goto b
a7:
	g8 = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = c + 2
	g9 = 4
	ha = cm | 3
	hb = m.G0
	D = hb - 16
	m.G0 = D
	aL = *(*int32)(unsafe.Add(a, _consts[78]))
	cw = aL + 1
	cx = cw * 24
	bd = *(*int32)(unsafe.Add(a, _consts[79]))
	if bd < cx {
		goto bt
	}
	lE = *(*float64)(unsafe.Add(a, _consts[77]))
	f9 = lE
bu:
	he = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = cw
	hf = *(*int32)(unsafe.Add(a, _consts[1]))
	cB = aL*24 + base.I32_trunc_sat_f64_u(f9)
	cC = 2147483647
	if uint32(cB) < uint32(cC) {
		goto bv
	}
	cD = cC
bw:
	F = hf + cD
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(ha)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(g9)
	m.G0 = D + 16
	e = aL
	goto b
a9:
	if bc != 0 {
		goto bx
	}
	ax = float64(8192)
by:
	if base.F64_gt(ax, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(ax, float64(2.147483648e+09)) == 0 {
		goto A
	}
	cq = base.I32_trunc_sat_f64_s(ax)
bz:
	B = cq
bA:
	if B < cp {
		B = B << 1
		goto bA
	}
	Fn8829(m, A, B)
	a = m.M
	li = *(*int64)(unsafe.Add(a, uint32(A)+8))
	bR = *(*float64)(unsafe.Add(a, uint32(A)))
	f6 = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(f6, float64(0)) != 0 {
		goto B
	}
	cr = aK * 24
	if cr == 0 {
		goto B
	}
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cs+base.I32_trunc_sat_f64_u(bR), cs+base.I32_trunc_sat_f64_u(f6), cr)
B:
	*(*int64)(unsafe.Add(a, _consts[80])) = li
	g5 = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = bR
	*(*int32)(unsafe.Add(a, _consts[79])) = B
	f7 = bR
	goto ba
A:
	g4 = Fn10005(m, ax)
	a = m.M
	cq = g4
	goto bz
bx:
	ax = base.F64_convert_i32_s(bc)
	goto by
bb:
	cv = ct
	goto bc
bt:
	if bd != 0 {
		goto bB
	}
	ay = float64(8192)
bC:
	if base.F64_gt(ay, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(ay, float64(2.147483648e+09)) == 0 {
		goto C
	}
	cy = base.I32_trunc_sat_f64_s(ay)
bD:
	E = cy
bE:
	if E < cx {
		E = E << 1
		goto bE
	}
	Fn8829(m, D, E)
	a = m.M
	lj = *(*int64)(unsafe.Add(a, uint32(D)+8))
	bS = *(*float64)(unsafe.Add(a, uint32(D)))
	f8 = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(f8, float64(0)) != 0 {
		goto D
	}
	cz = aL * 24
	if cz == 0 {
		goto D
	}
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cA+base.I32_trunc_sat_f64_u(bS), cA+base.I32_trunc_sat_f64_u(f8), cz)
D:
	*(*int64)(unsafe.Add(a, _consts[80])) = lj
	hd = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = bS
	*(*int32)(unsafe.Add(a, _consts[79])) = E
	f9 = bS
	goto bu
C:
	hc = Fn10005(m, ay)
	a = m.M
	cy = hc
	goto bD
bB:
	ay = base.F64_convert_i32_s(bd)
	goto bC
bv:
	cD = cB
	goto bw
a:
	return 0
q:
	i8 = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = G
	dv = *(*int32)(unsafe.Add(a, _consts[81]))
	dw = 1
	*(*int32)(unsafe.Add(a, _consts[81])) = dv + dw
	dx = *(*int32)(unsafe.Add(a, _consts[1]))
	i9 = 6
	ja = m.G0
	Z = ja - 16
	m.G0 = Z
	aa = *(*int32)(unsafe.Add(a, _consts[78]))
	dy = aa + dw
	dz = dy * 24
	bo = *(*int32)(unsafe.Add(a, _consts[79]))
	if bo < dz {
		goto bF
	}
	mb = *(*float64)(unsafe.Add(a, _consts[77]))
	gh = mb
bG:
	jd = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = dy
	je = *(*int32)(unsafe.Add(a, _consts[1]))
	dD = aa*24 + base.I32_trunc_sat_f64_u(gh)
	dE = 2147483647
	if uint32(dD) < uint32(dE) {
		goto bH
	}
	dF = dE
bI:
	ac = je + dF
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+1)) = uint8(i8)
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(i9)
	m.G0 = Z + 16
	dG = dx + aa*24
	mc = *(*float64)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(dG+base.I32_trunc_sat_f64_u(mc))+4)) = dv
	bp = Fn8844(m)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	md = *(*float64)(unsafe.Add(a, _consts[77]))
	dH = base.I32_trunc_sat_f64_u(md)
	aU = dG + dH
	jg = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if jg != -1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bp
bK:
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = bp
	ji = 0
	q = *(*int32)(unsafe.Add(a, _consts[72]))
	jj = *(*int32)(unsafe.Add(a, _consts[73]))
	if jj <= q {
		goto l
	}
	jk = *(*int32)(unsafe.Add(a, _consts[73]))
	if jk <= q {
		dI = -1
		goto E
	}
	me = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(me, float64(0)) != 0 {
		goto bL
	}
	jl = 0
	jm = *(*int32)(unsafe.Add(a, _consts[1]))
	mf = *(*float64)(unsafe.Add(a, _consts[75]))
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(jm+base.I32_trunc_sat_f64_u(mf)+q<<1)+4)))
	dJ = jn
bM:
	if dJ != 41 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = q + 1
	jr = Fn9278(m, aa)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	e = jr
	goto b
r:
	cF = cE
	goto aQ
aP:
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[1]))
	lH = *(*float64)(unsafe.Add(a, _consts[75]))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp+base.I32_trunc_sat_f64_u(lH)+G)+4)))
	cE = hq
	goto r
s:
	if h <= i {
		au = i
		goto c
	}
	dk = 0
	f = i
	U = dk
	V = dk
	a6 = float64(0)
F:
	iL = *(*int32)(unsafe.Add(a, _consts[73]))
	if iL <= f {
		dl = -1
		goto G
	}
	l4 = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(l4, float64(0)) != 0 {
		goto bN
	}
	iM = 0
	iN = *(*int32)(unsafe.Add(a, _consts[1]))
	l5 = *(*float64)(unsafe.Add(a, _consts[75]))
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(iN+base.I32_trunc_sat_f64_u(l5)+f<<1)+4)))
	W = iO
bO:
	switch W + -105 {
	case 0:
		goto bP
	case 1, 2, 3:
		goto bQ
	case 4:
		goto bR
	default:
	}
	if W == 58 {
		goto bS
	}
	if W == 115 {
		goto bT
	}
bQ:
	if base.F64_ne(a6, float64(0)) != 0 {
		au = f
		goto c
	}
	if W != 45 {
		au = f
		goto c
	}
	bl = f + 1
	if bl < h {
		f = bl
		a6 = float64(1)
		goto F
	}
	au = bl
	goto c
aT:
	aO = c + 3
	if h <= aO {
		goto H
	}
	hV = *(*int32)(unsafe.Add(a, _consts[73]))
	if hV <= aO {
		cT = -1
		goto I
	}
	lQ = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(lQ, float64(0)) != 0 {
		goto bU
	}
	hW = 0
	hX = *(*int32)(unsafe.Add(a, _consts[1]))
	lR = *(*float64)(unsafe.Add(a, _consts[75]))
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(hX+base.I32_trunc_sat_f64_u(lR)+aO<<1)+4)))
	aP = hY
bV:
	if aP == 61 {
		goto bW
	}
	if aP != 33 {
		goto H
	}
bW:
	*(*int32)(unsafe.Add(a, _consts[72])) = c + 4
	h2 = 7
	if aP == 33 {
		goto bX
	}
	cU = 2
bY:
	h3 = 0
	h4 = m.G0
	L = h4 - 16
	m.G0 = L
	o = *(*int32)(unsafe.Add(a, _consts[78]))
	cV = o + 1
	cW = cV * 24
	bg = *(*int32)(unsafe.Add(a, _consts[79]))
	if bg < cW {
		goto bZ
	}
	lT = *(*float64)(unsafe.Add(a, _consts[77]))
	gd = lT
b0:
	h7 = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = cV
	h8 = *(*int32)(unsafe.Add(a, _consts[1]))
	c0 = o*24 + base.I32_trunc_sat_f64_u(gd)
	c1 = 2147483647
	if uint32(c0) < uint32(c1) {
		goto b1
	}
	c2 = c1
b2:
	O = h8 + c2
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+1)) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(h2)
	m.G0 = L + 16
	bh = Fn8844(m)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
	lU = *(*float64)(unsafe.Add(a, _consts[77]))
	c4 = base.I32_trunc_sat_f64_u(lU)
	aQ = c3 + o*24 + c4
	ib = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if ib != -1 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bh
b4:
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = bh
	id = 0
	P = *(*int32)(unsafe.Add(a, _consts[72]))
	ie = *(*int32)(unsafe.Add(a, _consts[73]))
	if ie <= P {
		goto o
	}
	ig = *(*int32)(unsafe.Add(a, _consts[73]))
	if ig <= P {
		c5 = -1
		goto J
	}
	lV = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(lV, float64(0)) != 0 {
		goto b5
	}
	ih = 0
	ii = *(*int32)(unsafe.Add(a, _consts[1]))
	lW = *(*float64)(unsafe.Add(a, _consts[75]))
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(ii+base.I32_trunc_sat_f64_u(lW)+P<<1)+4)))
	c6 = ij
b6:
	if c6 != 41 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = P + 1
	e = o
	goto b
t:
	aM = cG
	goto aS
aR:
	hw = 0
	hx = *(*int32)(unsafe.Add(a, _consts[1]))
	lK = *(*float64)(unsafe.Add(a, _consts[75]))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx+base.I32_trunc_sat_f64_u(lK)+i)+4)))
	cG = hy
	goto t
aV:
	if be != 0 {
		goto b7
	}
	az = float64(8192)
b8:
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto K
	}
	cJ = base.I32_trunc_sat_f64_s(az)
b9:
	I = cJ
ca:
	if I < cI {
		I = I << 1
		goto ca
	}
	Fn8829(m, H, I)
	a = m.M
	lk = *(*int64)(unsafe.Add(a, uint32(H)+8))
	bT = *(*float64)(unsafe.Add(a, uint32(H)))
	ga = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(ga, float64(0)) != 0 {
		goto L
	}
	cK = l * 24
	if cK == 0 {
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cL+base.I32_trunc_sat_f64_u(bT), cL+base.I32_trunc_sat_f64_u(ga), cK)
L:
	*(*int64)(unsafe.Add(a, _consts[80])) = lk
	hD = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = bT
	*(*int32)(unsafe.Add(a, _consts[79])) = I
	gb = bT
	goto aW
K:
	hC = Fn10005(m, az)
	a = m.M
	cJ = hC
	goto b9
b7:
	az = base.F64_convert_i32_s(be)
	goto b8
aX:
	cO = cM
	goto aY
aZ:
	hJ = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	*(*int32)(unsafe.Add(a, uint32(cP+hJ*24+cQ)+16)) = bf
	goto a0
u:
	cS = cR
	goto a2
a1:
	hQ = 0
	hR = *(*int32)(unsafe.Add(a, _consts[1]))
	lP = *(*float64)(unsafe.Add(a, _consts[75]))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hR+base.I32_trunc_sat_f64_u(lP)+K)+4)))
	cR = hS
	goto u
H:
	*(*int32)(unsafe.Add(a, _consts[72])) = i
	Fn9268(m, b+400)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	io = 0
	bi = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = bi + 1
	lm = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ln
	Fn9242(m, b+416, b+112, bi)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	ir = 6
	is = m.G0
	Q = is - 16
	m.G0 = Q
	R = *(*int32)(unsafe.Add(a, _consts[78]))
	c8 = R + 1
	c9 = c8 * 24
	bj = *(*int32)(unsafe.Add(a, _consts[79]))
	if bj < c9 {
		goto cb
	}
	lY = *(*float64)(unsafe.Add(a, _consts[77]))
	gf = lY
cc:
	iv = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = c8
	iw = *(*int32)(unsafe.Add(a, _consts[1]))
	dd = R*24 + base.I32_trunc_sat_f64_u(gf)
	de = 2147483647
	if uint32(dd) < uint32(de) {
		goto cd
	}
	df = de
ce:
	T = iw + df
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(T)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+1)) = uint8(iq)
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ir)
	m.G0 = Q + 16
	dg = c7 + R*24
	lZ = *(*float64)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(dg+base.I32_trunc_sat_f64_u(lZ))+4)) = bi
	bk = Fn8844(m)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	l0 = *(*float64)(unsafe.Add(a, _consts[77]))
	dh = base.I32_trunc_sat_f64_u(l0)
	aR = dg + dh
	iy = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if iy != -1 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bk
cg:
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = bk
	iA = 0
	p = *(*int32)(unsafe.Add(a, _consts[72]))
	iB = *(*int32)(unsafe.Add(a, _consts[73]))
	if iB <= p {
		goto n
	}
	iC = *(*int32)(unsafe.Add(a, _consts[73]))
	if iC <= p {
		di = -1
		goto M
	}
	l1 = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(l1, float64(0)) != 0 {
		goto ch
	}
	iD = 0
	iE = *(*int32)(unsafe.Add(a, _consts[1]))
	l2 = *(*float64)(unsafe.Add(a, _consts[75]))
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(iE+base.I32_trunc_sat_f64_u(l2)+p<<1)+4)))
	dj = iF
ci:
	if dj != 41 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = p + 1
	iJ = Fn9278(m, R)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	e = iJ
	goto b
I:
	aP = cT
	goto bV
bU:
	hZ = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[1]))
	lS = *(*float64)(unsafe.Add(a, _consts[75]))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(h0+base.I32_trunc_sat_f64_u(lS)+aO)+4)))
	cT = h1
	goto I
bX:
	cU = 3
	goto bY
bZ:
	if bg != 0 {
		goto cj
	}
	aA = float64(8192)
ck:
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto N
	}
	cX = base.I32_trunc_sat_f64_s(aA)
cl:
	N = cX
cm:
	if N < cW {
		N = N << 1
		goto cm
	}
	Fn8829(m, L, N)
	a = m.M
	ll = *(*int64)(unsafe.Add(a, uint32(L)+8))
	bU = *(*float64)(unsafe.Add(a, uint32(L)))
	gc = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(gc, float64(0)) != 0 {
		goto O
	}
	cY = o * 24
	if cY == 0 {
		goto O
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cZ+base.I32_trunc_sat_f64_u(bU), cZ+base.I32_trunc_sat_f64_u(gc), cY)
O:
	*(*int64)(unsafe.Add(a, _consts[80])) = ll
	h6 = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = bU
	*(*int32)(unsafe.Add(a, _consts[79])) = N
	gd = bU
	goto b0
N:
	h5 = Fn10005(m, aA)
	a = m.M
	cX = h5
	goto cl
cj:
	aA = base.F64_convert_i32_s(bg)
	goto ck
b1:
	c2 = c0
	goto b2
b3:
	ic = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	*(*int32)(unsafe.Add(a, uint32(c3+ic*24+c4)+16)) = bh
	goto b4
J:
	c6 = c5
	goto b6
b5:
	ik = 0
	il = *(*int32)(unsafe.Add(a, _consts[1]))
	lX = *(*float64)(unsafe.Add(a, _consts[75]))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(il+base.I32_trunc_sat_f64_u(lX)+P)+4)))
	c5 = im
	goto J
cb:
	if bj != 0 {
		goto cn
	}
	aB = float64(8192)
co:
	if base.F64_gt(aB, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(aB, float64(2.147483648e+09)) == 0 {
		goto P
	}
	da = base.I32_trunc_sat_f64_s(aB)
cp:
	S = da
cq:
	if S < c9 {
		S = S << 1
		goto cq
	}
	Fn8829(m, Q, S)
	a = m.M
	lo = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	bV = *(*float64)(unsafe.Add(a, uint32(Q)))
	ge = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(ge, float64(0)) != 0 {
		goto Q
	}
	db = R * 24
	if db == 0 {
		goto Q
	}
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dc+base.I32_trunc_sat_f64_u(bV), dc+base.I32_trunc_sat_f64_u(ge), db)
Q:
	*(*int64)(unsafe.Add(a, _consts[80])) = lo
	iu = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = bV
	*(*int32)(unsafe.Add(a, _consts[79])) = S
	gf = bV
	goto cc
P:
	it = Fn10005(m, aB)
	a = m.M
	da = it
	goto cp
cn:
	aB = base.F64_convert_i32_s(bj)
	goto co
cd:
	df = dd
	goto ce
cf:
	iz = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	*(*int32)(unsafe.Add(a, uint32(c7+iz*24+dh)+16)) = bk
	goto cg
M:
	dj = di
	goto ci
ch:
	iG = 0
	iH = *(*int32)(unsafe.Add(a, _consts[1]))
	l3 = *(*float64)(unsafe.Add(a, _consts[75]))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH+base.I32_trunc_sat_f64_u(l3)+p)+4)))
	di = iI
	goto M
bS:
	if base.F64_eq(a6, float64(0)) != 0 {
		goto R
	}
	if V != 0 {
		goto R
	}
	if U == 0 {
		goto aD
	}
R:
	iS = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = f + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = (k | V) & (U ^ -1)
	aS = Fn8844(m)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	iU = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = k
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	l7 = *(*float64)(unsafe.Add(a, _consts[77]))
	dq = base.I32_trunc_sat_f64_u(l7)
	dr = dp + aS*24 + dq
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if iV != 9 {
		aT = aS
		goto S
	}
	bn = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	if bn == -1 {
		aT = aS
		goto S
	}
	iW = *(*int32)(unsafe.Add(a, uint32(dp+bn*24+dq)+16))
	if iW == -1 {
		goto cr
	}
	ds = aS
cs:
	aT = ds
S:
	iX = 0
	Y = *(*int32)(unsafe.Add(a, _consts[72]))
	iY = *(*int32)(unsafe.Add(a, _consts[73]))
	if iY <= Y {
		goto m
	}
	iZ = *(*int32)(unsafe.Add(a, _consts[73]))
	if iZ <= Y {
		dt = -1
		goto T
	}
	l8 = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.F64_eq(l8, float64(0)) != 0 {
		goto ct
	}
	i0 = 0
	i1 = *(*int32)(unsafe.Add(a, _consts[1]))
	l9 = *(*float64)(unsafe.Add(a, _consts[75]))
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(i1+base.I32_trunc_sat_f64_u(l9)+Y<<1)+4)))
	du = i2
cu:
	if du != 41 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = Y + 1
	i6 = Fn9278(m, aT)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	e = i6
	goto b
f:
	if X&(U|V) != 0 {
		goto aE
	}
	dm = base.F64_ne(a6, float64(0))
	if dm != 0 {
		goto cv
	}
	dn = 0
cw:
	if dm != 0 {
		goto cx
	}
	do = X
cy:
	bm = f + 1
	if bm < h {
		f = bm
		U = dn | U
		V = do | V
		goto F
	}
	au = bm
	goto c
bT:
	X = 8
	goto f
bR:
	X = 4
	goto f
bP:
	X = 2
	goto f
G:
	W = dl
	goto bO
bN:
	iP = 0
	iQ = *(*int32)(unsafe.Add(a, _consts[1]))
	l6 = *(*float64)(unsafe.Add(a, _consts[75]))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iQ+base.I32_trunc_sat_f64_u(l6)+f)+4)))
	dl = iR
	goto G
cv:
	dn = X
	goto cw
cx:
	do = 0
	goto cy
cr:
	ds = bn
	goto cs
T:
	du = dt
	goto cu
ct:
	i3 = 0
	i4 = *(*int32)(unsafe.Add(a, _consts[1]))
	ma = *(*float64)(unsafe.Add(a, _consts[75]))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i4+base.I32_trunc_sat_f64_u(ma)+Y)+4)))
	dt = i5
	goto T
bF:
	if bo != 0 {
		goto cz
	}
	aC = float64(8192)
cA:
	if base.F64_gt(aC, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(aC, float64(2.147483648e+09)) == 0 {
		goto U
	}
	dA = base.I32_trunc_sat_f64_s(aC)
cB:
	ab = dA
cC:
	if ab < dz {
		ab = ab << 1
		goto cC
	}
	Fn8829(m, Z, ab)
	a = m.M
	lp = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	bW = *(*float64)(unsafe.Add(a, uint32(Z)))
	gg = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(gg, float64(0)) != 0 {
		goto V
	}
	dB = aa * 24
	if dB == 0 {
		goto V
	}
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dC+base.I32_trunc_sat_f64_u(bW), dC+base.I32_trunc_sat_f64_u(gg), dB)
V:
	*(*int64)(unsafe.Add(a, _consts[80])) = lp
	jc = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = bW
	*(*int32)(unsafe.Add(a, _consts[79])) = ab
	gh = bW
	goto bG
U:
	jb = Fn10005(m, aC)
	a = m.M
	dA = jb
	goto cB
cz:
	aC = base.F64_convert_i32_s(bo)
	goto cA
bH:
	dF = dD
	goto bI
bJ:
	jh = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	*(*int32)(unsafe.Add(a, uint32(dx+jh*24+dH)+16)) = bp
	goto bK
E:
	dJ = dI
	goto bM
bL:
	jo = 0
	jp = *(*int32)(unsafe.Add(a, _consts[1]))
	mg = *(*float64)(unsafe.Add(a, _consts[75]))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(jp+base.I32_trunc_sat_f64_u(mg)+q)+4)))
	dI = jq
	goto E
aN:
	jw = Fn9270(m)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	dK = jw
	goto aO
aG:
	jI = 0
	d = *(*int32)(unsafe.Add(a, _consts[82]))
	dT = b + 416
	jJ = m.G0
	ag = jJ - 16
	m.G0 = ag
	dU = (d + 1) << 3
	br = *(*int32)(unsafe.Add(a, _consts[83]))
	if dU <= br {
		goto cD
	}
	if br != 0 {
		goto cE
	}
	aE = float64(4096)
cF:
	if base.F64_gt(aE, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(aE, float64(2.147483648e+09)) == 0 {
		goto W
	}
	dV = base.I32_trunc_sat_f64_s(aE)
cG:
	ah = dV
cH:
	if ah < dU {
		ah = ah << 1
		goto cH
	}
	Fn8829(m, ag, ah)
	a = m.M
	lr = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	gk = *(*float64)(unsafe.Add(a, uint32(ag)))
	gl = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_eq(gl, float64(0)) != 0 {
		goto X
	}
	jL = 0
	jM = *(*int32)(unsafe.Add(a, _consts[82]))
	dW = jM << 3
	if dW == jL {
		goto X
	}
	dX = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dX+base.I32_trunc_sat_f64_u(gk), dX+base.I32_trunc_sat_f64_u(gl), dW)
X:
	*(*int64)(unsafe.Add(a, _consts[85])) = lr
	jN = 0
	*(*float64)(unsafe.Add(a, _consts[84])) = gk
	*(*int32)(unsafe.Add(a, _consts[83])) = ah
cD:
	fB = 0
	*(*int64)(unsafe.Add(a, uint32(dT)+8)) = fB
	*(*int64)(unsafe.Add(a, uint32(dT))) = fB
	m.G0 = ag + 16
	jO = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	jP = *(*int32)(unsafe.Add(a, _consts[82]))
	mi = *(*float64)(unsafe.Add(a, _consts[84]))
	dY = jP<<3 + base.I32_trunc_sat_f64_u(mi)
	dZ = 2147483647
	if uint32(dY) < uint32(dZ) {
		goto cI
	}
	d0 = dZ
cJ:
	*(*int64)(unsafe.Add(a, uint32(ai+d0))) = 42949672970
	jQ = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = d1 + 1
	d2 = b + 416
	jR = m.G0
	aj = jR - 16
	m.G0 = aj
	d3 = (d1 + 2) << 3
	bs = *(*int32)(unsafe.Add(a, _consts[83]))
	if d3 <= bs {
		goto cK
	}
	if bs != 0 {
		goto cL
	}
	aF = float64(4096)
cM:
	if base.F64_gt(aF, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(aF, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	d4 = base.I32_trunc_sat_f64_s(aF)
cN:
	ak = d4
cO:
	if ak < d3 {
		ak = ak << 1
		goto cO
	}
	Fn8829(m, aj, ak)
	a = m.M
	ls = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	gm = *(*float64)(unsafe.Add(a, uint32(aj)))
	gn = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_eq(gn, float64(0)) != 0 {
		goto Z
	}
	jT = 0
	jU = *(*int32)(unsafe.Add(a, _consts[82]))
	d5 = jU << 3
	if d5 == jT {
		goto Z
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, d6+base.I32_trunc_sat_f64_u(gm), d6+base.I32_trunc_sat_f64_u(gn), d5)
Z:
	*(*int64)(unsafe.Add(a, _consts[85])) = ls
	jV = 0
	*(*float64)(unsafe.Add(a, _consts[84])) = gm
	*(*int32)(unsafe.Add(a, _consts[83])) = ak
cK:
	fC = 0
	*(*int64)(unsafe.Add(a, uint32(d2)+8)) = fC
	*(*int64)(unsafe.Add(a, uint32(d2))) = fC
	m.G0 = aj + 16
	jW = 0
	jX = *(*int32)(unsafe.Add(a, _consts[82]))
	mj = *(*float64)(unsafe.Add(a, _consts[84]))
	d7 = jX<<3 + base.I32_trunc_sat_f64_u(mj)
	d8 = 2147483647
	if uint32(d7) < uint32(d8) {
		goto cP
	}
	d9 = d8
cQ:
	*(*int64)(unsafe.Add(a, uint32(ai+d9))) = 55834574861
	jY = 0
	ea = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = ea + 1
	eb = b + 416
	jZ = m.G0
	al = jZ - 16
	m.G0 = al
	ec = (ea + 2) << 3
	bt = *(*int32)(unsafe.Add(a, _consts[83]))
	if ec <= bt {
		goto cR
	}
	if bt != 0 {
		goto cS
	}
	aG = float64(4096)
cT:
	if base.F64_gt(aG, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(aG, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	ed = base.I32_trunc_sat_f64_s(aG)
cU:
	am = ed
cV:
	if am < ec {
		am = am << 1
		goto cV
	}
	Fn8829(m, al, am)
	a = m.M
	lt = *(*int64)(unsafe.Add(a, uint32(al)+8))
	gp = *(*float64)(unsafe.Add(a, uint32(al)))
	gq = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_eq(gq, float64(0)) != 0 {
		goto ab
	}
	j1 = 0
	j2 = *(*int32)(unsafe.Add(a, _consts[82]))
	ee = j2 << 3
	if ee == j1 {
		goto ab
	}
	ef = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ef+base.I32_trunc_sat_f64_u(gp), ef+base.I32_trunc_sat_f64_u(gq), ee)
ab:
	*(*int64)(unsafe.Add(a, _consts[85])) = lt
	j3 = 0
	*(*float64)(unsafe.Add(a, _consts[84])) = gp
	*(*int32)(unsafe.Add(a, _consts[83])) = am
cR:
	fD = 0
	*(*int64)(unsafe.Add(a, uint32(eb)+8)) = fD
	*(*int64)(unsafe.Add(a, uint32(eb))) = fD
	m.G0 = al + 16
	j4 = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[82]))
	mk = *(*float64)(unsafe.Add(a, _consts[84]))
	eg = j5<<3 + base.I32_trunc_sat_f64_u(mk)
	eh = 2147483647
	if uint32(eg) < uint32(eh) {
		goto cW
	}
	ei = eh
cX:
	*(*int64)(unsafe.Add(a, uint32(ai+ei))) = 35360465756200
	j6 = 0
	j7 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = j7 + 1
	ej = 3 + d
	j8 = 0
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	ml = *(*float64)(unsafe.Add(a, _consts[84]))
	bv = base.I32_trunc_sat_f64_u(ml)
	ek = bu + bv
	r = d + 1
cY:
	bw = r << 3
	el = ek + bw
	j9 = *(*int32)(unsafe.Add(a, uint32(el)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if r <= d {
		bx = bw
		goto ac
	}
	an = bw
	en = r + -1
cZ:
	eo = ek + an
	ep = *(*int32)(unsafe.Add(a, uint32(eo+-8)))
	if ep <= em {
		bx = an
		goto ac
	}
	eq = bv + an
	er = 2147483647
	if uint32(eq) < uint32(er) {
		goto c0
	}
	es = er
c1:
	et = bu + es
	ka = *(*int32)(unsafe.Add(a, uint32(eo+-4)))
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = ka
	*(*int32)(unsafe.Add(a, uint32(et))) = ep
	eu = an + -8
	ev = en + -1
	if d <= ev {
		an = eu
		en = ev
		goto cZ
	}
	bx = eu
ac:
	ew = bx + bv
	ex = 2147483647
	if uint32(ew) < uint32(ex) {
		goto c2
	}
	ey = ex
c3:
	ez = bu + ey
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = j9
	*(*int32)(unsafe.Add(a, uint32(ez))) = em
	eA = r + 1
	if eA < r {
		goto c4
	}
	by = eA
c5:
	if by < ej {
		r = by
		goto cY
	}
	kb = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	mm = *(*float64)(unsafe.Add(a, _consts[84]))
	aX = base.I32_trunc_sat_f64_u(mm)
	eB = aW + aX
	aY = aW + (aX + d<<3)
	s = d
	eC = d
c6:
	bz = s << 3
	bA = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if s <= d {
		goto ad
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eB+bz+-4)))
	if eE+1 < eD {
		goto ad
	}
	if bA <= eE {
		ao = s
		goto ae
	}
	eF = bz + -8
	kc = *(*int32)(unsafe.Add(a, uint32(eB+eF)))
	eG = eF + aX
	eH = 2147483647
	if uint32(eG) < uint32(eH) {
		goto c7
	}
	eI = eH
c8:
	eJ = aW + eI
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kc
	ao = s
ae:
	eO = eC + 1
	if eO < ej {
		aY = aY + 8
		s = ao
		eC = eO
		goto c6
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = ao
	bB = ao - d
	bC = 1114111
	kd = 0
	ke = m.G0
	aZ = ke - 16
	m.G0 = aZ
	bD = *(*int32)(unsafe.Add(a, _consts[82]))
	if bB < 1 {
		a2 = kd
		bH = bD
		goto af
	}
	kf = 0
	eP = *(*int32)(unsafe.Add(a, _consts[1]))
	mn = *(*float64)(unsafe.Add(a, _consts[84]))
	a0 = eP + d<<3
	bE = d + 1
	bF = kf
	eQ = bD
	bY = mn
c9:
	eR = base.I32_trunc_sat_f64_u(bY)
	eS = *(*int32)(unsafe.Add(a, uint32(a0+eR)))
	if eS <= bF {
		a1 = eQ
		gs = bY
		eZ = eR
		goto da
	}
	Fn8835(m, aZ, 1)
	a = m.M
	kg = 0
	kh = *(*int32)(unsafe.Add(a, _consts[82]))
	gr = *(*float64)(unsafe.Add(a, _consts[84]))
	eT = base.I32_trunc_sat_f64_u(gr)
	eU = kh<<3 + eT
	eV = 2147483647
	if uint32(eU) < uint32(eV) {
		goto db
	}
	eW = eV
dc:
	eX = eP + eW
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = eS + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = bF
	ki = 0
	kj = *(*int32)(unsafe.Add(a, _consts[82]))
	eY = kj + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = eY
	a1 = eY
	gs = gr
	eZ = eT
da:
	e0 = *(*int32)(unsafe.Add(a, uint32(a0+eZ+4)))
	bG = e0 + 1
	if bC <= e0 {
		a2 = bG
		bH = a1
		goto af
	}
	if bE < bB+d {
		a0 = a0 + 8
		bE = bE + 1
		bF = bG
		eQ = a1
		bY = gs
		goto c9
	}
	a2 = bG
	bH = a1
af:
	if bC < a2 {
		e6 = bH
		goto dd
	}
	Fn8835(m, aZ, 1)
	a = m.M
	kk = 0
	kl = *(*int32)(unsafe.Add(a, _consts[1]))
	km = *(*int32)(unsafe.Add(a, _consts[82]))
	mo = *(*float64)(unsafe.Add(a, _consts[84]))
	e1 = km<<3 + base.I32_trunc_sat_f64_u(mo)
	e2 = 2147483647
	if uint32(e1) < uint32(e2) {
		goto de
	}
	e3 = e2
df:
	e4 = kl + e3
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(e4))) = a2
	kn = 0
	ko = *(*int32)(unsafe.Add(a, _consts[82]))
	e5 = ko + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = e5
	e6 = e5
dd:
	m.G0 = aZ + 16
	bI = e6 - bD
	e7 = bI << 3
	if e7 == 0 {
		goto dg
	}
	mp = *(*float64)(unsafe.Add(a, _consts[84]))
	e8 = ai + base.I32_trunc_sat_f64_u(mp)
	e9 = 3
	base.MemoryCopy(m, e8+d<<(uint(e9)%32), e8+(bB+d)<<(uint(e9)%32), e7)
dg:
	kp = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = bI + d
	kq = 2
	kr = m.G0
	ap = kr - 16
	m.G0 = ap
	aq = *(*int32)(unsafe.Add(a, _consts[78]))
	fa = aq + 1
	fb = fa * 24
	bJ = *(*int32)(unsafe.Add(a, _consts[79]))
	if bJ < fb {
		goto dh
	}
	mq = *(*float64)(unsafe.Add(a, _consts[77]))
	gu = mq
di:
	ku = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = fa
	kv = *(*int32)(unsafe.Add(a, _consts[1]))
	ff = aq*24 + base.I32_trunc_sat_f64_u(gu)
	fg = 2147483647
	if uint32(ff) < uint32(fg) {
		goto dj
	}
	fh = fg
dk:
	as = kv + fh
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(as)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(as)+1)) = uint8(kp)
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(kq)
	m.G0 = ap + 16
	mr = *(*float64)(unsafe.Add(a, _consts[77]))
	fi = ai + aq*24 + base.I32_trunc_sat_f64_u(mr)
	*(*int32)(unsafe.Add(a, uint32(fi)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = d
	fj = aq
	goto aL
aH:
	if bq != 0 {
		goto dl
	}
	aD = float64(8192)
dm:
	if base.F64_gt(aD, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(aD, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	dN = base.I32_trunc_sat_f64_s(aD)
dn:
	ae = dN
do:
	if ae < dM {
		ae = ae << 1
		goto do
	}
	Fn8829(m, ad, ae)
	a = m.M
	lq = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	bX = *(*float64)(unsafe.Add(a, uint32(ad)))
	gi = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(gi, float64(0)) != 0 {
		goto ah
	}
	dO = aV * 24
	if dO == 0 {
		goto ah
	}
	dP = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dP+base.I32_trunc_sat_f64_u(bX), dP+base.I32_trunc_sat_f64_u(gi), dO)
ah:
	*(*int64)(unsafe.Add(a, _consts[80])) = lq
	jF = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = bX
	*(*int32)(unsafe.Add(a, _consts[79])) = ae
	gj = bX
	goto aI
ag:
	jE = Fn10005(m, aD)
	a = m.M
	dN = jE
	goto dn
dl:
	aD = base.F64_convert_i32_s(bq)
	goto dm
aJ:
	dS = dQ
	goto aK
W:
	jK = Fn10005(m, aE)
	a = m.M
	dV = jK
	goto cG
cE:
	aE = base.F64_convert_i32_s(br)
	goto cF
cI:
	d0 = dY
	goto cJ
Y:
	jS = Fn10005(m, aF)
	a = m.M
	d4 = jS
	goto cN
cL:
	aF = base.F64_convert_i32_s(bs)
	goto cM
cP:
	d9 = d7
	goto cQ
aa:
	j0 = Fn10005(m, aG)
	a = m.M
	ed = j0
	goto cU
cS:
	aG = base.F64_convert_i32_s(bt)
	goto cT
cW:
	ei = eg
	goto cX
c0:
	es = eq
	goto c1
c2:
	ey = ew
	goto c3
c4:
	by = 2147483647
	goto c5
ad:
	eK = bz + aX
	eL = 2147483647
	if uint32(eK) < uint32(eL) {
		goto dp
	}
	eM = eL
dq:
	eN = aW + eM
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(eN))) = eD
	ao = s + 1
	goto ae
c7:
	eI = eG
	goto c8
dp:
	eM = eK
	goto dq
db:
	eW = eU
	goto dc
de:
	e3 = e1
	goto df
dh:
	if bJ != 0 {
		goto dr
	}
	aH = float64(8192)
ds:
	if base.F64_gt(aH, float64(-2.147483649e+09)) == 0 {
		goto ai
	}
	if base.F64_lt(aH, float64(2.147483648e+09)) == 0 {
		goto ai
	}
	fc = base.I32_trunc_sat_f64_s(aH)
dt:
	ar = fc
du:
	if ar < fb {
		ar = ar << 1
		goto du
	}
	Fn8829(m, ap, ar)
	a = m.M
	lu = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	bZ = *(*float64)(unsafe.Add(a, uint32(ap)))
	gt = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(gt, float64(0)) != 0 {
		goto aj
	}
	fd = aq * 24
	if fd == 0 {
		goto aj
	}
	fe = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, fe+base.I32_trunc_sat_f64_u(bZ), fe+base.I32_trunc_sat_f64_u(gt), fd)
aj:
	*(*int64)(unsafe.Add(a, _consts[80])) = lu
	kt = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = bZ
	*(*int32)(unsafe.Add(a, _consts[79])) = ar
	gu = bZ
	goto di
ai:
	ks = Fn10005(m, aH)
	a = m.M
	fc = ks
	goto dt
dr:
	aH = base.F64_convert_i32_s(bJ)
	goto ds
dj:
	fh = ff
	goto dk
j:
	fm = fl
	goto av
au:
	kD = 0
	kE = *(*int32)(unsafe.Add(a, _consts[1]))
	mv = *(*float64)(unsafe.Add(a, _consts[75]))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(kE+base.I32_trunc_sat_f64_u(mv)+c)+4)))
	fl = kF
	goto j
k:
	bM = fn
	goto ax
aw:
	kM = 0
	kN = *(*int32)(unsafe.Add(a, _consts[1]))
	my = *(*float64)(unsafe.Add(a, _consts[75]))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(kN+base.I32_trunc_sat_f64_u(my)+a3)+4)))
	fn = kO
	goto k
ay:
	kT = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn8835(m, bN, 1)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	kU = *(*int32)(unsafe.Add(a, _consts[82]))
	mz = *(*float64)(unsafe.Add(a, _consts[84]))
	fp = kU<<3 + base.I32_trunc_sat_f64_u(mz)
	fq = 2147483647
	if uint32(fp) < uint32(fq) {
		goto dv
	}
	fr = fq
dw:
	fs = a5 + fr
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(fs))) = j
	kV = 0
	kW = *(*int32)(unsafe.Add(a, _consts[82]))
	bO = 1
	*(*int32)(unsafe.Add(a, _consts[82])) = kW + bO
	kX = *(*int32)(unsafe.Add(a, _consts[71]))
	ft = Fn9247(m, a4, bO, base.B2i32(kX&144 == kV))
	a = m.M
	if bO < ft {
		goto ak
	}
	mA = *(*float64)(unsafe.Add(a, _consts[84]))
	fu = a5 + base.I32_trunc_sat_f64_u(mA) + a4<<3
	kY = *(*int32)(unsafe.Add(a, uint32(fu)))
	if kY != j {
		goto ak
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if kZ == j {
		goto dx
	}
ak:
	k0 = 0
	fv = Fn8843(m, 2, k0)
	a = m.M
	mB = *(*float64)(unsafe.Add(a, _consts[77]))
	fw = a5 + fv*24 + base.I32_trunc_sat_f64_u(mB)
	*(*int32)(unsafe.Add(a, uint32(fw)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = a4
	fz = fv
	goto aA
dv:
	fr = fp
	goto dw
dx:
	*(*int32)(unsafe.Add(a, _consts[82])) = a4
	fx = a5
	goto az
}

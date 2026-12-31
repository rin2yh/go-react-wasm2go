package p29

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p28"
	"math"
	"unsafe"
)

func Fn62(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bK, b, bL, bM, bN, bO, al, am, bP, an, bQ, ao, bR, ap, aq, bS int32
	var ar, as, I, s, bT, bU, bV, bW, t, bX, bY, u, at, au, av, j int32
	var aw, k, bZ, b0, b1, ax, b2, b3, f, b4, o, J, ay, K, b5, b6 int32
	var b7, L, N, O, b8, b9, az, aA, ca, aB, cb, aC, aD, P, v, cc int32
	var cd, ce, cf, w, cg, ch, x, aE, aF, aG, aH, y, aI, aJ, ci, cj int32
	var g, ck, p, Q, aK, R, cl, cm, cn, S, T, U, co, cp, aL, aM int32
	var cq, q, V, cr, c, aN, cs, aO, W, ct, cu, cv, cw, cx, cy, X int32
	var cz, cA, cB, z, aP, cC, aQ, aR, Y, A, cD, cE, cF, cG, B, cH int32
	var cI, C, aS, aT, aU, cJ, cK, cL, aV, cM, Z, aW, aX, cN, aY, cO int32
	var aa, aZ, a0, cP, D, cQ, a1, cR, a2, a3, ab, E, cS, cT, cU, cV int32
	var F, cW, cX, G, a4, a5, a6, n, cY, a7, cZ, c0, h, c1, r, ac int32
	var a8, ad, c2, c3, c4, ae, af, ag, c5, c6, a9, ba, c7, c8, c9, da int32
	var i, db, dc, dd, bb, bc, de, bd, df, dg, dh, be, bf, bg, di, bh int64
	var dj, dk, dl, dm, dn, bi, l, bj, bk, bl, bm, do, dp, ah, dq, dr int64
	var ds, dt, du, dv, bn, bo, bp, bq, ai, br, bs, bt, bu, bv, aj, bw int64
	var bx, dw, dx, by, dy, dz, dA, dB, dC, bz, bA, dD, bB, dE, dF, dG int64
	var bC, bD, H, bE, dH, dI, dJ, bF int64
	var dK, d, e, dL, dM, bG, bH, bI, bJ, ak, dN, dO, dP, dQ, dR float64
	bK = m.G0
	b = bK - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(bL-(b+512)) < 131073 {
		goto f
	}
	Fn465(m, b+512)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	db = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = db
	dc = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dc
	Fn2092(m, b+464, b+288, 106192, 1233576)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dd
	dK = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = dK
	bO = 0
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = Fn1963(m, bO, 6)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, _consts[3]))
	an = am + bP
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(an))) = al + 342
	bQ = 0
	ao = Fn1963(m, bQ, 6)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = ao + bR
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ap))) = al + 343
	aq = b + 464
	bS = 3
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[5]))))
	I = ar * 12
	s = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	if uint32(bT) <= uint32(s) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6]))) = s + as
	bU = *(*int32)(unsafe.Add(a, _consts[8]))
	bV = 7
	*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(s)>>4)))) = uint8(bV)
	t = s
o:
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_convert_i32_u(t)
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[3]))
	u = bY + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(bS)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bX)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	at = t + 16
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto p
	}
	av = au
q:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = av
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	d = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aw = base.I32_trunc_sat_f64_u(d)
	k = j + aw
	bZ = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bZ)
	b0 = 1542
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(b0)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4682035521151565824
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(am)
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = base.F64_convert_i32_u(ao)
	b1 = 3
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(b1)
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if ax != 0 {
		goto r
	}
	b2 = 0
	b3 = m.G0
	f = b3 - 32
	m.G0 = f
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[14])))
	J = Fn2053(m, o, o)
	a = m.M
	ay = o << 3
	if ay == b2 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	b5 = *(*int32)(unsafe.Add(a, uint32(K+J)+4))
	base.MemoryCopy(m, K+b5, K+106272, ay)
s:
	if o < 1 {
		goto t
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[3]))
	L = 106272
	N = b6
	O = b7
u:
	bb = *(*int64)(unsafe.Add(a, uint32(O+L)))
	if bb&-8796093022208 != -1618481116086272 {
		az = O
		goto v
	}
	b8 = Fn2062(m, base.I32_wrap_i64(bb))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(b8)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bc
	de = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = de
	Fn2059(m, J, N, f)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, _consts[3]))
	az = b9
v:
	aA = N + 1
	if o != aA {
		L = L + 8
		N = aA
		O = az
		goto u
	}
t:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(J)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	df = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dh
	Fn994(m, b+384, b+272, 1062720, b+256)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
w:
	be = *(*int64)(unsafe.Add(a, uint32(b)+472))
	aB = b + 448
	cb = 2
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[5]))))
	P = aC * 12
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	cc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	if uint32(cc) <= uint32(v) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))) = v + aD
	cd = *(*int32)(unsafe.Add(a, _consts[8]))
	ce = 7
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(v)>>4)))) = uint8(ce)
	w = v
y:
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_convert_i32_u(w)
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[3]))
	x = ch + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(cb)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(cg)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	aE = w + 16
	aF = 2147483647
	if uint32(aE) < uint32(aF) {
		goto z
	}
	aG = aF
A:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aG
	e = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aH = base.I32_trunc_sat_f64_u(e)
	y = j + aH
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	if aJ != 0 {
		goto B
	}
	ci = 0
	cj = m.G0
	g = cj - 32
	m.G0 = g
	ck = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[15])))
	Q = Fn2053(m, p, p)
	a = m.M
	aK = p << 3
	if aK == ci {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	cl = *(*int32)(unsafe.Add(a, uint32(R+Q)+4))
	base.MemoryCopy(m, R+cl, R+106336, aK)
C:
	if p < 1 {
		goto D
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[3]))
	S = 106336
	T = cm
	U = cn
E:
	bf = *(*int64)(unsafe.Add(a, uint32(U+S)))
	if bf&-8796093022208 != -1618481116086272 {
		aL = U
		goto F
	}
	co = Fn2062(m, base.I32_wrap_i64(bf))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(co)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bg
	di = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = di
	Fn2059(m, Q, T, g)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = cp
F:
	aM = T + 1
	if p != aM {
		S = S + 8
		T = aM
		U = aL
		goto E
	}
D:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(Q)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	dj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dl
	Fn994(m, b+384, b+240, 1062792, b+224)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
G:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dn
	q = b + 352
	V = b + 208
	cr = m.G0
	c = cr - 48
	m.G0 = c
	aN = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aN == 6 {
		goto H
	}
	if aN != 33 {
		goto I
	}
	cs = 0
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	dL = *(*float64)(unsafe.Add(a, uint32(V)))
	W = aO + base.I32_trunc_sat_f64_u(dL)
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if ct == cs {
		goto J
	}
	cu = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if cu != 0 {
		goto K
	}
J:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bi
b:
	bk = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bl
	*(*int64)(unsafe.Add(a, uint32(c))) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bk
	Fn1031(m, q, c)
	a = m.M
g:
	m.G0 = c + 48
	bm = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(bm+-1) {
		goto L
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+352))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto h
	}
i:
	Fn1983(m, 42, 73352)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	bW = Fn1985(m, as, 7)
	a = m.M
	t = bW
	goto o
p:
	av = at
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(ax)
	goto w
x:
	cf = Fn1985(m, aD, 7)
	a = m.M
	w = cf
	goto y
z:
	aG = aE
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(aJ)
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	cw = *(*int32)(unsafe.Add(a, _consts[3]))
	dM = *(*float64)(unsafe.Add(a, uint32(V)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+base.I32_trunc_sat_f64_u(dM))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(cy)>>4) & 1)
	goto g
I:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto g
K:
	cv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	l = *(*int64)(unsafe.Add(a, uint32(aO+cv)))
	if l == 0 {
		bj = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bj
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bj
		goto b
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
		goto b
	}
	if l&4398046511104 != 0 {
		Fn1964(m, c+32, l)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto b
h:
	aP = b + 432
	cC = 4
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[5]))))
	Y = aQ * 12
	A = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	cD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	if uint32(cD) <= uint32(A) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6]))) = A + aR
	cE = *(*int32)(unsafe.Add(a, _consts[8]))
	cF = 7
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(A)>>4)))) = uint8(cF)
	B = A
N:
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_convert_i32_u(B)
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[3]))
	C = cI + B
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(cC)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(cH)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 65536
	aS = B + 16
	aT = 2147483647
	if uint32(aS) < uint32(aT) {
		goto O
	}
	aU = aT
P:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aU
	dq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dr
	Fn2092(m, b+416, b+176, 328, 1235016)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dv
	Fn672(m, b+384, b+160, b+144)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bn = be + -1
	if 3 < uint64(bn) {
		goto c
	}
	switch base.I32_wrap_i64(bn) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto Q
	}
	bo = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(bo) {
		goto R
	}
	bp = bo
S:
	ai = bp
j:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	br = *(*int64)(unsafe.Add(a, uint32(b)+456))
	bs = br + -1
	if 3 < uint64(bs) {
		goto d
	}
	switch base.I32_wrap_i64(bs) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto T
	}
	bt = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bt) {
		goto U
	}
	bu = bt
V:
	aj = bu
k:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	bw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	dw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	Fn1327(m, b+496, b+128, b+112, b+96, 2, b+336)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	D = j + l1
	dN = *(*float64)(unsafe.Add(a, uint32(D)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = dN
	by = int64(*(*uint8)(unsafe.Add(a, uint32(D)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	dy = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dy
	Fn61(m, b+384, b+80)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+384))
	dz = *(*int64)(unsafe.Add(a, uint32(b)+392))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+496))
	dA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	a1 = b + 384
	cR = 2
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[5]))))
	ab = a2 * 12
	E = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6])))
	cS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7])))
	if uint32(cS) <= uint32(E) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6]))) = E + a3
	cT = *(*int32)(unsafe.Add(a, _consts[8]))
	cU = 7
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(E)>>4)))) = uint8(cU)
	F = E
X:
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_convert_i32_u(F)
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[3]))
	G = cX + F
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(cR)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(cW)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 65536
	a4 = F + 16
	a5 = 2147483647
	if uint32(a4) < uint32(a5) {
		goto Y
	}
	a6 = a5
Z:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a6
	dB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dC
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	n = j + base.I32_trunc_sat_f64_u(dQ)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(dz)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(dA)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = dP
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = dO
	cY = 2
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(cY)
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if a7 != 0 {
		goto aa
	}
	cZ = 0
	c0 = m.G0
	h = c0 - 32
	m.G0 = h
	c1 = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[18])))
	ac = Fn2053(m, r, r)
	a = m.M
	a8 = r << 3
	if a8 == cZ {
		goto ab
	}
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	c2 = *(*int32)(unsafe.Add(a, uint32(ad+ac)+4))
	base.MemoryCopy(m, ad+c2, ad+106512, a8)
ab:
	if r < 1 {
		goto ac
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = 106512
	af = c3
	ag = c4
ad:
	bz = *(*int64)(unsafe.Add(a, uint32(ag+ae)))
	if bz&-8796093022208 != -1618481116086272 {
		a9 = ag
		goto ae
	}
	c5 = Fn2062(m, base.I32_wrap_i64(bz))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(c5)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bA
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bA
	dD = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = dD
	Fn2059(m, ac, af, h)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, _consts[3]))
	a9 = c6
ae:
	ba = af + 1
	if r != ba {
		ae = ae + 8
		af = ba
		ag = a9
		goto ad
	}
ac:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(ac)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	dE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dG
	Fn994(m, b+384, b+64, 1063008, b+48)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
af:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bD
	dR = *(*float64)(unsafe.Add(a, uint32(D)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = dR
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(D)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	dH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dH
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	Fn1291(m, b+384, b+32, b+16, b)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c9 == 0 {
		goto ag
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dJ
ah:
	m.G0 = b + 2560
	return
L:
	if bm == 0 {
		goto i
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dp
	X = b + 192
	ah = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if ah != 1 {
		goto ai
	}
	bI = *(*float64)(unsafe.Add(a, uint32(X)))
	bJ = float64(0)
	z = base.F64_gt(bI, bJ) | base.F64_lt(bI, bJ)
e:
	if z == 0 {
		goto i
	}
	goto h
ai:
	ak = *(*float64)(unsafe.Add(a, uint32(X)))
	if ah&-129 == 67 {
		cz = 0
		cA = *(*int32)(unsafe.Add(a, _consts[3]))
		cB = *(*int32)(unsafe.Add(a, uint32(cA+base.I32_trunc_sat_f64_u(ak))))
		z = base.B2i32(cB != cz)
		goto e
	}
	if ah == 4 {
		z = base.F64_ne(ak, float64(0))
		goto e
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0)
	goto e
M:
	cG = Fn1985(m, aR, 7)
	a = m.M
	B = cG
	goto N
O:
	aU = aS
	goto P
c:
	ai = be<<43 | base.I64_extend_i32_u(aw) | -2251799813685248
	goto j
Q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
aj:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	aX = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
ak:
	ai = base.I64_extend_i32_u(aX) | -2212217395085312
	goto j
R:
	bp = 9221120237041090560
	goto S
l:
	cL = 0
	aV = Fn1963(m, cL, 4)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = aV + cM
	bq = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.F64_lt(d, float64(0))
	if uint64(bq) < 4294967296 {
		goto al
	}
	aW = 2
am:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aW
	aX = aV
	goto ak
al:
	aW = 1
	goto am
d:
	aj = br<<43 | base.I64_extend_i32_u(aH) | -2251799813685248
	goto k
T:
	if base.F64_ge(e, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
an:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	a0 = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ao:
	aj = base.I64_extend_i32_u(a0) | -2212217395085312
	goto k
U:
	bu = 9221120237041090560
	goto V
m:
	cN = 0
	aY = Fn1963(m, cN, 4)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = aY + cO
	bv = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.F64_lt(e, float64(0))
	if uint64(bv) < 4294967296 {
		goto ap
	}
	aZ = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aZ
	a0 = aY
	goto ao
ap:
	aZ = 1
	goto aq
W:
	cV = Fn1985(m, a3, 7)
	a = m.M
	F = cV
	goto X
Y:
	a6 = a4
	goto Z
aa:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(a7)
	goto af
ag:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto ah
}
func Fn64(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bK, b, bL, bM, bN, bO, al, am, bP, an, bQ, ao, bR, ap, aq, bS int32
	var ar, as, I, s, bT, bU, bV, bW, t, bX, bY, u, at, au, av, j int32
	var aw, k, bZ, b0, b1, ax, b2, b3, f, b4, o, J, ay, K, b5, b6 int32
	var b7, L, N, O, b8, b9, az, aA, ca, aB, cb, aC, aD, P, v, cc int32
	var cd, ce, cf, w, cg, ch, x, aE, aF, aG, aH, y, aI, aJ, ci, cj int32
	var g, ck, p, Q, aK, R, cl, cm, cn, S, T, U, co, cp, aL, aM int32
	var cq, q, V, cr, c, aN, cs, aO, W, ct, cu, cv, cw, cx, cy, X int32
	var cz, cA, cB, z, aP, cC, aQ, aR, Y, A, cD, cE, cF, cG, B, cH int32
	var cI, C, aS, aT, aU, cJ, cK, cL, aV, cM, Z, aW, aX, cN, aY, cO int32
	var aa, aZ, a0, cP, D, cQ, a1, cR, a2, a3, ab, E, cS, cT, cU, cV int32
	var F, cW, cX, G, a4, a5, a6, n, cY, a7, cZ, c0, h, c1, r, ac int32
	var a8, ad, c2, c3, c4, ae, af, ag, c5, c6, a9, ba, c7, c8, c9, da int32
	var i, db, dc, dd, bb, bc, de, bd, df, dg, dh, be, bf, bg, di, bh int64
	var dj, dk, dl, dm, dn, bi, l, bj, bk, bl, bm, do, dp, ah, dq, dr int64
	var ds, dt, du, dv, bn, bo, bp, bq, ai, br, bs, bt, bu, bv, aj, bw int64
	var bx, dw, dx, by, dy, dz, dA, dB, dC, bz, bA, dD, bB, dE, dF, dG int64
	var bC, bD, H, bE, dH, dI, dJ, bF int64
	var dK, d, e, dL, dM, bG, bH, bI, bJ, ak, dN, dO, dP, dQ, dR float64
	bK = m.G0
	b = bK - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(bL-(b+512)) < 131073 {
		goto f
	}
	Fn465(m, b+512)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	db = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = db
	dc = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dc
	Fn2092(m, b+464, b+288, 106192, 1243440)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dd
	dK = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = dK
	bO = 0
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = Fn1963(m, bO, 6)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, _consts[3]))
	an = am + bP
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(an))) = al + 364
	bQ = 0
	ao = Fn1963(m, bQ, 6)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = ao + bR
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ap))) = al + 365
	aq = b + 464
	bS = 3
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[5]))))
	I = ar * 12
	s = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	if uint32(bT) <= uint32(s) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6]))) = s + as
	bU = *(*int32)(unsafe.Add(a, _consts[8]))
	bV = 7
	*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(s)>>4)))) = uint8(bV)
	t = s
o:
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_convert_i32_u(t)
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[3]))
	u = bY + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(bS)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bX)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	at = t + 16
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto p
	}
	av = au
q:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = av
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	d = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aw = base.I32_trunc_sat_f64_u(d)
	k = j + aw
	bZ = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bZ)
	b0 = 1542
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(b0)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4682035521151565824
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(am)
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = base.F64_convert_i32_u(ao)
	b1 = 3
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(b1)
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	if ax != 0 {
		goto r
	}
	b2 = 0
	b3 = m.G0
	f = b3 - 32
	m.G0 = f
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[21])))
	J = Fn2053(m, o, o)
	a = m.M
	ay = o << 3
	if ay == b2 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	b5 = *(*int32)(unsafe.Add(a, uint32(K+J)+4))
	base.MemoryCopy(m, K+b5, K+106928, ay)
s:
	if o < 1 {
		goto t
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[3]))
	L = 106928
	N = b6
	O = b7
u:
	bb = *(*int64)(unsafe.Add(a, uint32(O+L)))
	if bb&-8796093022208 != -1618481116086272 {
		az = O
		goto v
	}
	b8 = Fn2062(m, base.I32_wrap_i64(bb))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(b8)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bc
	de = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = de
	Fn2059(m, J, N, f)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, _consts[3]))
	az = b9
v:
	aA = N + 1
	if o != aA {
		L = L + 8
		N = aA
		O = az
		goto u
	}
t:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(J)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	df = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dh
	Fn994(m, b+384, b+272, 1063584, b+256)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
w:
	be = *(*int64)(unsafe.Add(a, uint32(b)+472))
	aB = b + 448
	cb = 2
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[5]))))
	P = aC * 12
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	cc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	if uint32(cc) <= uint32(v) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))) = v + aD
	cd = *(*int32)(unsafe.Add(a, _consts[8]))
	ce = 7
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(v)>>4)))) = uint8(ce)
	w = v
y:
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_convert_i32_u(w)
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[3]))
	x = ch + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(cb)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(cg)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	aE = w + 16
	aF = 2147483647
	if uint32(aE) < uint32(aF) {
		goto z
	}
	aG = aF
A:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aG
	e = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aH = base.I32_trunc_sat_f64_u(e)
	y = j + aH
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	if aJ != 0 {
		goto B
	}
	ci = 0
	cj = m.G0
	g = cj - 32
	m.G0 = g
	ck = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[22])))
	Q = Fn2053(m, p, p)
	a = m.M
	aK = p << 3
	if aK == ci {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	cl = *(*int32)(unsafe.Add(a, uint32(R+Q)+4))
	base.MemoryCopy(m, R+cl, R+106968, aK)
C:
	if p < 1 {
		goto D
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[3]))
	S = 106968
	T = cm
	U = cn
E:
	bf = *(*int64)(unsafe.Add(a, uint32(U+S)))
	if bf&-8796093022208 != -1618481116086272 {
		aL = U
		goto F
	}
	co = Fn2062(m, base.I32_wrap_i64(bf))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(co)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bg
	di = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = di
	Fn2059(m, Q, T, g)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = cp
F:
	aM = T + 1
	if p != aM {
		S = S + 8
		T = aM
		U = aL
		goto E
	}
D:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(Q)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	dj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dl
	Fn994(m, b+384, b+240, 1063656, b+224)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
G:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dn
	q = b + 352
	V = b + 208
	cr = m.G0
	c = cr - 48
	m.G0 = c
	aN = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aN == 6 {
		goto H
	}
	if aN != 33 {
		goto I
	}
	cs = 0
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	dL = *(*float64)(unsafe.Add(a, uint32(V)))
	W = aO + base.I32_trunc_sat_f64_u(dL)
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if ct == cs {
		goto J
	}
	cu = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if cu != 0 {
		goto K
	}
J:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bi
b:
	bk = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bl
	*(*int64)(unsafe.Add(a, uint32(c))) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bk
	Fn1031(m, q, c)
	a = m.M
g:
	m.G0 = c + 48
	bm = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(bm+-1) {
		goto L
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+352))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto h
	}
i:
	Fn1983(m, 42, 73352)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	bW = Fn1985(m, as, 7)
	a = m.M
	t = bW
	goto o
p:
	av = at
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(ax)
	goto w
x:
	cf = Fn1985(m, aD, 7)
	a = m.M
	w = cf
	goto y
z:
	aG = aE
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(aJ)
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	cw = *(*int32)(unsafe.Add(a, _consts[3]))
	dM = *(*float64)(unsafe.Add(a, uint32(V)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+base.I32_trunc_sat_f64_u(dM))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(cy)>>4) & 1)
	goto g
I:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto g
K:
	cv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	l = *(*int64)(unsafe.Add(a, uint32(aO+cv)))
	if l == 0 {
		bj = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bj
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bj
		goto b
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
		goto b
	}
	if l&4398046511104 != 0 {
		Fn1964(m, c+32, l)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto b
h:
	aP = b + 432
	cC = 4
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[5]))))
	Y = aQ * 12
	A = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	cD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	if uint32(cD) <= uint32(A) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6]))) = A + aR
	cE = *(*int32)(unsafe.Add(a, _consts[8]))
	cF = 7
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(A)>>4)))) = uint8(cF)
	B = A
N:
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_convert_i32_u(B)
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[3]))
	C = cI + B
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(cC)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(cH)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 65536
	aS = B + 16
	aT = 2147483647
	if uint32(aS) < uint32(aT) {
		goto O
	}
	aU = aT
P:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aU
	dq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dr
	Fn2092(m, b+416, b+176, 328, 1243584)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dv
	Fn672(m, b+384, b+160, b+144)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bn = be + -1
	if 3 < uint64(bn) {
		goto c
	}
	switch base.I32_wrap_i64(bn) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto Q
	}
	bo = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(bo) {
		goto R
	}
	bp = bo
S:
	ai = bp
j:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	br = *(*int64)(unsafe.Add(a, uint32(b)+456))
	bs = br + -1
	if 3 < uint64(bs) {
		goto d
	}
	switch base.I32_wrap_i64(bs) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto T
	}
	bt = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bt) {
		goto U
	}
	bu = bt
V:
	aj = bu
k:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	bw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	dw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	Fn1327(m, b+496, b+128, b+112, b+96, 2, b+336)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	D = j + l1
	dN = *(*float64)(unsafe.Add(a, uint32(D)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = dN
	by = int64(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	dy = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dy
	Fn61(m, b+384, b+80)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+384))
	dz = *(*int64)(unsafe.Add(a, uint32(b)+392))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+496))
	dA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	a1 = b + 384
	cR = 2
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[5]))))
	ab = a2 * 12
	E = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6])))
	cS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7])))
	if uint32(cS) <= uint32(E) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6]))) = E + a3
	cT = *(*int32)(unsafe.Add(a, _consts[8]))
	cU = 7
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(E)>>4)))) = uint8(cU)
	F = E
X:
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_convert_i32_u(F)
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[3]))
	G = cX + F
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(cR)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(cW)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 65536
	a4 = F + 16
	a5 = 2147483647
	if uint32(a4) < uint32(a5) {
		goto Y
	}
	a6 = a5
Z:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a6
	dB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dC
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	n = j + base.I32_trunc_sat_f64_u(dQ)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(dz)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(dA)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = dP
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = dO
	cY = 2
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(cY)
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if a7 != 0 {
		goto aa
	}
	cZ = 0
	c0 = m.G0
	h = c0 - 32
	m.G0 = h
	c1 = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[24])))
	ac = Fn2053(m, r, r)
	a = m.M
	a8 = r << 3
	if a8 == cZ {
		goto ab
	}
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	c2 = *(*int32)(unsafe.Add(a, uint32(ad+ac)+4))
	base.MemoryCopy(m, ad+c2, ad+106992, a8)
ab:
	if r < 1 {
		goto ac
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = 106992
	af = c3
	ag = c4
ad:
	bz = *(*int64)(unsafe.Add(a, uint32(ag+ae)))
	if bz&-8796093022208 != -1618481116086272 {
		a9 = ag
		goto ae
	}
	c5 = Fn2062(m, base.I32_wrap_i64(bz))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(c5)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bA
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bA
	dD = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = dD
	Fn2059(m, ac, af, h)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, _consts[3]))
	a9 = c6
ae:
	ba = af + 1
	if r != ba {
		ae = ae + 8
		af = ba
		ag = a9
		goto ad
	}
ac:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(ac)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	dE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dG
	Fn994(m, b+384, b+64, 1063728, b+48)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
af:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bD
	dR = *(*float64)(unsafe.Add(a, uint32(D)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = dR
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(D)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	dH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dH
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	Fn1291(m, b+384, b+32, b+16, b)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c9 == 0 {
		goto ag
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dJ
ah:
	m.G0 = b + 2560
	return
L:
	if bm == 0 {
		goto i
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dp
	X = b + 192
	ah = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if ah != 1 {
		goto ai
	}
	bI = *(*float64)(unsafe.Add(a, uint32(X)))
	bJ = float64(0)
	z = base.F64_gt(bI, bJ) | base.F64_lt(bI, bJ)
e:
	if z == 0 {
		goto i
	}
	goto h
ai:
	ak = *(*float64)(unsafe.Add(a, uint32(X)))
	if ah&-129 == 67 {
		cz = 0
		cA = *(*int32)(unsafe.Add(a, _consts[3]))
		cB = *(*int32)(unsafe.Add(a, uint32(cA+base.I32_trunc_sat_f64_u(ak))))
		z = base.B2i32(cB != cz)
		goto e
	}
	if ah == 4 {
		z = base.F64_ne(ak, float64(0))
		goto e
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0)
	goto e
M:
	cG = Fn1985(m, aR, 7)
	a = m.M
	B = cG
	goto N
O:
	aU = aS
	goto P
c:
	ai = be<<43 | base.I64_extend_i32_u(aw) | -2251799813685248
	goto j
Q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
aj:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	aX = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
ak:
	ai = base.I64_extend_i32_u(aX) | -2212217395085312
	goto j
R:
	bp = 9221120237041090560
	goto S
l:
	cL = 0
	aV = Fn1963(m, cL, 4)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = aV + cM
	bq = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.F64_lt(d, float64(0))
	if uint64(bq) < 4294967296 {
		goto al
	}
	aW = 2
am:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aW
	aX = aV
	goto ak
al:
	aW = 1
	goto am
d:
	aj = br<<43 | base.I64_extend_i32_u(aH) | -2251799813685248
	goto k
T:
	if base.F64_ge(e, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
an:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	a0 = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ao:
	aj = base.I64_extend_i32_u(a0) | -2212217395085312
	goto k
U:
	bu = 9221120237041090560
	goto V
m:
	cN = 0
	aY = Fn1963(m, cN, 4)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = aY + cO
	bv = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.F64_lt(e, float64(0))
	if uint64(bv) < 4294967296 {
		goto ap
	}
	aZ = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aZ
	a0 = aY
	goto ao
ap:
	aZ = 1
	goto aq
W:
	cV = Fn1985(m, a3, 7)
	a = m.M
	F = cV
	goto X
Y:
	a6 = a4
	goto Z
aa:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(a7)
	goto af
ag:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto ah
}
func Fn68(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, b, ah, ai, h, i, aj, ak, al, am, s, A, f, B, t, an int32
	var ao, ap, C, aq, ar, as, at, au, l, D, E, u, n, av, aw, ax int32
	var o, v, F, G, w, p, ay, az, aA, j, k, H, aB, I, aC, x int32
	var J, K, aD, L, aE, aF, aG int32
	var e, N, aH, aI, aJ, O, aK, aL, aM, aN, g, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, P, Q, a4, R, a5 int64
	var a6, a7, S, a8, a9, ba, bb, T, bc, bd, U, V, W, X, Y, q int64
	var Z, aa, ab, r, be, bf, bg, bh, bi, bj, bk, bl, y, z, ac, ad int64
	var bm, bn, bo, bp int64
	var ae, bq, c, af, br, bs, d float64
	ag = m.G0
	b = ag - 2592
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(ah-(b+528)) < 131073 {
		goto f
	}
	Fn465(m, b+528)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = h + l1
	N = int64(*(*uint8)(unsafe.Add(a, uint32(i)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	ae = *(*float64)(unsafe.Add(a, uint32(i)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ae
	if N != 72 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(ae))))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(aj)
n:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	O = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	bq = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	if O != 1 {
		goto p
	}
	if base.F64_lt(c, bq) != 0 {
		goto g
	}
q:
	T = int64(*(*uint8)(unsafe.Add(a, uint32(i)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	bs = *(*float64)(unsafe.Add(a, uint32(i)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bs
	if T != 72 {
		goto r
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	D = 72
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[5]))))
	u = l * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	av = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if uint32(av) <= uint32(n) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = n + E
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(n)>>4)))) = uint8(D)
	o = n
t:
	v = h + o
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	F = 72
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[5]))))
	w = l * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	if uint32(ay) <= uint32(p) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6]))) = p + G
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(p)>>4)))) = uint8(F)
	j = p
v:
	k = h + j
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	H = b + 224
	d = *(*float64)(unsafe.Add(a, uint32(H)))
	U = *(*int64)(unsafe.Add(a, uint32(H)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto b
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto w
	}
	W = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(W) {
		goto x
	}
	X = W
y:
	q = X
h:
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	L = aD + j
	*(*int32)(unsafe.Add(a, uint32(L))) = 2
	if q == 0 {
		goto z
	}
	Z = q
A:
	*(*int64)(unsafe.Add(a, uint32(L+8)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(o)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	be = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	bi = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	bj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	Fn581(m, b+2576, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
B:
	m.G0 = b + 2592
	return
a:
	return
m:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
	Fn1299(m, b+496, b+352)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto n
g:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+208)))
	af = *(*float64)(unsafe.Add(a, uint32(i)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_extend_i32_u(s)
	if s != 72 {
		goto C
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto i
	}
	f = base.I32_trunc_sat_f64_u(c)
D:
	if 2147483646 < uint32(f) {
		goto j
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto j
	}
	B = base.I32_trunc_sat_f64_u(af)
	t = h + B
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(an) <= uint32(f) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(ao) <= uint32(f) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(h+ap+f<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = g
d:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	if base.I32_wrap_i64(Q) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(B)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	Fn1086(m, b+448, b+32, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
F:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a7
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if S == 0 {
		goto k
	}
	if S != 7 {
		goto G
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(br) == 0 {
		goto k
	}
G:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	Fn1302(m, b+2576, b+16, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
k:
	c = base.F64_add(c, float64(1))
	goto o
p:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	al = Fn2087(m, b+336, b+320)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != -1 {
		goto q
	}
	goto g
c:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = P
	goto d
C:
	if s&127 != 67 {
		goto H
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	Fn688(m, b+2576, b+96, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aX
	goto e
i:
	if base.F64_gt(c, float64(0)) != 0 {
		goto I
	}
	A = 0
J:
	f = A
	goto D
I:
	A = -1
	goto J
j:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	Fn1292(m, b+464, b+64, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
E:
	if g&4398046511104 != 0 {
		C = b + 2576
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
H:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	Fn1292(m, b+2576, b+128, b+112)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	goto e
r:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	Fn2092(m, b+2576, b+304, 108456, 1269216)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	bm = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	Fn1298(m, b+2576, b+288, b+272, b+256, b+240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto B
s:
	ax = Fn1985(m, E, D)
	a = m.M
	o = ax
	goto t
u:
	aA = Fn1985(m, G, F)
	a = m.M
	j = aA
	goto v
b:
	q = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
w:
	if base.F64_ge(d, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	K = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
L:
	q = base.I64_extend_i32_u(K) | -2212217395085312
	goto h
x:
	X = 9221120237041090560
	goto y
l:
	aB = 0
	I = Fn1963(m, aB, 4)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	x = I + aC
	Y = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(d, float64(0))
	if uint64(Y) < 4294967296 {
		goto M
	}
	J = 2
N:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = J
	K = I
	goto L
M:
	J = 1
	goto N
z:
	Z = -2243003720663040
	goto A
}
func Fn72(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, Z, aa, w, q, x, ab, ac, ad, ae, af, y, k, ag, e int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var z, f, ax, ay, az, A, aA, aB, B, C, r, l, aC, aD, aE, i int32
	var n, D, aF, E, aG, s, F, G, aH, aI, H, aJ, aK int32
	var g, I, j, aL, aM, J, K, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, h, a3, a4, a5, a6, L, N, a7, O int64
	var a8, a9, ba, bb, bc, P, Q, R, S, T, o, U, V, bd, t, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, u int64
	var W, p, c, X, bo, d, bp, bq, v float64
	Y = m.G0
	b = Y - 2432
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(Z-(b+352)) < 131073 {
		goto g
	}
	Fn465(m, b+352)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	w = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	W = float64(0)
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = I
	p = W
	c = W
o:
	if x == 72 {
		goto p
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	Fn1299(m, b+2416, b+240)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	J = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = X
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = K
	if J != K {
		goto q
	}
	if base.F64_lt(c, X) != 0 {
		goto h
	}
i:
	if j&-129 != 67 {
		goto j
	}
	e = base.I32_trunc_sat_f64_u(p)
	ah = *(*int32)(unsafe.Add(a, _consts[26]))
	if ah != e {
		goto r
	}
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = ai
r:
	aj = *(*int32)(unsafe.Add(a, _consts[28]))
	if aj != e {
		goto s
	}
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = ak
s:
	al = *(*int32)(unsafe.Add(a, _consts[30]))
	if al != e {
		goto t
	}
	am = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = am
t:
	an = *(*int32)(unsafe.Add(a, _consts[32]))
	if an != e {
		goto u
	}
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = ao
u:
	ap = *(*int32)(unsafe.Add(a, _consts[34]))
	if ap != e {
		goto v
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = aq
v:
	ar = *(*int32)(unsafe.Add(a, _consts[36]))
	if ar != e {
		goto w
	}
	as = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = as
w:
	at = *(*int32)(unsafe.Add(a, _consts[38]))
	if at != e {
		goto x
	}
	au = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = au
x:
	av = *(*int32)(unsafe.Add(a, _consts[40]))
	if av != e {
		goto j
	}
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = aw
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2432
	return
a:
	return
b:
	B = 72
	C = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[5]))))
	r = w * 12
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if uint32(aC) <= uint32(l) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6]))) = l + C
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(l)>>4)))) = uint8(B)
	i = l
z:
	n = q + i
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bb = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	D = b + 80
	d = *(*float64)(unsafe.Add(a, uint32(D)))
	P = *(*int64)(unsafe.Add(a, uint32(D)+8))
	Q = P + -1
	if 3 < uint64(Q) {
		goto c
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto A
	}
	R = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(R) {
		goto B
	}
	S = R
C:
	o = S
k:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	H = aI + i
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	if o == 0 {
		goto D
	}
	U = o
E:
	*(*int64)(unsafe.Add(a, uint32(H+aH)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(i)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	bd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	Fn1223(m, b+2416, b+64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	be = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	if j&4294967167 != 67 {
		goto F
	}
	if t&4294967167 != 67 {
		goto d
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	Fn2068(m, b+2416, b+16, b)
	a = m.M
G:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	u = bn
	v = bq
H:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = v
	j = u
	p = v
	c = base.F64_add(c, float64(1))
	goto o
I:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	f = base.I32_trunc_sat_f64_u(c)
J:
	if 2147483646 < uint32(f) {
		goto m
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ax) <= uint32(f) {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ay) <= uint32(f) {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = *(*int64)(unsafe.Add(a, uint32(q+az+f<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = h
f:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	if base.I32_wrap_i64(N) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(y)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	Fn1086(m, b+288, b+96, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
L:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	goto b
p:
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = base.I32_trunc_sat_f64_u(bo)
	k = q + y
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(c, base.F64_convert_i32_u(ag)) != 0 {
		goto I
	}
	goto i
h:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	if x&-129 != 67 {
		goto M
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	Fn688(m, b+2416, b+160, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	goto b
q:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	ac = Fn2087(m, b+224, b+208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != -1 {
		goto i
	}
	goto h
M:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	Fn1292(m, b+2416, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	goto b
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto N
	}
	z = 0
O:
	f = z
	goto J
N:
	z = -1
	goto O
e:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = L
	goto f
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	Fn1292(m, b+304, b+128, b+112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
K:
	if h&4398046511104 != 0 {
		A = b + 2416
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
y:
	aE = Fn1985(m, C, B)
	a = m.M
	i = aE
	goto z
c:
	o = P<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
A:
	if base.F64_ge(d, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
P:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	G = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
Q:
	o = base.I64_extend_i32_u(G) | -2212217395085312
	goto k
B:
	S = 9221120237041090560
	goto C
n:
	aF = 0
	E = Fn1963(m, aF, 4)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	s = E + aG
	T = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(d, float64(0))
	if uint64(T) < 4294967296 {
		goto R
	}
	F = 2
S:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = F
	G = E
	goto Q
R:
	F = 1
	goto S
D:
	U = -2243003720663040
	goto E
d:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	Fn847(m, b+2416, b+48, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto G
F:
	if j != 1 {
		goto d
	}
	if t != 1 {
		goto d
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+288))
	u = 1
	v = base.F64_add(p, bp)
	goto H
}
func Fn124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aK, b, aL, aM, t, aN, aO, aP, j, aQ, aR, u, J, K, v, k int32
	var aS, aT, aU, aV, g, aW, L, l, N, aX, h, w, aY, c, O, aZ int32
	var P, x, a0, a1, a2, a3, a4, a5, y, a6, a7, a8, n, a9, o, Q int32
	var R, S, ba, bb, T, bc, U, V, bd, be, bf, W, bg, X, Y, z int32
	var p, bh, bi, bj, bk, q, bl, bm, r, Z, aa, ab, s, bn, bo, ac int32
	var bp, bq, d, br, i, A, ad, B, bs, bt, bu, C, D, E, bv, bw int32
	var ae, af, bx, by, bz, bA int32
	var f, ag, bB, bC, F, bD, bE, ah, bF, bG, bH, bI, bJ, ai, e, aj int64
	var ak, al, am, bK, bL, G, bM, bN, an, bO, bP, bQ, bR, bS, ao, ap int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, aq, ar, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, ce, as, at, cf, au, cg, ch, ci, av int64
	var aw, cj, ck, cl, cm, cn, co int64
	var ax, ay, az, aA, H, aB, cp, cq, aC, aD, aE, aF, I, cr, aG, aH float64
	var aI, aJ, cs float64
	aK = m.G0
	b = aK - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(aL-(b+560)) < 131073 {
		goto i
	}
	Fn465(m, b+560)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ag+-1) {
		goto o
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto j
	}
k:
	Fn1983(m, 42, 108104)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bE
	Fn624(m, b+544, b+352)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[5]))))
	v = J * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if uint32(aS) <= uint32(k) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = k + K
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	aU = 72
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(k)>>4)))) = uint8(aU)
	g = k
q:
	aW = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	l = L + g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	N = g + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	base.MemoryFill(m, L+N, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(u+g))) = 0
	aB = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aB
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bH
	Fn1177(m, b+480, b+336, b+320)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	h = b + 464
	w = b + 304
	aY = m.G0
	c = aY - 48
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if O == 6 {
		goto r
	}
	if O != 33 {
		goto s
	}
	aZ = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	cp = *(*float64)(unsafe.Add(a, uint32(w)))
	x = P + base.I32_trunc_sat_f64_u(cp)
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a0 == aZ {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if a1 != 0 {
		goto u
	}
t:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ai
f:
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	Fn1031(m, h, c)
	a = m.M
l:
	m.G0 = c + 48
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(am+-1) {
		goto v
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto m
	}
n:
	Fn1983(m, 42, 107800)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if ag == 0 {
		goto k
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bC
	t = b + 368
	F = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if F != 1 {
		goto w
	}
	az = *(*float64)(unsafe.Add(a, uint32(t)))
	aA = float64(0)
	j = base.F64_gt(az, aA) | base.F64_lt(az, aA)
g:
	if j == 0 {
		goto k
	}
	goto j
w:
	H = *(*float64)(unsafe.Add(a, uint32(t)))
	if F&-129 == 67 {
		aN = 0
		aO = *(*int32)(unsafe.Add(a, _consts[3]))
		aP = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(H))))
		j = base.B2i32(aP != aN)
		goto g
	}
	if F == 4 {
		j = base.F64_ne(H, float64(0))
		goto g
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(H) != 0)
	goto g
p:
	aV = Fn1985(m, K, 72)
	a = m.M
	g = aV
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	cq = *(*float64)(unsafe.Add(a, uint32(w)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+base.I32_trunc_sat_f64_u(cq))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(a5)>>4) & 1)
	goto l
s:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto l
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e = *(*int64)(unsafe.Add(a, uint32(P+a2)))
	if e == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aj
		goto f
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto f
	}
	if e&4398046511104 != 0 {
		Fn1964(m, c+32, e)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto f
m:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bN
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aB
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	Fn1928(m, b+528, b+272, b+256, b+240, b+224)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if o < 6 {
		goto b
	}
	if o&2147483519 == 67 {
		goto b
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Q = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cr) != Q) == Q {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(l3)))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if ap != 1 {
		goto x
	}
	if ao != 1 {
		goto c
	}
	if base.F64_ne(aH, aG) != 0 {
		goto c
	}
b:
	W = b + 480
	bg = 2
	X = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[5]))))
	z = X * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	bh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(bh) <= uint32(p) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = p + Y
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	bj = 7
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(p)>>4)))) = uint8(bj)
	q = p
z:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(q)
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	r = bm + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bg)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	Z = q + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto A
	}
	ab = aa
B:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ab
	cd = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ce
	cs = *(*float64)(unsafe.Add(a, uint32(b)+544))
	s = u + base.I32_trunc_sat_f64_u(cs)
	bn = 7
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(bn)
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 0
	bo = 1
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bo)
	ac = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[42])))
	if ac != 0 {
		goto C
	}
	bp = 0
	bq = m.G0
	d = bq - 32
	m.G0 = d
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	i = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[43])))
	A = Fn2053(m, i, i)
	a = m.M
	ad = i << 3
	if ad == bp {
		goto D
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	bs = *(*int32)(unsafe.Add(a, uint32(B+A)+4))
	base.MemoryCopy(m, B+bs, B+108176, ad)
D:
	if i < 1 {
		goto E
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	C = 108176
	D = bt
	E = bu
F:
	as = *(*int64)(unsafe.Add(a, uint32(E+C)))
	if as&-8796093022208 != -1618481116086272 {
		ae = E
		goto G
	}
	bv = Fn2062(m, base.I32_wrap_i64(as))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(bv)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	cf = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cf
	Fn2059(m, A, D, d)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = bw
G:
	af = D + 1
	if i != af {
		C = C + 8
		D = af
		E = ae
		goto F
	}
E:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(A)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	cg = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	Fn994(m, b+480, b+64, 1064664, b+48)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
H:
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	aw = 4680806816907526144
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	cl = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	Fn1028(m, b+480, b+32, b+16, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
	m.G0 = b + 2608
	return
v:
	if am == 0 {
		goto n
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bL
	y = b + 288
	G = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if G != 1 {
		goto I
	}
	aE = *(*float64)(unsafe.Add(a, uint32(y)))
	aF = float64(0)
	n = base.F64_gt(aE, aF) | base.F64_lt(aE, aF)
h:
	if n == 0 {
		goto n
	}
	goto m
I:
	I = *(*float64)(unsafe.Add(a, uint32(y)))
	if G&-129 == 67 {
		a6 = 0
		a7 = *(*int32)(unsafe.Add(a, _consts[3]))
		a8 = *(*int32)(unsafe.Add(a, uint32(a7+base.I32_trunc_sat_f64_u(I))))
		n = base.B2i32(a8 != a6)
		goto h
	}
	if G == 4 {
		n = base.F64_ne(I, float64(0))
		goto h
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(I) != 0)
	goto h
c:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	Fn2092(m, b+512, b+176, 328, 1245672)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	T = o + -6
	if 27 < uint32(T) {
		goto d
	}
	if int32(1)<<(uint(T)%32)&134217731 == 0 {
		goto d
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	Fn786(m, b+432, b+160)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if ar != 1 {
		goto J
	}
	if aq != 1 {
		goto e
	}
	if base.F64_eq(aI, aJ) != 0 {
		goto d
	}
e:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cc
	goto b
x:
	R = base.I32_wrap_i64(ao)
	S = base.I32_wrap_i64(ap)
	if S&-129 != 67 {
		goto K
	}
	if R&-129 == 67 {
		goto L
	}
K:
	if S != R {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aH) != base.I32_trunc_sat_f64_u(aG) {
		goto c
	}
	goto b
L:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	ba = Fn2075(m, b+208, b+192)
	a = m.M
	if ba != 0 {
		goto b
	}
	goto c
d:
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	Fn786(m, b+416, b+112)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ca
	Fn657(m, b+480, b+96, b+80)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto e
J:
	U = base.I32_wrap_i64(aq)
	V = base.I32_wrap_i64(ar)
	if V&-129 != 67 {
		goto M
	}
	if U&-129 == 67 {
		goto N
	}
M:
	if V != U {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aI) == base.I32_trunc_sat_f64_u(aJ) {
		goto d
	}
	goto e
N:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b4
	bd = Fn2075(m, b+144, b+128)
	a = m.M
	if bd == 0 {
		goto e
	}
	goto d
y:
	bk = Fn1985(m, Y, 7)
	a = m.M
	q = bk
	goto z
A:
	ab = Z
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(ac)
	goto H
}
func Fn129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aO, b, O, P, aP, aQ, aR, Q, R, aS, aT, S, t, u, f, T int32
	var aU, aV, U, aW, V, aX, W, X, Y, h, d, v, w, aY, aZ, a0 int32
	var i, a1, Z, a2, a3, a4, aa, a5, ab, ac, x, j, a6, a7, a8, a9 int32
	var k, ba, bb, l, ad, ae, af, ag, bc, ah, ai, y, n, bd, be, bf int32
	var bg, o, bh, bi, p, aj, ak, al, q, bj, am, bk, bl, e, bm, g int32
	var z, an, A, bn, bo, bp, B, C, D, bq, br, ao, ap, bs, bt, aq int32
	var bu, ar, as, bv, bw, bx, by, bz, bA, E, F, G, bB, bC, bD, at int32
	var bE, bF, bG, au, av, H, aw, ax, bH, I, bI, bJ, bK int32
	var c, bL, bM, J, K, r, ay, bN, bO, az, aA, bP, bQ, bR, bS, bT int64
	var bU, bV, aB, aC, bW, aD, bX, bY, bZ, aE, b0, b1, b2, b3, aF, s int64
	var b4, b5, b6, b7, b8, aG, b9, ca, cb, cc, cd, ce, cf, aH, aI, cg int64
	var ch, ci int64
	var L, aJ, aK, aL, N, aM, cj, ck, aN, cl, cm, cn float64
	_, _, _, _, _ = aR, aT, aU, bB, bJ
	aO = m.G0
	b = aO - 2672
	m.G0 = b
	O = -1
	P = 0
l:
	if O == 1 {
		Y = P
		goto e
	}
	if 33030144 <= uint32(b+608) {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(aP-(b+608)) < 131073 {
		goto f
	}
	Fn465(m, b+608)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	aR = 0
	Q = *(*int32)(unsafe.Add(a, _consts[44]))
	R = Q + 1
	*(*int32)(unsafe.Add(a, _consts[44])) = R
	aS = *(*int32)(unsafe.Add(a, _consts[45]))
	if Q < aS {
		V = R
		goto g
	}
	aT = 0
	S = *(*int32)(unsafe.Add(a, _consts[44]))
	t = *(*int32)(unsafe.Add(a, _consts[45]))
	if S <= t {
		T = t
		goto m
	}
	u = t
n:
	if u != 0 {
		goto o
	}
	f = 8
p:
	if f < S {
		u = f
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = f
	T = f
m:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[46]))
	U = Fn461(m, aV, T*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[46])) = U
	if U != 0 {
		goto q
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = bK + -1
	m.G0 = b + 2672
	return
s:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
	goto h
a:
	bG = int32(m.ExcTag)
	cg = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bG == 0 {
		goto t
	}
	m.ExcPending = 1
u:
	return
e:
	if Y != 0 {
		goto v
	}
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	d = h + l1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = base.I64_extend_i32_u(v) & 255
	if 1 < uint32((v+-1)&255) {
		goto w
	}
	aJ = float64(0)
	if base.F64_gt(L, aJ)|base.F64_lt(L, aJ) != 1 {
		goto b
	}
i:
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aG
	cm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b9
	Fn2092(m, b+576, b+40, 72208, 1065168)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bA == 0 {
		goto s
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	E = b + 24
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if F < 6 {
		goto j
	}
	if F&2147483519 == 67 {
		goto j
	}
	cn = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.B2i32(F != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cn) != 0) != 0 {
		G = E
		goto x
	}
j:
	G = b + 8
x:
	ce = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto h
g:
	aX = *(*int32)(unsafe.Add(a, _consts[46]))
	W = aX + V*164 + -164
	X = b + 316
	if X == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	Y = 0
	goto e
q:
	aW = *(*int32)(unsafe.Add(a, _consts[44]))
	V = aW
	goto g
o:
	f = u << 1
	goto p
y:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = bC + -1
	aH = *(*int64)(unsafe.Add(a, _consts[47]))
	aI = *(*int64)(unsafe.Add(a, _consts[48]))
	bD = *(*int32)(unsafe.Add(a, _consts[3]))
	at = bD + l1
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 0
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(at)+16)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	Fn1981(m, b+296)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto r
b:
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	aM = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aM
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = h + a1
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ay
	cj = *(*float64)(unsafe.Add(a, uint32(Z)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	bN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	bO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	Fn1291(m, b+528, b+264, b+248, b+232)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	bP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn1292(m, b+512, b+216, b+200)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bU
	Fn1292(m, b+496, b+184, b+168)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aa = b + 384
	a5 = 2
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[5]))))
	x = ab * 12
	j = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(a6) <= uint32(j) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = j + ac
	a7 = *(*int32)(unsafe.Add(a, _consts[8]))
	a8 = 7
	*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(j)>>4)))) = uint8(a8)
	k = j
A:
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(k)
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	l = bb + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(a5)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ba)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	ad = k + 16
	ae = 2147483647
	if uint32(ad) < uint32(ae) {
		goto B
	}
	af = ae
C:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = af
	bV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ag = b + 480
	bc = 2
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[5]))))
	y = ah * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	if uint32(bd) <= uint32(n) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6]))) = n + ai
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	bf = 7
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(n)>>4)))) = uint8(bf)
	o = n
E:
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_convert_i32_u(o)
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	p = bi + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(bc)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bh)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	aj = o + 16
	ak = 2147483647
	if uint32(aj) < uint32(ak) {
		goto F
	}
	al = ak
G:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = al
	aN = *(*float64)(unsafe.Add(a, uint32(b)+480))
	q = h + base.I32_trunc_sat_f64_u(aN)
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = ck
	bj = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bj)
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	if am != 0 {
		goto H
	}
	bk = 0
	bl = m.G0
	e = bl - 32
	m.G0 = e
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	g = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[50])))
	z = Fn2053(m, g, g)
	a = m.M
	an = g << 3
	if an == bk {
		goto I
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	bn = *(*int32)(unsafe.Add(a, uint32(A+z)+4))
	base.MemoryCopy(m, A+bn, A+72344, an)
I:
	if g < 1 {
		goto J
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	B = 72344
	C = bo
	D = bp
K:
	aB = *(*int64)(unsafe.Add(a, uint32(D+B)))
	if aB&-8796093022208 != -1618481116086272 {
		ao = D
		goto L
	}
	bq = Fn2062(m, base.I32_wrap_i64(aB))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bq)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aC
	bW = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bW
	Fn2059(m, z, C, e)
	a = m.M
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = br
L:
	ap = C + 1
	if g != ap {
		B = B + 8
		C = ap
		D = ao
		goto K
	}
J:
	m.G0 = e + 32
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(z)
	bX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn994(m, b+352, b+152, 1052208, b+136)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
M:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	aE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aE)
	if uint32(base.I32_wrap_i64(aE)) < 3 {
		goto c
	}
	bt = 0
	aq = *(*int32)(unsafe.Add(a, _consts[51]))
	if aq == bt {
		goto c
	}
	if uint32(l1) < uint32(aq) {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, _consts[52]))
	ar = int32(uint32(l1) >> 5)
	as = bu + ar&134217472 + ar&224
	b0 = *(*int64)(unsafe.Add(a, uint32(as)))
	b1 = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if b0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(b1^-1) == 0 {
		goto c
	}
N:
	bv = *(*int32)(unsafe.Add(a, _consts[53]))
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(l1)>>9)))) = uint8(bw)
c:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b3
	Fn2092(m, b+464, b+120, 72208, 1052280)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	cl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = cl
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn1298(m, b+336, b+104, b+88, b+72, b+56)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto i
w:
	if v&255 == 0 {
		goto b
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	w = b + 280
	J = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if J != 1 {
		goto O
	}
	aK = *(*float64)(unsafe.Add(a, uint32(w)))
	aL = float64(0)
	i = base.F64_gt(aK, aL) | base.F64_lt(aK, aL)
d:
	if i != 0 {
		goto i
	}
	goto b
O:
	N = *(*float64)(unsafe.Add(a, uint32(w)))
	if J&-129 == 67 {
		aY = 0
		aZ = *(*int32)(unsafe.Add(a, _consts[3]))
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ+base.I32_trunc_sat_f64_u(N))))
		i = base.B2i32(a0 != aY)
		goto d
	}
	if J == 4 {
		i = base.F64_ne(N, float64(0))
		goto d
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto d
z:
	a9 = Fn1985(m, ac, 7)
	a = m.M
	k = a9
	goto A
B:
	af = ad
	goto C
D:
	bg = Fn1985(m, ai, 7)
	a = m.M
	o = bg
	goto E
F:
	al = aj
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(am)
	goto M
t:
	au = int32(cg)
	m.G0 = b
	av = *(*int32)(unsafe.Add(a, uint32(au+4)))
	H = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = b + 316
	ax = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ax == 0 {
		goto k
	}
	if aw == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if bH == aw {
		goto P
	}
	I = 0
Q:
	if I != 0 {
		goto R
	}
	Fn23(m, H, av)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	O = I
	P = av
	goto l
k:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	I = ax
	goto Q
}
func Fn150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, b, Q, R, h, d, S, T, U, V, W, X, i, q, e, r int32
	var j, Y, Z, aa, s, ab, ac, ad, ae, af, k, ag, ah, ai, aj, ak int32
	var al, am int32
	var g, an, ao, ap, aq, ar, as, at, t, au, av, u, v, aw, ax, ay int64
	var az, f, aA, l, w, aB, aC, n, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, x, y, aX, aY int64
	var aZ, z, A, o, B, C, a0, D, E, F, a1, a2, a3, a4, G int64
	var a5, c, H, I, J, K, a6, L, a7, p, N, a8, O float64
	P = m.G0
	b = P - 2608
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(Q-(b+528)) < 131073 {
		goto d
	}
	Fn465(m, b+528)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	d = h + l1
	an = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	a5 = *(*float64)(unsafe.Add(a, uint32(d)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a5
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	Fn2092(m, b+496, b+336, 72792, 1093032)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	Fn236(m, b+2592, l1, b+320, b+304)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = float64(0)
i:
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	H = *(*float64)(unsafe.Add(a, uint32(d)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = H
	if t != 72 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(H))))
	J = base.F64_convert_i32_u(U)
k:
	if base.F64_lt(c, J) != 0 {
		goto e
	}
l:
	N = *(*float64)(unsafe.Add(a, uint32(d)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = N
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = base.I64_extend_i32_u(k)
	if k == 72 {
		goto m
	}
	if k == 0 {
		goto n
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	Fn718(m, b+2592, b+192, 304, b+176, 1093104, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	O = a8
	D = aZ
o:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = O
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aj == 0 {
		goto p
	}
	E = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	Fn718(m, b+2592, b+160, 88336, b+144, 1093176, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto q
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
r:
	m.G0 = b + 2608
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = c
	K = *(*float64)(unsafe.Add(a, uint32(d)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = K
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = base.I64_extend_i32_u(i)
	if i != 72 {
		goto s
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto f
	}
	e = base.I32_trunc_sat_f64_u(c)
t:
	if 2147483646 < uint32(e) {
		goto g
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto g
	}
	r = base.I32_trunc_sat_f64_u(K)
	j = h + r
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(Y) <= uint32(e) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(Z) <= uint32(e) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+aa+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto u
	}
	n = 1
	p = base.F64_reinterpret_i64(f)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = p
c:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn143(m, b+2592, l1, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto i
v:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	W = Fn2087(m, b+272, b+256)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != -1 {
		goto l
	}
	goto e
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn1299(m, b+2592, b+288)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = I
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = v
	if u != v {
		goto v
	}
	J = I
	goto k
s:
	if i&127 != 67 {
		goto w
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	Fn688(m, b+2592, b+96, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	goto c
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto x
	}
	q = 0
y:
	e = q
	goto t
x:
	q = -1
	goto y
g:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	Fn1292(m, b+448, b+64, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(r)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	aB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn1086(m, b+2592, b+32, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	n = aC
	p = a7
	goto h
u:
	if f&4398046511104 == 0 {
		goto z
	}
	s = b + 2592
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	l = aA
	L = a6
A:
	if base.I32_wrap_i64(l) != 0 {
		n = l
		p = L
		goto h
	}
	goto b
z:
	l = int64(uint64(f)>>43) & 255
	L = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto A
w:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	Fn1292(m, b+2592, b+128, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aS
	goto c
n:
	Fn1983(m, 42, 72808)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(N))
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	Fn700(m, b+2592, b+240, b+224, b+208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	O = float64(0)
	D = o
	goto o
p:
	Fn1983(m, 42, 72808)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto r
}
func Fn168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, b, ak, al, B, d, h, am, i, r, an, C, D, E, ao, ap int32
	var F, j, aq, k, s, ar, G, H, I, as, at, au, t, av, aw, ax int32
	var l, ay, az, aA, J, K, L, u, n, aB, aC, aD, g, o, N, aE int32
	var O, aF, v, P, Q, aG, aH, R, aI, aJ, aK, aL int32
	var c, aM, aN, aO, aP, w, aQ, aR, aS, aT, aU, aV, aW, aX, aY, x int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, S, a7, a8, y, a9, ba, T, U int64
	var V, bb, bc, W, z, bd, be, bf, bg, bh, bi, X, Y, Z, aa, ab int64
	var p, ac, f, ad, bj, bk, bl, bm, bn, q, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, ae, af, ag, ah, A, bz, ai, e float64
	aj = m.G0
	b = aj - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(ak-(b+448)) < 131073 {
		goto d
	}
	Fn465(m, b+448)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	B = 0
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	bs = *(*float64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aM == 7 {
		goto p
	}
	h = B
q:
	if h == 0 {
		i = B
		goto r
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = am
r:
	if i == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[54])))
	if int32(uint32(r)>>16) != i {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	C = d + an
	D = r & 65535
	E = D << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	bt = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bt
s:
	w = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	if w == 0 {
		goto f
	}
	if w != 7 {
		goto t
	}
	bu = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(bu) == 0 {
		goto f
	}
t:
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	Fn2092(m, b+416, b+256, 73256, 1246032)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	F = 0
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aV == 7 {
		goto u
	}
	j = F
v:
	if j == 0 {
		k = F
		goto w
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aq
w:
	if k == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[55])))
	if int32(uint32(s)>>16) != k {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	G = d + ar
	H = s & 65535
	I = H << 3
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	bw = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bw
x:
	x = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	if x == 0 {
		goto h
	}
	if x != 7 {
		goto y
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		goto h
	}
y:
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	Fn2092(m, b+368, b+224, 89424, 1246176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	Fn2092(m, b+368, b+208, 74728, 1246248)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	by = *(*float64)(unsafe.Add(a, uint32(b)+368))
	S = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(S+-1) {
		goto z
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+432))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	*(*float64)(unsafe.Add(a, uint32(l0))) = by
A:
	m.G0 = b + 2496
	return
a:
	return
p:
	h = base.I32_trunc_sat_f64_u(bs)
	goto q
e:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	Fn716(m, b+368, b+272, 88336, 1245960)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto s
h:
	Fn1983(m, 42, 108048)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1983(m, 42, 108048)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j = base.I32_trunc_sat_f64_u(bv)
	goto v
g:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	Fn716(m, b+368, b+240, 72792, 1246104)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto x
i:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	Fn2092(m, b+400, b+176, 107992, 1246320)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if T == 0 {
		goto B
	}
	if T != 7 {
		goto k
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(bz) != 0 {
		goto k
	}
B:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = U
l:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	Fn2092(m, b+368, b+128, 107992, 1246392)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	J = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	K = 72
	L = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[5]))))
	u = J * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if uint32(aB) <= uint32(n) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = n + L
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(n)>>4)))) = uint8(K)
	g = n
D:
	o = d + g
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	bh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	N = b + 112
	e = *(*float64)(unsafe.Add(a, uint32(N)))
	X = *(*int64)(unsafe.Add(a, uint32(N)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto b
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto E
	}
	Z = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(Z) {
		goto F
	}
	aa = Z
G:
	p = aa
m:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	R = aH + g
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	if p == 0 {
		goto H
	}
	ac = p
I:
	*(*int64)(unsafe.Add(a, uint32(R+aG)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(g)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	bj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	bl = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	Fn750(m, b+368, b+96, b+80, b+64, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
n:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	bo = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	bq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn1291(m, l0, b+32, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto A
z:
	if S == 0 {
		goto j
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	t = b + 192
	y = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if y != 1 {
		goto J
	}
	ag = *(*float64)(unsafe.Add(a, uint32(t)))
	ah = float64(0)
	l = base.F64_gt(ag, ah) | base.F64_lt(ag, ah)
c:
	if l == 0 {
		goto j
	}
	goto i
J:
	A = *(*float64)(unsafe.Add(a, uint32(t)))
	if y&-129 == 67 {
		av = 0
		aw = *(*int32)(unsafe.Add(a, _consts[3]))
		ax = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(A))))
		l = base.B2i32(ax != av)
		goto c
	}
	if y == 4 {
		l = base.F64_ne(A, float64(0))
		goto c
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto c
k:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	W = 4682164713767829504
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	Fn647(m, b+384, b+160, b+144)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	ai = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ai
	if z == 0 {
		goto l
	}
	if z != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(ai) != 0 {
		goto n
	}
	goto l
C:
	aD = Fn1985(m, L, K)
	a = m.M
	g = aD
	goto D
b:
	p = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
E:
	if base.F64_ge(e, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	Q = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
L:
	p = base.I64_extend_i32_u(Q) | -2212217395085312
	goto m
F:
	aa = 9221120237041090560
	goto G
o:
	aE = 0
	O = Fn1963(m, aE, 4)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	v = O + aF
	ab = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(e, float64(0))
	if uint64(ab) < 4294967296 {
		goto M
	}
	P = 2
N:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = P
	Q = O
	goto L
M:
	P = 1
	goto N
H:
	ac = -2243003720663040
	goto I
}
func Fn208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bi, b, bj, bk, bl, bm, Z, aa, bn, ab, bo, ac, bp, ad, ae, bq int32
	var af, ag, C, p, br, bs, bt, bu, q, bv, bw, r, ah, ai, aj, k int32
	var ak, i, bx, by, bz, al, bA, bB, f, bC, l, D, am, E, bD, bE int32
	var bF, F, G, H, bG, bH, an, ao, bI, ap, bJ, aq, ar, I, s, bK int32
	var bL, bM, bN, t, bO, bP, u, as, at, au, av, v, aw, ax, bQ, bR int32
	var g, bS, n, J, ay, K, bT, bU, bV, L, N, O, bW, bX, az, aA int32
	var bY, o, P, bZ, c, aB, b0, aC, Q, b1, b2, b3, b4, b5, b6, R int32
	var b7, b8, b9, w, aD, ca, aE, aF, S, x, cb, cc, cd, ce, y, cf int32
	var cg, z, aG, aH, aI, ch, ci, cj, aJ, ck, T, aK, aL, cl, aM, cm int32
	var U, aN, aO, cn, A, co, cp, cq, cr, cs, ct int32
	var h, cu, cv, cw, aP, aQ, cx, aR, cy, cz, cA, aS, aT, aU, cB, aV int64
	var cC, cD, cE, cF, cG, aW, j, aX, aY, aZ, a0, cH, cI, V, cJ, cK int64
	var cL, cM, cN, cO, a1, a2, a3, a4, W, a5, a6, a7, a8, a9, X, ba int64
	var bb, cP, cQ, cR, cS, cT, cU, cV, B, bc, cW, cX, cY, cZ, c0, bd int64
	var c1, d, e, c2, c3, be, bf, bg, bh, Y, c4, c5 float64
	bi = m.G0
	b = bi - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(bj-(b+480)) < 131073 {
		goto f
	}
	Fn465(m, b+480)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	cu = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	cv = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cv
	Fn2092(m, b+432, b+272, 106192, 1240560)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cw
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c1
	bm = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = Fn1963(m, bm, 6)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = aa + bn
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z + 349
	bo = 0
	ac = Fn1963(m, bo, 6)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = ac + bp
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z + 350
	ae = b + 432
	bq = 3
	af = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[5]))))
	C = af * 12
	p = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	br = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	if uint32(br) <= uint32(p) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6]))) = p + ag
	bs = *(*int32)(unsafe.Add(a, _consts[8]))
	bt = 7
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(p)>>4)))) = uint8(bt)
	q = p
o:
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_convert_i32_u(q)
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[3]))
	r = bw + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bq)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bv)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	ah = q + 16
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto p
	}
	aj = ai
q:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	d = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ak = base.I32_trunc_sat_f64_u(d)
	i = k + ak
	bx = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bx)
	by = 1542
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(by)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4682035521151565824
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(aa)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = base.F64_convert_i32_u(ac)
	bz = 3
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bz)
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	if al != 0 {
		goto r
	}
	bA = 0
	bB = m.G0
	f = bB - 32
	m.G0 = f
	bC = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[58])))
	D = Fn2053(m, l, l)
	a = m.M
	am = l << 3
	if am == bA {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	bD = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	base.MemoryCopy(m, E+bD, E+106664, am)
s:
	if l < 1 {
		goto t
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	F = 106664
	G = bE
	H = bF
u:
	aP = *(*int64)(unsafe.Add(a, uint32(H+F)))
	if aP&-8796093022208 != -1618481116086272 {
		an = H
		goto v
	}
	bG = Fn2062(m, base.I32_wrap_i64(aP))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bG)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aQ
	cx = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cx
	Fn2059(m, D, G, f)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, _consts[3]))
	an = bH
v:
	ao = G + 1
	if l != ao {
		F = F + 8
		G = ao
		H = an
		goto u
	}
t:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(D)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	cy = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cA
	Fn994(m, b+352, b+256, 1063152, b+240)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
w:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	ap = b + 416
	bJ = 2
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[5]))))
	I = aq * 12
	s = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	bK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	if uint32(bK) <= uint32(s) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6]))) = s + ar
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	bM = 7
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(s)>>4)))) = uint8(bM)
	t = s
y:
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_convert_i32_u(t)
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[3]))
	u = bP + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(bJ)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bO)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	as = t + 16
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto z
	}
	au = at
A:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = au
	e = *(*float64)(unsafe.Add(a, uint32(b)+416))
	av = base.I32_trunc_sat_f64_u(e)
	v = k + av
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	if ax != 0 {
		goto B
	}
	bQ = 0
	bR = m.G0
	g = bR - 32
	m.G0 = g
	bS = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[59])))
	J = Fn2053(m, n, n)
	a = m.M
	ay = n << 3
	if ay == bQ {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	bT = *(*int32)(unsafe.Add(a, uint32(K+J)+4))
	base.MemoryCopy(m, K+bT, K+106704, ay)
C:
	if n < 1 {
		goto D
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[3]))
	L = 106704
	N = bU
	O = bV
E:
	aT = *(*int64)(unsafe.Add(a, uint32(O+L)))
	if aT&-8796093022208 != -1618481116086272 {
		az = O
		goto F
	}
	bW = Fn2062(m, base.I32_wrap_i64(aT))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bW)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aU
	cB = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = cB
	Fn2059(m, J, N, g)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, _consts[3]))
	az = bX
F:
	aA = N + 1
	if n != aA {
		L = L + 8
		N = aA
		O = az
		goto E
	}
D:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(J)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	cC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cE
	Fn994(m, b+352, b+224, 1063224, b+208)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
G:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cG
	o = b + 320
	P = b + 192
	bZ = m.G0
	c = bZ - 48
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aB == 6 {
		goto H
	}
	if aB != 33 {
		goto I
	}
	b0 = 0
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	c2 = *(*float64)(unsafe.Add(a, uint32(P)))
	Q = aC + base.I32_trunc_sat_f64_u(c2)
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if b1 == b0 {
		goto J
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if b2 != 0 {
		goto K
	}
J:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aW
b:
	aY = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	Fn1031(m, o, c)
	a = m.M
g:
	m.G0 = c + 48
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(a0+-1) {
		goto L
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+320))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto h
	}
i:
	Fn1983(m, 42, 73352)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	bu = Fn1985(m, ag, 7)
	a = m.M
	q = bu
	goto o
p:
	aj = ah
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(al)
	goto w
x:
	bN = Fn1985(m, ar, 7)
	a = m.M
	t = bN
	goto y
z:
	au = as
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(ax)
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	c3 = *(*float64)(unsafe.Add(a, uint32(P)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+base.I32_trunc_sat_f64_u(c3))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(b6)>>4) & 1)
	goto g
I:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto g
K:
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j = *(*int64)(unsafe.Add(a, uint32(aC+b3)))
	if j == 0 {
		aX = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aX
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aX
		goto b
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		goto b
	}
	if j&4398046511104 != 0 {
		Fn1964(m, c+32, j)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto b
h:
	aD = b + 400
	ca = 4
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[5]))))
	S = aE * 12
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	cb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	if uint32(cb) <= uint32(x) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))) = x + aF
	cc = *(*int32)(unsafe.Add(a, _consts[8]))
	cd = 7
	*(*uint8)(unsafe.Add(a, uint32(cc+int32(uint32(x)>>4)))) = uint8(cd)
	y = x
N:
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_convert_i32_u(y)
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	z = cg + y
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(ca)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(cf)
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 65536
	aG = y + 16
	aH = 2147483647
	if uint32(aG) < uint32(aH) {
		goto O
	}
	aI = aH
P:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cK
	Fn2092(m, b+384, b+160, 328, 1240704)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cO
	Fn672(m, b+352, b+144, b+128)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a1 = aS + -1
	if 3 < uint64(a1) {
		goto c
	}
	switch base.I32_wrap_i64(a1) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto Q
	}
	a2 = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(a2) {
		goto R
	}
	a3 = a2
S:
	W = a3
j:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	a6 = a5 + -1
	if 3 < uint64(a6) {
		goto d
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto T
	}
	a7 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(a7) {
		goto U
	}
	a8 = a7
V:
	X = a8
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	ba = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	cP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	Fn1327(m, b+464, b+112, b+96, b+80, 2, b+304)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	A = k + l1
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(A)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cR
	c4 = *(*float64)(unsafe.Add(a, uint32(A)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c4
	co = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if co == 0 {
		goto W
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	Fn718(m, b+352, b+64, 106712, b+48, 1240776, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(A)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c5
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(A)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	cW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	Fn1291(m, b+352, b+32, b+16, b)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cr == 0 {
		goto X
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
Y:
	m.G0 = b + 2528
	return
L:
	if a0 == 0 {
		goto i
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cI
	R = b + 176
	V = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if V != 1 {
		goto Z
	}
	bg = *(*float64)(unsafe.Add(a, uint32(R)))
	bh = float64(0)
	w = base.F64_gt(bg, bh) | base.F64_lt(bg, bh)
e:
	if w == 0 {
		goto i
	}
	goto h
Z:
	Y = *(*float64)(unsafe.Add(a, uint32(R)))
	if V&-129 == 67 {
		b7 = 0
		b8 = *(*int32)(unsafe.Add(a, _consts[3]))
		b9 = *(*int32)(unsafe.Add(a, uint32(b8+base.I32_trunc_sat_f64_u(Y))))
		w = base.B2i32(b9 != b7)
		goto e
	}
	if V == 4 {
		w = base.F64_ne(Y, float64(0))
		goto e
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0)
	goto e
M:
	ce = Fn1985(m, aF, 7)
	a = m.M
	y = ce
	goto N
O:
	aI = aG
	goto P
c:
	W = aS<<43 | base.I64_extend_i32_u(ak) | -2251799813685248
	goto j
Q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
aa:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	aL = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
ab:
	W = base.I64_extend_i32_u(aL) | -2212217395085312
	goto j
R:
	a3 = 9221120237041090560
	goto S
l:
	cj = 0
	aJ = Fn1963(m, cj, 4)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, _consts[3]))
	T = aJ + ck
	a4 = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(T))) = base.F64_lt(d, float64(0))
	if uint64(a4) < 4294967296 {
		goto ac
	}
	aK = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aK
	aL = aJ
	goto ab
ac:
	aK = 1
	goto ad
d:
	X = a5<<43 | base.I64_extend_i32_u(av) | -2251799813685248
	goto k
T:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
ae:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	aO = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
af:
	X = base.I64_extend_i32_u(aO) | -2212217395085312
	goto k
U:
	a8 = 9221120237041090560
	goto V
m:
	cl = 0
	aM = Fn1963(m, cl, 4)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, _consts[3]))
	U = aM + cm
	a9 = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(e, float64(0))
	if uint64(a9) < 4294967296 {
		goto ag
	}
	aN = 2
ah:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aN
	aO = aM
	goto af
ag:
	aN = 1
	goto ah
W:
	Fn1983(m, 42, 72808)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto Y
}
func Fn212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, b, ai, aj, o, ak, p, al, am, v, e, w, an, ao, x, ap int32
	var aq, ar, as, y, at, au, d, z, q, av, aw, ax, ay, az, aA, A int32
	var aB, aC, aD, B, C, r, i, aE, aF, aG, aH, h, D, aI, j, E int32
	var aJ, F, aK, s, G, H, aL, aM, I, aN, aO, aP, aQ, aR, aS int32
	var c, aT, aU, aV, aW, aX, aY, aZ, J, a0, a1, a2, t, K, k, L int64
	var N, a3, a4, O, P, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, Q int64
	var R, g, S, bf, bg, bh, bi, T, bj, U, V, bk, bl, bm, bn, bo int64
	var bp, W, X, Y, Z, aa, l, ab, bq, br, u, bs, bt, ac, ad, ae int64
	var af, bu, bv, n, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, f, ag float64
	_, _, _ = al, at, ay
	ah = m.G0
	b = ah - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(ai-(b+656)) < 131073 {
		goto e
	}
	Fn465(m, b+656)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	o = base.I32_wrap_i64(aT)
	if uint32(o+-80) < 12 {
		k = c
		goto c
	}
	if o == 72 {
		k = 0
		goto c
	}
	if o == 195 {
		k = 0
		goto c
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	Fn694(m, b+640, b+368)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	p = b + 352
	al = 0
	am = m.G0
	v = 48
	e = am - v
	m.G0 = e
	bI = *(*float64)(unsafe.Add(a, uint32(p)))
	aY = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aZ
	w = base.I32_trunc_sat_f64_u(bI)
	Fn2059(m, w, 4, e+16)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[44]))
	ao = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(an - ao)
	J = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = J
	a0 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = a0
	Fn2059(m, w, 5, e)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, _consts[60])) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, _consts[61])) = a2
	m.G0 = e + v
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+640))
	x = base.I32_trunc_sat_f64_u(bJ)
	t = *(*int64)(unsafe.Add(a, uint32(b)+648))
	K = t & 4294967295
	if K != 0 {
		goto f
	}
	if x != 0 {
		goto f
	}
	k = t
c:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	Fn1292(m, b+608, b+304, b+288)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = P
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	Fn1292(m, b+592, b+272, b+256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	y = 0
	Q = k
j:
	if Q != 0 {
		goto k
	}
	if y == 0 {
		goto l
	}
k:
	at = 0
	au = m.G0
	d = au - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	bK = *(*float64)(unsafe.Add(a, _consts[61]))
	q = z + base.I32_trunc_sat_f64_u(bK)
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(av) < 5 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 4 < uint32(aw) {
		goto n
	}
m:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(d))) = R
b:
	ay = 0
	bf = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[60])) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[61])) = bg
	m.G0 = d + 16
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	Fn841(m, b+448, b+240)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
l:
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	A = aA + l1
	bL = *(*float64)(unsafe.Add(a, uint32(A)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bL
	T = int64(*(*uint8)(unsafe.Add(a, uint32(A)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	bj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	Fn2092(m, b+544, b+224, 75712, 1246464)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	bk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	Fn1291(m, b+576, b+208, b+192, b+176)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 2
	B = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[5]))))
	r = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if uint32(aE) <= uint32(i) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6]))) = i + C
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	aG = 72
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(i)>>4)))) = uint8(aG)
	h = i
p:
	D = 0
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	j = aI + h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	bo = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	E = b + 160
	f = *(*float64)(unsafe.Add(a, uint32(E)))
	W = *(*int64)(unsafe.Add(a, uint32(E)+8))
	X = W + -1
	if 3 < uint64(X) {
		goto d
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	Y = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(Y) {
		goto r
	}
	Z = Y
s:
	l = Z
g:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	I = aM + h
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	if l == 0 {
		goto t
	}
	ab = l
u:
	*(*int64)(unsafe.Add(a, uint32(I+aL)+16)) = ab
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn2092(m, b+448, b+144, 75032, 1246536)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	ag = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ag
	if u == 0 {
		goto v
	}
	if u != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(ag) != 0 {
		goto h
	}
v:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	ac = 4678821098907762688
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	bu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	Fn757(m, b+528, b+128, b+112, b+96)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	by = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	Fn1291(m, b+512, b+80, b+64, b+48)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aQ == 0 {
		goto w
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	Fn718(m, b+496, b+32, 75032, b+16, 1246608, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
h:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	Fn2059(m, h, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	m.G0 = b + 2704
	return
a:
	return
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	Fn1126(m, b+608, b+336)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	Fn1126(m, b+592, b+320)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = base.B2i32(K == 0) | base.B2i32(x != 0)
	Q = t
	goto j
n:
	ax = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(z+ax)+32))
	if g == 0 {
		S = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
		*(*int64)(unsafe.Add(a, uint32(d))) = S
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = g
		goto b
	}
	if g&4398046511104 != 0 {
		Fn1964(m, d, g)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
o:
	aH = Fn1985(m, C, 72)
	a = m.M
	h = aH
	goto p
d:
	l = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
q:
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	H = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
y:
	l = base.I64_extend_i32_u(H) | -2212217395085312
	goto g
r:
	Z = 9221120237041090560
	goto s
i:
	aJ = 0
	F = Fn1963(m, aJ, 4)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	s = F + aK
	aa = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(f, float64(0))
	if uint64(aa) < 4294967296 {
		goto z
	}
	G = 2
A:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = G
	H = F
	goto y
z:
	G = 1
	goto A
t:
	ab = -2243003720663040
	goto u
w:
	Fn1983(m, 42, 72808)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn226(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var as, b, at, au, w, f, av, aw, ax, ay, az, p, aA, aB, aC, j int32
	var q, aD, aE, aF, aG, aH, aI, aJ, x, y, z, r, k, aK, aL, aM int32
	var h, l, A, aN, B, aO, s, C, D, aP, aQ, E, F, aR, G, aS int32
	var t, H, I, aT, J, aU, aV, aW int32
	var i, K, aX, aY, aZ, L, a0, a1, a2, a3, N, O, a4, a5, a6, a7 int64
	var a8, a9, P, ba, bb, u, Q, R, bc, bd, be, bf, S, T, bg, bh int64
	var U, bi, bj, bk, bl, bm, bn, bo, bp, bq, V, br, bs, bt, bu, bv int64
	var W, X, Y, Z, aa, ab, ac, n, ad, bw, bx, ae, af, ag, ah, ai int64
	var o, aj, g, ak, al, am, by, c, bz, bA, bB, bC int64
	var bD, bE, an, bF, ao, ap, aq, ar, v, bG, bH, bI, d, e float64
	as = m.G0
	b = as - 4896
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(at-(b+768)) < 131073 {
		goto g
	}
	Fn465(m, b+768)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	f = w + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(f)+800)))
	bD = *(*float64)(unsafe.Add(a, uint32(f)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	aX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aZ
	Fn1289(m, l0, b+480, b+464)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw != 0 {
		goto b
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(bE) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	an = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = an
	L = int64(*(*uint8)(unsafe.Add(a, uint32(f)+816)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	bF = *(*float64)(unsafe.Add(a, uint32(f)+808))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bF
	if L != 9 {
		goto o
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	Fn827(m, b+720, b+384, b+368)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
p:
	P = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(P+-1) {
		goto q
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto h
	}
i:
	x = 72
	y = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[5]))))
	r = y * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if uint32(aK) <= uint32(k) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6]))) = k + z
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(k)>>4)))) = uint8(x)
	h = k
s:
	l = w + h
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	W = 4634274385308418048
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	A = b + 160
	d = *(*float64)(unsafe.Add(a, uint32(A)))
	Y = *(*int64)(unsafe.Add(a, uint32(A)+8))
	Z = Y + -1
	if 3 < uint64(Z) {
		goto c
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	aa = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aa) {
		goto u
	}
	ab = aa
v:
	n = ab
j:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	E = aQ + h
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	if n == 0 {
		goto w
	}
	ad = n
x:
	*(*int64)(unsafe.Add(a, uint32(E+aP)+16)) = ad
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	F = b + 144
	e = *(*float64)(unsafe.Add(a, uint32(F)))
	ae = *(*int64)(unsafe.Add(a, uint32(F)+8))
	af = ae + -1
	if 3 < uint64(af) {
		goto d
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto y
	}
	ag = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ag) {
		goto z
	}
	ah = ag
A:
	o = ah
k:
	aT = *(*int32)(unsafe.Add(a, _consts[3]))
	J = aT + h
	*(*int32)(unsafe.Add(a, uint32(J))) = 2
	if o == 0 {
		goto B
	}
	aj = o
C:
	*(*int64)(unsafe.Add(a, uint32(J+8)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	ak = 4634274385308418048
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(h)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	by = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	Fn232(m, b+704, b+128, b+112, b+96, b+80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	bz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	Fn742(m, b+592, b+64, b+48, b+32, b+16)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	Fn1981(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 4896
	return
o:
	N = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	Fn2092(m, b+688, b+448, 46184, 1251216)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a9
	Fn1291(m, b+720, b+432, b+416, b+400)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto p
h:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q < 6 {
		goto e
	}
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bG) == 0) != 0 {
		goto e
	}
	if q|128 == 195 {
		goto e
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	R = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = R
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	Fn651(m, b+752, b+336, b+320)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
D:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	T = 4680641890163359744
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	bg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	Fn888(m, b+736, b+304, b+288)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2848) {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(aF-(b+2848)) < 131073 {
		goto l
	}
	Fn465(m, b+2848)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
l:
	bH = *(*float64)(unsafe.Add(a, uint32(f)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = bH
	U = int64(*(*uint8)(unsafe.Add(a, uint32(f)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	Fn2092(m, b+2816, b+272, 86240, 1089360)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	Fn1291(m, b+496, b+256, b+240, b+224)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = an
	V = int64(*(*uint8)(unsafe.Add(a, uint32(f)+800)))
	bI = *(*float64)(unsafe.Add(a, uint32(f)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	br = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	Fn1296(m, b+2848, b+208, b+192, b+176)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
q:
	if P == 0 {
		goto i
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bb
	p = b + 352
	u = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if u != 1 {
		goto E
	}
	aq = *(*float64)(unsafe.Add(a, uint32(p)))
	ar = float64(0)
	j = base.F64_gt(aq, ar) | base.F64_lt(aq, ar)
f:
	if j == 0 {
		goto i
	}
	goto h
E:
	v = *(*float64)(unsafe.Add(a, uint32(p)))
	if u&-129 == 67 {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[3]))
		aC = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(v))))
		j = base.B2i32(aC != aA)
		goto f
	}
	if u == 4 {
		j = base.F64_ne(v, float64(0))
		goto f
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(v) != 0)
	goto f
e:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bf
	goto D
r:
	aM = Fn1985(m, z, x)
	a = m.M
	h = aM
	goto s
c:
	n = Y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
t:
	if base.F64_ge(d, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
F:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	D = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
G:
	n = base.I64_extend_i32_u(D) | -2212217395085312
	goto j
u:
	ab = 9221120237041090560
	goto v
m:
	aN = 0
	B = Fn1963(m, aN, 4)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	s = B + aO
	ac = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(d, float64(0))
	if uint64(ac) < 4294967296 {
		goto H
	}
	C = 2
I:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	D = B
	goto G
H:
	C = 1
	goto I
w:
	ad = -2243003720663040
	goto x
d:
	o = ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
y:
	if base.F64_ge(e, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
J:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	I = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
K:
	o = base.I64_extend_i32_u(I) | -2212217395085312
	goto k
z:
	ah = 9221120237041090560
	goto A
n:
	aR = 0
	G = Fn1963(m, aR, 4)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	t = G + aS
	ai = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(ai) < 4294967296 {
		goto L
	}
	H = 2
M:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	I = G
	goto K
L:
	H = 1
	goto M
B:
	aj = -2243003720663040
	goto C
}
func Fn243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var V, b, W, X, Y, Z, aa, ab, ac, ad, ae, q, r, af, ag, ah int32
	var ai, aj, s, ak, al, am, t, u, v, l, i, an, ao, ap, h, j int32
	var w, aq, x, ar, n, y, z, as, at, A, au, av, aw, ax, ay, az int32
	var aA, B, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, o, C, aN, aO, aP, aQ int64
	var aR, aS, p, aT, D, aU, aV, aW, aX, e, aY, aZ, a0, a1, a2, a3 int64
	var E, F, G, H, I, J, K, k, L, f, N, O, P, a4, Q, R int64
	var c, a5, a6, g, a7, a8, a9, ba, bb, bc, bd, be, S int64
	var bf, T, U, d float64
	V = m.G0
	b = V - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(W-(b+736)) < 131073 {
		goto d
	}
	Fn465(m, b+736)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	Fn2092(m, b+720, b+448, 72848, 1146600)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	Z = *(*int32)(unsafe.Add(a, uint32(b)+728))
	Fn2092(m, b+704, b+432, 101216, 1146672)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto h
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	Fn718(m, b+688, b+416, 74768, b+400, 1146744, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	Fn2092(m, b+688, b+384, 101200, 1146816)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = C
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l5))) = C
	if base.I32_wrap_i64(o) != 7 {
		goto i
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bf) == 0 {
		goto j
	}
i:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	Fn2092(m, b+688, b+368, 101232, 1146888)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	Fn2092(m, b+688, b+352, 101232, 1146960)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = p
	aT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aT
	T = *(*float64)(unsafe.Add(a, uint32(b)+720))
	U = *(*float64)(unsafe.Add(a, uint32(b)+704))
	D = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if D != 1 {
		goto k
	}
	if p != 1 {
		goto b
	}
	if base.F64_ne(T, U) != 0 {
		goto b
	}
e:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = Fn1963(m, ag, 6)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	s = ai + aj
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 190
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	Fn240(m, b+528, b+304, l2, b+288, b+272, b+256, b+240)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC == 0 {
		goto m
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
n:
	m.G0 = b + 2784
	return
a:
	return
b:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = Fn1963(m, ax, 6)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	B = az + aA
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(B))) = ay + 193
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	Fn243(m, b+528, b+224, l2, b+208, b+192, b+176, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto l
j:
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	t = 72
	u = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	l = u * 12
	i = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6])))
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	if uint32(an) <= uint32(i) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6]))) = i + v
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(i)>>4)))) = uint8(t)
	h = i
p:
	j = am + h
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	E = 4645779674981466112
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	w = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(w)))
	G = *(*int64)(unsafe.Add(a, uint32(w)+8))
	H = G + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	I = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(I) {
		goto r
	}
	J = I
s:
	k = J
f:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	A = at + h
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	if k == 0 {
		goto t
	}
	L = k
u:
	*(*int64)(unsafe.Add(a, uint32(A+as)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	N = 4645779674981466112
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = N
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(h)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	Fn232(m, b+688, b+128, b+112, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = R
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn742(m, b+592, b+64, b+48, b+32, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	Fn1981(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1983(m, 42, 72808)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	q = base.I32_wrap_i64(p)
	r = base.I32_wrap_i64(D)
	if r&-129 != 67 {
		goto v
	}
	if q&-129 == 67 {
		goto w
	}
v:
	if r != q {
		goto b
	}
	if base.I32_trunc_sat_f64_u(T) == base.I32_trunc_sat_f64_u(U) {
		goto e
	}
	goto b
w:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	af = Fn2075(m, b+336, b+320)
	a = m.M
	if af == 0 {
		goto b
	}
	goto e
o:
	ap = Fn1985(m, v, t)
	a = m.M
	h = ap
	goto p
c:
	k = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	z = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
y:
	k = base.I64_extend_i32_u(z) | -2212217395085312
	goto f
r:
	J = 9221120237041090560
	goto s
g:
	aq = 0
	x = Fn1963(m, aq, 4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	n = x + ar
	K = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(d, float64(0))
	if uint64(K) < 4294967296 {
		goto z
	}
	y = 2
A:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = y
	z = x
	goto y
z:
	y = 1
	goto A
t:
	L = -2243003720663040
	goto u
m:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto n
}
func Fn244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, ab, o, p, ac, ad, ae, af, ag, q, ah int32
	var ai, r, s, t, l, i, aj, ak, al, h, j, u, am, v, an, n int32
	var w, x, ao, ap, y, aq, ar, as, at, au, av, aw, z, ax, ay, az int32
	var aA, aB, aC int32
	var A, aD, aE, B, aF, aG, aH, aI, aJ, aK, aL, C, D, aM, aN, aO int64
	var aP, e, aQ, aR, aS, aT, aU, aV, E, F, G, H, I, J, K, k int64
	var L, f, N, O, P, aW, Q, R, c, aX, aY, g, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, S, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var T int64
	var bi, U, V, d float64
	W = m.G0
	b = W - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(X-(b+752)) < 131073 {
		goto d
	}
	Fn465(m, b+752)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = A
	aD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	Fn2092(m, b+720, b+448, 101200, 1147032)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = B
	aF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	if base.I32_wrap_i64(B) != 7 {
		goto h
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(bi) == 0 {
		goto i
	}
h:
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aH
	Fn2092(m, b+688, b+432, 101232, 1147104)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aL
	Fn2092(m, b+704, b+416, 101232, 1147176)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+720))
	C = *(*int64)(unsafe.Add(a, uint32(b)+712))
	V = *(*float64)(unsafe.Add(a, uint32(b)+704))
	D = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if D != 1 {
		goto j
	}
	if C != 1 {
		goto b
	}
	if base.F64_ne(U, V) != 0 {
		goto b
	}
e:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = Fn1963(m, ad, 6)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	q = af + ag
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 190
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	Fn240(m, b+528, b+368, l2, b+352, b+336, b+320, b+304)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
k:
	a5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	Fn2092(m, b+528, b+208, 72848, 1147248)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	Fn2092(m, b+528, b+192, 4392, 1147320)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bb
	if base.I32_wrap_i64(S) == 0 {
		goto l
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	Fn718(m, b+528, b+176, 74768, b+160, 1147392, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB == 0 {
		goto m
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
n:
	m.G0 = b + 2800
	return
a:
	return
b:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	av = Fn1963(m, at, 6)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	z = av + aw
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(z))) = au + 194
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	Fn244(m, b+528, b+288, l2, b+272, b+256, b+240, b+224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto k
i:
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	r = 72
	s = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[5]))))
	l = s * 12
	i = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	if uint32(aj) <= uint32(i) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6]))) = i + t
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(i)>>4)))) = uint8(r)
	h = i
p:
	j = ai + h
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	E = 4645779674981466112
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	u = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(u)))
	G = *(*int64)(unsafe.Add(a, uint32(u)+8))
	H = G + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	I = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(I) {
		goto r
	}
	J = I
s:
	k = J
f:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	y = ap + h
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	if k == 0 {
		goto t
	}
	L = k
u:
	*(*int64)(unsafe.Add(a, uint32(y+ao)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	N = 4645779674981466112
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = N
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(h)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	aW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn232(m, b+688, b+128, b+112, b+96, b+80)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = R
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn742(m, b+592, b+64, b+48, b+32, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	Fn1981(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	o = base.I32_wrap_i64(C)
	p = base.I32_wrap_i64(D)
	if p&-129 != 67 {
		goto v
	}
	if o&-129 == 67 {
		goto w
	}
v:
	if p != o {
		goto b
	}
	if base.I32_trunc_sat_f64_u(U) == base.I32_trunc_sat_f64_u(V) {
		goto e
	}
	goto b
w:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	ac = Fn2075(m, b+400, b+384)
	a = m.M
	if ac == 0 {
		goto b
	}
	goto e
o:
	al = Fn1985(m, t, r)
	a = m.M
	h = al
	goto p
c:
	k = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	x = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
y:
	k = base.I64_extend_i32_u(x) | -2212217395085312
	goto f
r:
	J = 9221120237041090560
	goto s
g:
	am = 0
	v = Fn1963(m, am, 4)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	n = v + an
	K = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(d, float64(0))
	if uint64(K) < 4294967296 {
		goto z
	}
	w = 2
A:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	x = v
	goto y
z:
	w = 1
	goto A
t:
	L = -2243003720663040
	goto u
l:
	Fn1983(m, 42, 72808)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto n
}
func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, y, z, al, am, an, ao, ap, aq, ar, n, f, as, at, c int32
	var A, o, au, av, aw, B, C, D, E, p, ax, q, r, ay, az, aA int32
	var aB, aC, aD, g, aE, F, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, G, H, aQ, aR, I, s, t, h, J, aS, aT, K, aU, L, aV int32
	var N, O, P, aW, aX, aY, aZ, a0, Q, a1, R, S, u, i, a2, a3 int32
	var a4, a5, j, a6, a7, k, T, U, V, a8, a9, ba, W, X, v, Y int32
	var Z, bb, w, bc int32
	var l, bd, be, bf, aa, ab, bg, bh, bi, bj, x, bk, bl, bm, ac, d int64
	var ad, ae, bn, bo, bp, bq, br, af, ag, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var ah int64
	var b5, b6, b7, b8, b9, ai, ca, cb, e, aj, cc, cd float64
	_, _, _, _, _ = aP, aR, aS, aX, aZ
	ak = m.G0
	b = ak - 2656
	m.G0 = b
	y = -1
	z = 0
n:
	if y == 1 {
		P = z
		goto f
	}
	if 33030144 <= uint32(b+560) {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(al-(b+560)) < 131073 {
		goto g
	}
	Fn465(m, b+560)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	Fn2092(m, b+496, b+344, 73776, 1233648)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if bf != 1 {
		goto h
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_ne(b5, float64(12)) != 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao != 0 {
		goto o
	}
	Fn1983(m, 42, 72808)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	m.G0 = b + 2656
	return
b:
	goto q
a:
	ba = int32(m.ExcTag)
	b4 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ba == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
f:
	if P != 0 {
		goto t
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	Fn333(m, b+400, l1, b+24, b+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = aY + -1
	goto b
h:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bC
	Fn2092(m, b+432, b+168, 73776, 1233864)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if bD != 1 {
		goto u
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(cc, float64(13)) != 0 {
		goto b
	}
u:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bF
	Fn2092(m, b+544, b+152, 87968, 1233936)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aL != 7 {
		goto b
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(cd) != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aM != 0 {
		goto v
	}
	Fn1983(m, 42, 72808)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto p
o:
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	ab = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ab
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	Fn718(m, b+480, b+328, 73776, b+312, 1233720, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bj
	Fn2092(m, b+544, b+296, 100760, 1233792)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = x
	bk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bk
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	n = base.I32_wrap_i64(x)
	if n != 33 {
		goto w
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bm
	f = b + 2624
	as = 0
	at = m.G0
	c = at - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	b7 = *(*float64)(unsafe.Add(a, uint32(b+280)))
	o = A + base.I32_trunc_sat_f64_u(b7)
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if au == as {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if av != 0 {
		goto y
	}
x:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
c:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	bn = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bn
	B = base.I32_wrap_i64(ae)
	if B == 33 {
		goto z
	}
	if B != 6 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665131079630323712
i:
	m.G0 = c + 48
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = br
	C = b + 264
	D = 7664
	E = 6
	af = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if af&-129 == 67 {
		goto B
	}
	g = 0
d:
	if g != 0 {
		goto j
	}
	e = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = e
	aj = float64(0)
	if base.F64_gt(e, aj)|base.F64_lt(e, aj) != 1 {
		goto C
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	Fn249(m, l2, l1, b+216)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
C:
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	Fn285(m, b+448, b+200, b+184)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
j:
	if x&4294967295 != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(b6) != 0 {
		goto k
	}
	e = float64(0)
	goto e
w:
	ai = float64(0)
	if uint32(n&-5) < 3 {
		e = ai
		goto e
	}
	if n&-129 == 67 {
		e = ai
		goto e
	}
	goto j
y:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = *(*int64)(unsafe.Add(a, uint32(A+aw)))
	if d == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ad
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ad
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Fn1964(m, c+32, d)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
A:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665148671816368128
	goto i
z:
	bo = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bp
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	b8 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(b8))
	goto i
B:
	b9 = *(*float64)(unsafe.Add(a, uint32(C)))
	p = base.I32_trunc_sat_f64_u(b9)
	if D == p {
		g = 1
		goto d
	}
	ax = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = q + p
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if ay != E {
		goto D
	}
	if af == 195 {
		goto E
	}
	az = Fn2073(m, D, p, E)
	a = m.M
	g = az
	goto d
D:
	g = ax
	goto d
E:
	aA = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	aC = *(*int32)(unsafe.Add(a, uint32(r+6)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[64])))
	g = base.B2i32(aA == aB) & base.B2i32(aC == aD)
	goto d
k:
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	F = aE + l1
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(F)+2352)))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ag
	ca = *(*float64)(unsafe.Add(a, uint32(F)+2344))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = ca
	bs = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	Fn1292(m, b+2608, b+248, b+232)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+2616))
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	e = base.F64_convert_i32_u(base.B2i32(aG == 2) & base.B2i32(base.I32_trunc_sat_f64_u(cb) == 1))
	goto e
v:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	Fn718(m, b+416, b+136, 87968, b+120, 1234008, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	G = *(*int32)(unsafe.Add(a, _consts[44]))
	H = G + 1
	*(*int32)(unsafe.Add(a, _consts[44])) = H
	bK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bL
	aQ = *(*int32)(unsafe.Add(a, _consts[45]))
	if G < aQ {
		L = H
		goto l
	}
	aR = 0
	I = *(*int32)(unsafe.Add(a, _consts[44]))
	s = *(*int32)(unsafe.Add(a, _consts[45]))
	if I <= s {
		J = s
		goto F
	}
	t = s
G:
	if t != 0 {
		goto H
	}
	h = 8
I:
	if h < I {
		t = h
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = h
	J = h
F:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[46]))
	K = Fn461(m, aT, J*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[46])) = K
	if K != 0 {
		goto J
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aV = *(*int32)(unsafe.Add(a, _consts[46]))
	N = aV + L*164 + -164
	O = b + 364
	if O == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = 0
	goto f
J:
	aU = *(*int32)(unsafe.Add(a, _consts[44]))
	L = aU
	goto l
H:
	h = t << 1
	goto I
K:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = a0 + -1
	bQ = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bT
	Q = b + 528
	a1 = 2
	R = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[5]))))
	u = R * 12
	i = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if uint32(a2) <= uint32(i) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = i + S
	a3 = *(*int32)(unsafe.Add(a, _consts[8]))
	a4 = 7
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(i)>>4)))) = uint8(a4)
	j = i
M:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_convert_i32_u(j)
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	k = a7 + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(a1)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(a6)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	T = j + 16
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto N
	}
	V = U
O:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = V
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bZ
	Fn272(m, b+384, l1, b+104, b+88, b+72)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	Fn296(m, b+368, b, b+56, b+40)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
L:
	a5 = Fn1985(m, S, 7)
	a = m.M
	j = a5
	goto M
N:
	V = T
	goto O
r:
	W = int32(b4)
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = b + 364
	Z = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Z == 0 {
		goto m
	}
	if Y == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if bb == Y {
		goto P
	}
	w = 0
Q:
	if w != 0 {
		goto R
	}
	Fn23(m, v, X)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	y = w
	z = X
	goto n
m:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	w = Z
	goto Q
}
func Fn421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aX, b, aY, aZ, w, O, P, x, k, a0, a1, a2, a3, d, a4, l int32
	var Q, R, a5, S, a6, T, U, a7, h, V, a8, W, a9, X, Y, ba int32
	var bb, bc, Z, bd, aa, ab, be, bf, bg, y, bh, bi, bj, n, bk, bl int32
	var bm, bn, i, z, bo, c, ac, bp, ad, A, bq, br, bs, bt, bu, bv int32
	var B, bw, bx, by, o, ae, bz, af, ag, C, p, bA, bB, bC, bD, q int32
	var bE, bF, r, ah, ai, aj, bG, bH, bI, bJ, bK, bL, bM, ak, bN, al int32
	var bO, am, bP, an, ao, D, s, bQ, bR, bS, bT, t, bU, bV, u, ap int32
	var aq, ar, v, bW, as, bX, bY, f, bZ, j, E, at, F, b0, b1, b2 int32
	var G, H, I, b3, b4, au, av, b5, b6, b7, b8 int32
	var e, aw, ax, b9, ca, ay, cb, cc, cd, ce, az, cf, cg, J, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, aA, g, aB, aC, aD, aE, cr, cs int64
	var K, ct, cu, cv, cw, cx, cy, aF, aG, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, aH, aI, cJ, cK, cL, aJ, aK, cM, aL, cN, cO, cP, aM int64
	var aN, cQ, cR, cS, cT, cU, cV, cW, cX, aO int64
	var cY, cZ, aP, aQ, aR, aS, L, c0, c1, aT, aU, aV, aW, N, c2, c3 float64
	aX = m.G0
	b = aX - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(aY-(b+592)) < 131073 {
		goto g
	}
	Fn465(m, b+592)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[5]))))
	x = O * 12
	k = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(a0) <= uint32(k) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = k + P
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	a2 = 37
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(k)>>4)))) = uint8(a2)
	d = k
o:
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(a4+d))) = l1
	l = d + 32
	Q = 0
p:
	R = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	S = a5 + l
	*(*uint8)(unsafe.Add(a, uint32(S+-16))) = uint8(R)
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(S+-24))) = aw
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	T = a6 + l
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(T+-8))) = aw
	U = Q + 2
	if 2 != U {
		l = l + 32
		Q = U
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(a7+d)+4)) = 2
	h = w + d
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = cY
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ax)
	V = base.I32_wrap_i64(ax)
	if uint32(V) < 3 {
		goto c
	}
	a8 = 0
	W = *(*int32)(unsafe.Add(a, _consts[51]))
	if W == a8 {
		goto c
	}
	if uint32(d) < uint32(W) {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[52]))
	X = int32(uint32(d) >> 5)
	Y = a9 + X&134217472 + X&224
	b9 = *(*int64)(unsafe.Add(a, uint32(Y)))
	ca = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if b9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ca^-1) == 0 {
		goto c
	}
q:
	ba = *(*int32)(unsafe.Add(a, _consts[53]))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(d)>>9)))) = uint8(bb)
c:
	cZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = cZ
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(ay)
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto d
	}
	bc = 0
	Z = *(*int32)(unsafe.Add(a, _consts[51]))
	if Z == bc {
		goto d
	}
	if uint32(d) < uint32(Z) {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, _consts[52]))
	aa = int32(uint32(d) >> 5)
	ab = bd + aa&134217472 + aa&224
	cb = *(*int64)(unsafe.Add(a, uint32(ab)))
	cc = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if cb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cc^-1) == 0 {
		goto d
	}
r:
	be = *(*int32)(unsafe.Add(a, _consts[53]))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(d)>>9)))) = uint8(bf)
d:
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ce
	Fn2092(m, b+576, b+392, 100776, 1238256)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(az+-1) {
		goto s
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto h
	}
i:
	cn = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cn
	co = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = co
	Fn2092(m, b+560, b+312, 106544, 1238400)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cq
	i = b + 448
	z = b + 296
	bo = m.G0
	c = bo - 48
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ac == 6 {
		goto t
	}
	if ac != 33 {
		goto u
	}
	bp = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	c0 = *(*float64)(unsafe.Add(a, uint32(z)))
	A = ad + base.I32_trunc_sat_f64_u(c0)
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if bq == bp {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if br != 0 {
		goto w
	}
v:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aA
b:
	aC = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(c))) = aD
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	Fn1031(m, i, c)
	a = m.M
j:
	m.G0 = c + 48
	aE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(aE+-1) {
		goto x
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto k
	}
l:
	Fn1983(m, 42, 73352)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	a3 = Fn1985(m, P, 37)
	a = m.M
	d = a3
	goto o
y:
	Fn1983(m, 42, 72808)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	m.G0 = b + 2640
	return
h:
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ci
	Fn2092(m, b+544, b+360, 73824, 1238328)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cm
	Fn301(m, b+464, bl, b+344, b+328)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto m
s:
	if az == 0 {
		goto i
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cg
	y = b + 376
	J = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if J != 1 {
		goto z
	}
	aR = *(*float64)(unsafe.Add(a, uint32(y)))
	aS = float64(0)
	n = base.F64_gt(aR, aS) | base.F64_lt(aR, aS)
e:
	if n == 0 {
		goto i
	}
	goto h
z:
	L = *(*float64)(unsafe.Add(a, uint32(y)))
	if J&-129 == 67 {
		bh = 0
		bi = *(*int32)(unsafe.Add(a, _consts[3]))
		bj = *(*int32)(unsafe.Add(a, uint32(bi+base.I32_trunc_sat_f64_u(L))))
		n = base.B2i32(bj != bh)
		goto e
	}
	if J == 4 {
		n = base.F64_ne(L, float64(0))
		goto e
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto e
t:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	bt = *(*int32)(unsafe.Add(a, _consts[3]))
	c1 = *(*float64)(unsafe.Add(a, uint32(z)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+base.I32_trunc_sat_f64_u(c1))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(bv)>>4) & 1)
	goto j
u:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto j
w:
	bs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g = *(*int64)(unsafe.Add(a, uint32(ad+bs)))
	if g == 0 {
		aB = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aB
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aB
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto b
	}
	if g&4398046511104 != 0 {
		Fn1964(m, c+32, g)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
k:
	ae = b + 544
	bz = 4
	af = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[5]))))
	C = af * 12
	p = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	bA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	if uint32(bA) <= uint32(p) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6]))) = p + ag
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	bC = 7
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(p)>>4)))) = uint8(bC)
	q = p
B:
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_convert_i32_u(q)
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	r = bF + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bz)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bE)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	ah = q + 16
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto C
	}
	aj = ai
D:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	ct = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cu
	Fn2092(m, b+512, b+264, 328, 1238472)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cy
	Fn672(m, b+464, b+248, b+232)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -2251799813685248
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	cz = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	Fn1327(m, b+528, b+216, b+200, b+184, 0, b+440)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if V == 0 {
		goto y
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cE
	Fn718(m, b+464, b+168, 90736, b+152, 1238544, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cI
	Fn2092(m, b+464, b+136, 106568, 1238616)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = Fn1963(m, bL, 6)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[3]))
	al = ak + bN
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(al))) = bM + 331
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(ak)
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cK
	Fn2092(m, b+464, b+120, 106528, 1238760)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	cL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	am = b + 480
	bP = 2
	an = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[5]))))
	D = an * 12
	s = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	if uint32(bQ) <= uint32(s) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6]))) = s + ao
	bR = *(*int32)(unsafe.Add(a, _consts[8]))
	bS = 7
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(s)>>4)))) = uint8(bS)
	t = s
F:
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_convert_i32_u(t)
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[3]))
	u = bV + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(bP)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bU)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	ap = t + 16
	aq = 2147483647
	if uint32(ap) < uint32(aq) {
		goto G
	}
	ar = aq
H:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ar
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	v = w + base.I32_trunc_sat_f64_u(c3)
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(cL)
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = c2
	bW = 1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bW)
	as = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[65])))
	if as != 0 {
		goto I
	}
	bX = 0
	bY = m.G0
	f = bY - 32
	m.G0 = f
	bZ = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[66])))
	E = Fn2053(m, j, j)
	a = m.M
	at = j << 3
	if at == bX {
		goto J
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	b0 = *(*int32)(unsafe.Add(a, uint32(F+E)+4))
	base.MemoryCopy(m, F+b0, F+106608, at)
J:
	if j < 1 {
		goto K
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[3]))
	G = 106608
	H = b1
	I = b2
L:
	aJ = *(*int64)(unsafe.Add(a, uint32(I+G)))
	if aJ&-8796093022208 != -1618481116086272 {
		au = I
		goto M
	}
	b3 = Fn2062(m, base.I32_wrap_i64(aJ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(b3)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aK
	cM = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cM
	Fn2059(m, E, H, f)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	au = b4
M:
	av = H + 1
	if j != av {
		G = G + 8
		H = av
		I = au
		goto L
	}
K:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = base.F64_convert_i32_u(E)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	cN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	Fn994(m, b+464, b+104, 1063080, b+88)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
N:
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	aN = 4680973942674948096
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	cU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	cW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cX
	Fn1921(m, b+464, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto m
x:
	if aE == 0 {
		goto l
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cs
	B = b + 280
	K = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if K != 1 {
		goto O
	}
	aV = *(*float64)(unsafe.Add(a, uint32(B)))
	aW = float64(0)
	o = base.F64_gt(aV, aW) | base.F64_lt(aV, aW)
f:
	if o == 0 {
		goto l
	}
	goto k
O:
	N = *(*float64)(unsafe.Add(a, uint32(B)))
	if K&-129 == 67 {
		bw = 0
		bx = *(*int32)(unsafe.Add(a, _consts[3]))
		by = *(*int32)(unsafe.Add(a, uint32(bx+base.I32_trunc_sat_f64_u(N))))
		o = base.B2i32(by != bw)
		goto f
	}
	if K == 4 {
		o = base.F64_ne(N, float64(0))
		goto f
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto f
A:
	bD = Fn1985(m, ag, 7)
	a = m.M
	q = bD
	goto B
C:
	aj = ah
	goto D
E:
	bT = Fn1985(m, ao, 7)
	a = m.M
	t = bT
	goto F
G:
	ar = ap
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(as)
	goto N
}
func Fn424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bi, b, bj, bk, bl, bm, Z, aa, bn, ab, bo, ac, bp, ad, ae, bq int32
	var af, ag, C, p, br, bs, bt, bu, q, bv, bw, r, ah, ai, aj, k int32
	var ak, i, bx, by, bz, al, bA, bB, f, bC, l, D, am, E, bD, bE int32
	var bF, F, G, H, bG, bH, an, ao, bI, ap, bJ, aq, ar, I, s, bK int32
	var bL, bM, bN, t, bO, bP, u, as, at, au, av, v, aw, ax, bQ, bR int32
	var g, bS, n, J, ay, K, bT, bU, bV, L, N, O, bW, bX, az, aA int32
	var bY, o, P, bZ, c, aB, b0, aC, Q, b1, b2, b3, b4, b5, b6, R int32
	var b7, b8, b9, w, aD, ca, aE, aF, S, x, cb, cc, cd, ce, y, cf int32
	var cg, z, aG, aH, aI, ch, ci, cj, aJ, ck, T, aK, aL, cl, aM, cm int32
	var U, aN, aO, cn, A, co, cp, cq, cr, cs, ct int32
	var h, cu, cv, cw, aP, aQ, cx, aR, cy, cz, cA, aS, aT, aU, cB, aV int64
	var cC, cD, cE, cF, cG, aW, j, aX, aY, aZ, a0, cH, cI, V, cJ, cK int64
	var cL, cM, cN, cO, a1, a2, a3, a4, W, a5, a6, a7, a8, a9, X, ba int64
	var bb, cP, cQ, cR, cS, cT, cU, cV, B, bc, cW, cX, cY, cZ, c0, bd int64
	var c1, d, e, c2, c3, be, bf, bg, bh, Y, c4, c5 float64
	bi = m.G0
	b = bi - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(bj-(b+480)) < 131073 {
		goto f
	}
	Fn465(m, b+480)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	cu = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	cv = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cv
	Fn2092(m, b+432, b+272, 106192, 1242648)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cw
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c1
	bm = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = Fn1963(m, bm, 6)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = aa + bn
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z + 357
	bo = 0
	ac = Fn1963(m, bo, 6)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = ac + bp
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z + 358
	ae = b + 432
	bq = 3
	af = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[5]))))
	C = af * 12
	p = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	br = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	if uint32(br) <= uint32(p) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6]))) = p + ag
	bs = *(*int32)(unsafe.Add(a, _consts[8]))
	bt = 7
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(p)>>4)))) = uint8(bt)
	q = p
o:
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_convert_i32_u(q)
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[3]))
	r = bw + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bq)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bv)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	ah = q + 16
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto p
	}
	aj = ai
q:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	d = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ak = base.I32_trunc_sat_f64_u(d)
	i = k + ak
	bx = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bx)
	by = 1542
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(by)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4682035521151565824
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(aa)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = base.F64_convert_i32_u(ac)
	bz = 3
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bz)
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	if al != 0 {
		goto r
	}
	bA = 0
	bB = m.G0
	f = bB - 32
	m.G0 = f
	bC = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[69])))
	D = Fn2053(m, l, l)
	a = m.M
	am = l << 3
	if am == bA {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	bD = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	base.MemoryCopy(m, E+bD, E+106800, am)
s:
	if l < 1 {
		goto t
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	F = 106800
	G = bE
	H = bF
u:
	aP = *(*int64)(unsafe.Add(a, uint32(H+F)))
	if aP&-8796093022208 != -1618481116086272 {
		an = H
		goto v
	}
	bG = Fn2062(m, base.I32_wrap_i64(aP))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bG)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aQ
	cx = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cx
	Fn2059(m, D, G, f)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, _consts[3]))
	an = bH
v:
	ao = G + 1
	if l != ao {
		F = F + 8
		G = ao
		H = an
		goto u
	}
t:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(D)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	cy = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cA
	Fn994(m, b+352, b+256, 1063368, b+240)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
w:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	ap = b + 416
	bJ = 2
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[5]))))
	I = aq * 12
	s = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	bK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	if uint32(bK) <= uint32(s) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6]))) = s + ar
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	bM = 7
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(s)>>4)))) = uint8(bM)
	t = s
y:
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_convert_i32_u(t)
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[3]))
	u = bP + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(bJ)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bO)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	as = t + 16
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto z
	}
	au = at
A:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = au
	e = *(*float64)(unsafe.Add(a, uint32(b)+416))
	av = base.I32_trunc_sat_f64_u(e)
	v = k + av
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	if ax != 0 {
		goto B
	}
	bQ = 0
	bR = m.G0
	g = bR - 32
	m.G0 = g
	bS = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[70])))
	J = Fn2053(m, n, n)
	a = m.M
	ay = n << 3
	if ay == bQ {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	bT = *(*int32)(unsafe.Add(a, uint32(K+J)+4))
	base.MemoryCopy(m, K+bT, K+106840, ay)
C:
	if n < 1 {
		goto D
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[3]))
	L = 106840
	N = bU
	O = bV
E:
	aT = *(*int64)(unsafe.Add(a, uint32(O+L)))
	if aT&-8796093022208 != -1618481116086272 {
		az = O
		goto F
	}
	bW = Fn2062(m, base.I32_wrap_i64(aT))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bW)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aU
	cB = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = cB
	Fn2059(m, J, N, g)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, _consts[3]))
	az = bX
F:
	aA = N + 1
	if n != aA {
		L = L + 8
		N = aA
		O = az
		goto E
	}
D:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(J)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	cC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cE
	Fn994(m, b+352, b+224, 1063440, b+208)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
G:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cG
	o = b + 320
	P = b + 192
	bZ = m.G0
	c = bZ - 48
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aB == 6 {
		goto H
	}
	if aB != 33 {
		goto I
	}
	b0 = 0
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	c2 = *(*float64)(unsafe.Add(a, uint32(P)))
	Q = aC + base.I32_trunc_sat_f64_u(c2)
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if b1 == b0 {
		goto J
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if b2 != 0 {
		goto K
	}
J:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aW
b:
	aY = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	Fn1031(m, o, c)
	a = m.M
g:
	m.G0 = c + 48
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(a0+-1) {
		goto L
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+320))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto h
	}
i:
	Fn1983(m, 42, 73352)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	bu = Fn1985(m, ag, 7)
	a = m.M
	q = bu
	goto o
p:
	aj = ah
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(al)
	goto w
x:
	bN = Fn1985(m, ar, 7)
	a = m.M
	t = bN
	goto y
z:
	au = as
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(ax)
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	c3 = *(*float64)(unsafe.Add(a, uint32(P)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+base.I32_trunc_sat_f64_u(c3))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(b6)>>4) & 1)
	goto g
I:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto g
K:
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j = *(*int64)(unsafe.Add(a, uint32(aC+b3)))
	if j == 0 {
		aX = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aX
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aX
		goto b
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		goto b
	}
	if j&4398046511104 != 0 {
		Fn1964(m, c+32, j)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto b
h:
	aD = b + 400
	ca = 4
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[5]))))
	S = aE * 12
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	cb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	if uint32(cb) <= uint32(x) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))) = x + aF
	cc = *(*int32)(unsafe.Add(a, _consts[8]))
	cd = 7
	*(*uint8)(unsafe.Add(a, uint32(cc+int32(uint32(x)>>4)))) = uint8(cd)
	y = x
N:
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_convert_i32_u(y)
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	z = cg + y
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(ca)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(cf)
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 65536
	aG = y + 16
	aH = 2147483647
	if uint32(aG) < uint32(aH) {
		goto O
	}
	aI = aH
P:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cK
	Fn2092(m, b+384, b+160, 328, 1242792)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cO
	Fn672(m, b+352, b+144, b+128)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a1 = aS + -1
	if 3 < uint64(a1) {
		goto c
	}
	switch base.I32_wrap_i64(a1) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto Q
	}
	a2 = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(a2) {
		goto R
	}
	a3 = a2
S:
	W = a3
j:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	a6 = a5 + -1
	if 3 < uint64(a6) {
		goto d
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto T
	}
	a7 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(a7) {
		goto U
	}
	a8 = a7
V:
	X = a8
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	ba = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	cP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	Fn1327(m, b+464, b+112, b+96, b+80, 2, b+304)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	A = k + l1
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(A)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cR
	c4 = *(*float64)(unsafe.Add(a, uint32(A)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c4
	co = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if co == 0 {
		goto W
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	Fn718(m, b+352, b+64, 106712, b+48, 1242864, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(A)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c5
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(A)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	cW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	Fn1291(m, b+352, b+32, b+16, b)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cr == 0 {
		goto X
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
Y:
	m.G0 = b + 2528
	return
L:
	if a0 == 0 {
		goto i
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cI
	R = b + 176
	V = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if V != 1 {
		goto Z
	}
	bg = *(*float64)(unsafe.Add(a, uint32(R)))
	bh = float64(0)
	w = base.F64_gt(bg, bh) | base.F64_lt(bg, bh)
e:
	if w == 0 {
		goto i
	}
	goto h
Z:
	Y = *(*float64)(unsafe.Add(a, uint32(R)))
	if V&-129 == 67 {
		b7 = 0
		b8 = *(*int32)(unsafe.Add(a, _consts[3]))
		b9 = *(*int32)(unsafe.Add(a, uint32(b8+base.I32_trunc_sat_f64_u(Y))))
		w = base.B2i32(b9 != b7)
		goto e
	}
	if V == 4 {
		w = base.F64_ne(Y, float64(0))
		goto e
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0)
	goto e
M:
	ce = Fn1985(m, aF, 7)
	a = m.M
	y = ce
	goto N
O:
	aI = aG
	goto P
c:
	W = aS<<43 | base.I64_extend_i32_u(ak) | -2251799813685248
	goto j
Q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
aa:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	aL = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
ab:
	W = base.I64_extend_i32_u(aL) | -2212217395085312
	goto j
R:
	a3 = 9221120237041090560
	goto S
l:
	cj = 0
	aJ = Fn1963(m, cj, 4)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, _consts[3]))
	T = aJ + ck
	a4 = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(T))) = base.F64_lt(d, float64(0))
	if uint64(a4) < 4294967296 {
		goto ac
	}
	aK = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aK
	aL = aJ
	goto ab
ac:
	aK = 1
	goto ad
d:
	X = a5<<43 | base.I64_extend_i32_u(av) | -2251799813685248
	goto k
T:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
ae:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	aO = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
af:
	X = base.I64_extend_i32_u(aO) | -2212217395085312
	goto k
U:
	a8 = 9221120237041090560
	goto V
m:
	cl = 0
	aM = Fn1963(m, cl, 4)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, _consts[3]))
	U = aM + cm
	a9 = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(e, float64(0))
	if uint64(a9) < 4294967296 {
		goto ag
	}
	aN = 2
ah:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aN
	aO = aM
	goto af
ag:
	aN = 1
	goto ah
W:
	Fn1983(m, 42, 72808)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto Y
}
func Fn556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, S, aP, aQ, v, T, U, aR, aS, aT, aU, aV, aW, V, d, W int64
	var aX, aY, X, e, Y, aZ, a0, Z, a1, a2, w, aa, ab, a3, a4, a5 int64
	var a6, a7, a8, ac, a9, ba, x, ad, ae, bb, bc, bd, be, bf, bg int64
	var bh, b, y, af, g, bi, ag, ah, z, i, bj, bk, bl, bm, j, bn int32
	var ai, k, aj, A, bo, bp, bq, l, br, B, ak, bs, bt, bu, al, bv int32
	var bw, bx, by, am, an, ao, ap, C, D, n, aq, o, p, ar, bz, as int32
	var at, E, q, bA, bB, bC, bD, f, au, av, r, aw, ax, h, s, F int32
	var G, H, ay, az, bE, bF, I, J, bG, bH, bI, t, bJ, K, aA, bK int32
	var L, bL, bM, bN, u, bO, N, aB, bP, bQ int32
	var bR, aC, aD, aE, aF, O, bS, bT, c, aG, aH, aI, aJ, aK, P, bU float64
	var bV, aL, aM, aN, aO, Q, bW, bX float64
	R = 0
	bh = m.G0
	b = bh - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	bR = *(*float64)(unsafe.Add(a, uint32(l3)))
	af = base.I32_trunc_sat_f64_u(bR)
	g = y + af
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	switch bi {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(af)
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ac+-1) {
		goto s
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto h
	}
a:
	m.G0 = b + 288
	return
t:
	Fn1983(m, 45, 5960)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bt != 0 {
		goto u
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
c:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bv != 1 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if bw == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bx != 0 {
		goto w
	}
v:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
d:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	aG = float64(0)
	if base.F64_gt(c, aG) == 0 {
		goto i
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto i
	}
	if base.F64_eq(c, base.F64_trunc(c)) != 0 {
		an = 0
		goto x
	}
i:
	an = base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0))
x:
	if base.F64_lt(c, aG)|base.F64_gt(c, float64(4.294967295e+09))|an == 1 {
		goto t
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	C = base.I32_trunc_sat_f64_s(c)
y:
	D = 0
	if D < C {
		goto z
	}
	n = D
A:
	aq = 4
	if aq < n {
		goto B
	}
	o = aq
C:
	if 16777217 <= n {
		goto D
	}
	p = o << 3
	ar = p + 16
	if uint32(ar) < 8193 {
		goto E
	}
	bz = Fn1985(m, ar, 72)
	a = m.M
	f = bz
k:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	r = av + f
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	aw = f + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	if p == au {
		goto F
	}
	base.MemoryFill(m, av+aw, int32(0), p)
F:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	h = base.I32_trunc_sat_f64_u(c)
G:
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	F = s + f
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(G) <= uint32(h) {
		I = s
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(H) <= uint32(h) {
		I = s
		goto m
	}
	if uint32(G) < uint32(H) {
		goto H
	}
	ay = H
I:
	az = (ay - h) << 3
	if az == 0 {
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	base.MemoryFill(m, s+bE+h<<3, int32(0), az)
J:
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	I = bF
m:
	*(*int32)(unsafe.Add(a, uint32(I+f))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Z+-1) {
		goto K
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto n
	}
	goto a
p:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[5]))))
	z = ag * 12
	i = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	bj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(bj) <= uint32(i) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = i + ah
	bk = *(*int32)(unsafe.Add(a, _consts[8]))
	bl = 72
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(i)>>4)))) = uint8(bl)
	j = i
M:
	bn = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	k = ai + j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	aj = j + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, ai+aj, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(S+-1) {
		goto N
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto o
	}
	goto a
L:
	bm = Fn1985(m, ah, 72)
	a = m.M
	j = bm
	goto M
o:
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bS) == 62296 {
		goto a
	}
	T = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn662(m, b+272, b+128, b+112, 132808088)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if B&-129 == 67 {
		goto a
	}
	if B < 6 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ak = 0
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bT) != ak) == ak {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	Fn672(m, b+240, b+96, b+80)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	goto a
N:
	if S == 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	A = b + 144
	v = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if v != 1 {
		goto O
	}
	aE = *(*float64)(unsafe.Add(a, uint32(A)))
	aF = float64(0)
	l = base.F64_gt(aE, aF) | base.F64_lt(aE, aF)
e:
	if l == 0 {
		goto a
	}
	goto o
O:
	O = *(*float64)(unsafe.Add(a, uint32(A)))
	if v&-129 == 67 {
		bo = 0
		bp = *(*int32)(unsafe.Add(a, _consts[3]))
		bq = *(*int32)(unsafe.Add(a, uint32(bp+base.I32_trunc_sat_f64_u(O))))
		l = base.B2i32(bq != bo)
		goto e
	}
	if v == 4 {
		l = base.F64_ne(O, float64(0))
		goto e
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto e
b:
	return
u:
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(y+bu)))
	if d == 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		al = b + 272
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
w:
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(y+by)))
	if e == 0 {
		Y = 0
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		am = b + 272
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto P
	}
	ao = 2147483647
Q:
	if base.F64_ne(c, c) != 0 {
		goto R
	}
	ap = ao
S:
	C = ap
	goto y
P:
	ao = -2147483648
	goto Q
R:
	ap = 0
	goto S
z:
	n = C
	goto A
B:
	o = n
	goto C
D:
	Fn2052(m, base.I64_extend_i32_u(o))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+23)>>3))+uint32(_consts[71]))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[5]))))
	E = as * 12
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	if !(uint32(bA) <= uint32(q)) {
		*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6]))) = q + at
		bB = *(*int32)(unsafe.Add(a, _consts[8]))
		bC = 72
		*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(q)>>4)))) = uint8(bC)
		f = q
		goto k
	}
	bD = Fn1985(m, at, 72)
	a = m.M
	f = bD
	goto k
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto T
	}
	ax = 0
U:
	h = ax
	goto G
T:
	ax = -1
	goto U
H:
	ay = G
	goto I
n:
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bU) == 62296 {
		goto a
	}
	aa = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	Fn662(m, b+272, b+208, b+192, 132808088)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if K&-129 == 67 {
		goto a
	}
	if K < 6 {
		goto a
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aA = 0
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bV) != aA) == aA {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	Fn672(m, b+240, b+176, b+160)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	goto a
K:
	if Z == 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	J = b + 224
	w = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if w != 1 {
		goto V
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(J)))
	aK = float64(0)
	t = base.F64_gt(aJ, aK) | base.F64_lt(aJ, aK)
f:
	if t == 0 {
		goto a
	}
	goto n
V:
	P = *(*float64)(unsafe.Add(a, uint32(J)))
	if w&-129 == 67 {
		bG = 0
		bH = *(*int32)(unsafe.Add(a, _consts[3]))
		bI = *(*int32)(unsafe.Add(a, uint32(bH+base.I32_trunc_sat_f64_u(P))))
		t = base.B2i32(bI != bG)
		goto f
	}
	if w == 4 {
		t = base.F64_ne(P, float64(0))
		goto f
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(P) != 0)
	goto f
h:
	bW = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bW) == 62296 {
		goto a
	}
	ad = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn662(m, b+272, b+48, b+32, 132808088)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if N&-129 == 67 {
		goto a
	}
	if N < 6 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aB = 0
	if base.B2i32(N != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bX) != aB) == aB {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn672(m, b+240, b+16, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	goto a
s:
	if ac == 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	L = b + 64
	x = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if x != 1 {
		goto W
	}
	aN = *(*float64)(unsafe.Add(a, uint32(L)))
	aO = float64(0)
	u = base.F64_gt(aN, aO) | base.F64_lt(aN, aO)
g:
	if u == 0 {
		goto a
	}
	goto h
W:
	Q = *(*float64)(unsafe.Add(a, uint32(L)))
	if x&-129 == 67 {
		bL = 0
		bM = *(*int32)(unsafe.Add(a, _consts[3]))
		bN = *(*int32)(unsafe.Add(a, uint32(bM+base.I32_trunc_sat_f64_u(Q))))
		u = base.B2i32(bN != bL)
		goto g
	}
	if x == 4 {
		u = base.F64_ne(Q, float64(0))
		goto g
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0)
	goto g
}
func Fn574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, J, x, d, at, au, av, aw, K, L, ax, ay, y, N, az, aA int64
	var aB, O, aC, aD, aE, aF, P, aG, aH, aI, aJ, aK, aL, Q, l, aM int64
	var aN, aO, R, aP, aQ, S, n, aR, aS, aT, T int64
	var aU, b, aV, z, aW, aX, aY, aZ, U, o, a0, a1, V, a2, A, a3 int32
	var r, j, a4, e, W, a5, B, X, Y, C, Z, aa, a6, a7, a8, f int32
	var s, a9, g, ab, ba, D, ac, ad, E, ae, af, bb, bc, bd, h, be int32
	var bf, ag, t, bg, bh, k, F, ah, ai, G, u, v, aj, w, H, I float64
	var ak, al, am, an, p, ao, bi, ap, aq, q, ar, bj, as, c float64
	_, _, _ = a0, a5, ba
	i = 0
	aU = m.G0
	b = aU - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV != 0 {
		goto r
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l3))) = J
r:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto i
	}
	if x != 7 {
		goto s
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bf) == 0 {
		goto i
	}
s:
	z = base.I32_wrap_i64(x)
	if uint32(z+-1) < 2 {
		goto j
	}
	if z == 195 {
		goto j
	}
	if z != 67 {
		goto t
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	Fn1124(m, b+208, b+192, b+176, b+160)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
u:
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	Fn695(m, b+288, b+144)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	ag = float64(0)
	t = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_eq(t, ag) != 0 {
		c = ag
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY != 1 {
		goto v
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l3)))
	k = bg
w:
	F = float64(0)
	if base.F64_gt(k, F)|base.F64_lt(k, F) != 1 {
		u = F
		goto k
	}
	if base.F64_eq(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		G = k
		goto x
	}
	ah = float64(0)
	ai = base.F64_trunc(k)
	if base.F64_eq(ai, ah) != 0 {
		u = ah
		goto k
	}
	G = ai
x:
	if base.F64_eq(G, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto f
	}
	u = G
k:
	if base.F64_eq(u, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto y
	}
	v = u
z:
	if base.F64_lt(v, float64(0)) == 0 {
		w = v
		goto l
	}
	aj = base.F64_add(t, v)
	if base.F64_lt(aj, float64(0)) == 0 {
		w = aj
		goto l
	}
	w = float64(0)
l:
	if base.F64_lt(w, t) == 0 {
		goto f
	}
	H = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = base.I32_trunc_sat_f64_u(H)
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	o = base.I32_wrap_i64(y)
	a0 = base.B2i32(o&-129 == 67)
	I = w
A:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = I
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	az = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	aB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn648(m, b+224, b+112, b+96)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+224))
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if O != 1 {
		goto B
	}
	if y != 1 {
		goto e
	}
	if base.F64_ne(ak, H) != 0 {
		goto e
	}
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 304
	return
i:
	Fn1983(m, 42, 5024)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	goto u
d:
	return
v:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	Fn740(m, b+288, b+128)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto d
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+288))
	k = bh
	goto w
f:
	c = float64(0)
	goto a
y:
	v = float64(0)
	goto z
e:
	al = *(*float64)(unsafe.Add(a, uint32(b)+224))
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if P != 1 {
		goto C
	}
	if y != 1 {
		goto g
	}
	if base.F64_ne(al, H) != 0 {
		goto g
	}
	c = float64(1)
	goto a
B:
	V = base.I32_wrap_i64(O)
	if V&-129 != 67 {
		goto D
	}
	if o&-129 == 67 {
		goto E
	}
D:
	if V != o {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ak) != U {
		goto e
	}
	c = float64(1)
	goto a
E:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	a2 = Fn2075(m, b+80, b+64)
	a = m.M
	if a2 == 0 {
		goto e
	}
	c = float64(1)
	goto a
h:
	as = base.F64_add(I, float64(1))
	if base.F64_lt(as, t) != 0 {
		I = as
		goto A
	}
	goto f
g:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	r = b + 288
	j = b + 16
	a4 = m.G0
	e = a4 - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(j)+8)))
	if Q == 1 {
		goto F
	}
	am = float64(0)
G:
	*(*float64)(unsafe.Add(a, uint32(r))) = am
	if Q != 1 {
		goto H
	}
	an = *(*float64)(unsafe.Add(a, uint32(j)))
	l = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	aM = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aO
	W = Fn2088(m, e+16, e)
	a = m.M
	if W != 2 {
		f = W
		goto b
	}
	a5 = base.B2i32(base.I32_wrap_i64(l) == 2)
	if base.I32_wrap_i64(l) == 2 {
		goto I
	}
	p = an
J:
	if base.I32_wrap_i64(l) == 2 {
		goto K
	}
	R = l
L:
	B = base.I32_wrap_i64(R)
	X = B & -129
	if X != 67 {
		goto m
	}
	if B != 1 {
		goto m
	}
	if base.F64_eq(p, float64(0)) != 0 {
		goto M
	}
	f = 0
b:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	if f != 0 {
		goto N
	}
	ao = float64(1)
O:
	*(*float64)(unsafe.Add(a, uint32(r))) = ao
H:
	m.G0 = e + 32
	bi = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_eq(bi, float64(0)) != 0 {
		goto h
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	s = b + 288
	a9 = m.G0
	g = a9 - 32
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	S = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if S == 1 {
		goto P
	}
	ap = float64(0)
Q:
	*(*float64)(unsafe.Add(a, uint32(s))) = ap
	if S != 1 {
		goto R
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)))
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = n
	aR = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aT
	ab = Fn2088(m, g+16, g)
	a = m.M
	if ab != 2 {
		h = ab
		goto c
	}
	ba = base.B2i32(base.I32_wrap_i64(n) == 2)
	if base.I32_wrap_i64(n) == 2 {
		goto S
	}
	q = aq
T:
	if base.I32_wrap_i64(n) == 2 {
		goto U
	}
	T = n
V:
	D = base.I32_wrap_i64(T)
	ac = D & -129
	if ac != 67 {
		goto n
	}
	if D != 1 {
		goto n
	}
	if base.F64_eq(q, float64(0)) != 0 {
		goto W
	}
	h = 0
c:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	if h != 0 {
		goto X
	}
	ar = float64(1)
Y:
	*(*float64)(unsafe.Add(a, uint32(s))) = ar
R:
	m.G0 = g + 32
	bj = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_eq(bj, float64(0)) != 0 {
		goto h
	}
	c = float64(1)
	goto a
C:
	A = base.I32_wrap_i64(P)
	if A&-129 != 67 {
		goto Z
	}
	if o&-129 == 67 {
		goto aa
	}
Z:
	if A != o {
		goto o
	}
	if base.I32_trunc_sat_f64_u(al) == U {
		c = float64(1)
		goto a
	}
o:
	if A != 1 {
		goto h
	}
	goto g
aa:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	a3 = Fn2075(m, b+48, b+32)
	a = m.M
	if a3 == 0 {
		goto o
	}
	c = float64(1)
	goto a
F:
	am = float64(1)
	goto G
I:
	p = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(an))
	goto J
p:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+aa)))
	f = base.B2i32(a8 == a6)
	goto b
m:
	C = 0
	if B != 1 {
		f = C
		goto b
	}
	if X != 67 {
		f = C
		goto b
	}
	if base.F64_ne(p, float64(0)) != 0 {
		f = C
		goto b
	}
	Z = base.I32_trunc_sat_f64_u(p)
	if Z != 0 {
		aa = Z
		goto p
	}
	f = 1
	goto b
K:
	R = 1
	goto L
M:
	Y = base.I32_trunc_sat_f64_u(p)
	if Y != 0 {
		aa = Y
		goto p
	}
	f = 1
	goto b
N:
	ao = float64(0)
	goto O
P:
	ap = float64(1)
	goto Q
S:
	q = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aq))
	goto T
q:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+af)))
	h = base.B2i32(bd == bb)
	goto c
n:
	E = 0
	if D != 1 {
		h = E
		goto c
	}
	if ac != 67 {
		h = E
		goto c
	}
	if base.F64_ne(q, float64(0)) != 0 {
		h = E
		goto c
	}
	ae = base.I32_trunc_sat_f64_u(q)
	if ae != 0 {
		af = ae
		goto q
	}
	h = 1
	goto c
U:
	T = 1
	goto V
W:
	ad = base.I32_trunc_sat_f64_u(q)
	if ad != 0 {
		af = ad
		goto q
	}
	h = 1
	goto c
X:
	ar = float64(0)
	goto Y
}
func Fn608(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, h, G, at, H, au, av, I, aw, ax, p, J, ay, az, K, aA int64
	var aB, aC, L, aD, aE, aF, aG, aH, N, O, aI, aJ, P, e, Q, R int64
	var aK, aL, aM, aN int64
	var aO, b, u, aP, c, i, v, w, f, S, T, U, V, q, W, aQ int32
	var aR, X, Y, j, x, aS, Z, aT, aa, y, z, r, ab, ac, ad, s int32
	var A, t, aU, ae, k, af, ag, aV, ah, ai, aW, aj, B, aX, aY, ak int32
	var C, al, am, l, an, aZ, a0, D, E, F, a1, ao, a2, g, ap, aq int32
	var ar, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var n, d, as, bc float64
	o = 0
	aO = m.G0
	b = aO - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	u = Fn1000(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(u)
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	Fn712(m, b+432, b+256)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	i = c + u
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = v * 20
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = w + f
	if base.I32_wrap_i64(h) != 5 {
		goto h
	}
	if w < 1 {
		goto b
	}
	T = base.I32_trunc_sat_f64_u(n)
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto i
	}
	V = U
j:
	q = f
k:
	W = c + q
	aQ = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if aQ != V {
		goto l
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(W+18))))
	if aR&255 == 5 {
		g = q
		goto c
	}
l:
	X = q + 20
	if X < S {
		q = X
		goto k
	}
b:
	a3 = Fn1000(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(a3)
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	Fn604(m, b+432, b+160, b+144)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(bc, float64(0)) != 0 {
		goto m
	}
	a6 = Fn1000(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(a6)
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	Fn647(m, b+368, b+128, b+112)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
d:
	m.G0 = b + 448
	return
m:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	O = 4674487923582697472
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn888(m, b+368, b+96, b+80)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	R = 4678809004279857152
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	Fn749(m, b+320, b+64, b+48, b+32, b+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn1981(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	if g == 0 {
		goto b
	}
	ap = c + g
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+16)))
	if aq&1 != 0 {
		goto b
	}
	ar = int32(uint32(aq) >> 8)
	p = base.I64_extend_i32_u(ar)
	as = *(*float64)(unsafe.Add(a, uint32(ap)+8))
	if ar != 58 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	J = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	Fn2072(m, b+432, b+176)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto d
h:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Y&8 != 0 {
		goto o
	}
	if w < 1 {
		goto b
	}
	j = f
p:
	x = c + j
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if aS != l2 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if Z == base.I32_trunc_sat_f64_u(n) {
		g = j
		goto c
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(x+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aT = Fn2075(m, b+208, b+192)
	a = m.M
	if aT != 0 {
		g = j
		goto c
	}
q:
	aa = j + 20
	if aa < S {
		j = aa
		goto p
	}
	goto b
i:
	V = T
	goto j
o:
	if Y&32 == 0 {
		goto r
	}
	y = c + f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+19)))
	r = z & 31
	ab = int32(1) << (uint(z) % 32)
	if ab < 16 {
		s = 0
		goto e
	}
	if 15 < uint32(r) {
		goto s
	}
	d = base.F64_convert_i32_u(int32(5) << (uint(r) % 32))
t:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto f
	}
	s = base.I32_trunc_sat_f64_s(d)
e:
	A = int32(int64(y) + int64(int32(20)<<(uint(z)%32)))
	if s == 0 {
		goto u
	}
	base.MemoryFill(m, A, int32(0), s)
u:
	if v < 1 {
		goto v
	}
	t = 0
w:
	aU = *(*int32)(unsafe.Add(a, uint32(y+t*20)))
	ae = aU
x:
	k = ae & int32(int64(int32(2)<<(uint(r)%32))+int64(int32(-1)))
	if ab < 32769 {
		goto y
	}
	af = 2
	ag = A + int32(uint32(k)>>(uint(af)%32))*20 + k<<(uint(af)%32)&12
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aV != 0 {
		goto g
	}
	ah = t + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	B = ah
z:
	if B != v {
		t = B
		goto w
	}
v:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	aY = aX & 223
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(aY)
r:
	ak = c + f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+19)))
	al = int32(int64(ak) + int64(int32(20)<<(uint(C)%32)))
	am = l2
A:
	l = am & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if int32(1)<<(uint(C)%32) < 32769 {
		goto B
	}
	an = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(al+int32(uint32(l)>>(uint(an)%32))*20+l<<(uint(an)%32)&12)))
	D = aZ
C:
	if D == 0 {
		goto b
	}
	E = f + -20 + D*20
	F = c + E
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a1 != l2 {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ao == base.I32_trunc_sat_f64_u(n) {
		g = E
		goto c
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	a2 = Fn2075(m, b+240, b+224)
	a = m.M
	if a2 != 0 {
		g = E
		goto c
	}
D:
	am = l + 1
	goto A
f:
	if base.F64_lt(d, float64(0)) != 0 {
		goto E
	}
	ac = 2147483647
F:
	if base.F64_ne(d, d) != 0 {
		goto G
	}
	ad = ac
H:
	s = ad
	goto e
s:
	d = base.F64_convert_i32_s(int32(10) << (uint(r) % 32))
	goto t
E:
	ac = -2147483648
	goto F
G:
	ad = 0
	goto H
I:
	aj = t + 1
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(aj)
	B = aj
	goto z
g:
	ae = k + 1
	goto x
y:
	ai = A + k>>3*20 + k<<1&14
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if aW == 0 {
		goto I
	}
	goto g
B:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(al+l>>3*20+l<<1&14))))
	D = a0
	goto C
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = as
	goto d
}
func Fn616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, bW, b, f, J, an, aX, bX, ao, aY, aZ, a0, bY, a1, K, ap int32
	var o, bZ, b0, b1, b2, b3, u, a2, L, N, a3, a4, v, w, aq, b4 int32
	var b5, b6, a5, ar, O, as, a6, b7, at, a7, a8, a9, b8, ba, P, au int32
	var p, b9, ca, cb, cc, cd, x, bb, Q, R, bc, bd, e, c, h, d int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, av, be, bf, aw int32
	var ax, S, ay, bg, cq, az, bh, bi, bj, cr, bk, T, aA, q, cs, ct int32
	var cu, cv, cw, y, bl, U, V, bm, bn, z, A, aB, cx, aC, bo, bp int32
	var aD, aE, W, aF, bq, cy, aG, br, bs, bt, cz, bu, X, aH, r, cA int32
	var cB, cC, cD, cE, B, bv, Y, Z, bw, bx, C, D, aI, cF, aJ, by int32
	var bz, aK, aL, aa, aM, bA, cG, aN, bB, bC, bD, cH, bE, ab, aO, s int32
	var cI, cJ, cK, cL, cM, E, bF, ac, ad, bG, bH, F, G, aP, cN, aQ int32
	var bI, bJ, aR, aS, ae, aT, bK, cO, aU, bL, bM, bN, cP, bO, af, aV int32
	var t, cQ, cR, cS, cT, cU, H, bP, ag, ah, bQ, bR, ai, I, aW, cV int32
	var i int32
	var aj, bS, cW, ak, bT, cX, al, bU, cY, am, bV, cZ int64
	var c0, j, c1, k, c2, l, c3, n float64
	g = l1
	bW = m.G0
	b = bW - 176
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	J = f + l0
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	aX = an + 1
	bX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aX <= bX {
		v = l0
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aY = aX << 1
	aZ = aY << (uint(ao) % 32)
	a0 = int32(int64(aZ) + int64(int32(12)))
	if uint32(a0) < 8193 {
		goto s
	}
	bY = Fn1985(m, a0, 0)
	a = m.M
	u = bY
b:
	a2 = 2147483647
	if uint32(u) < uint32(a2) {
		goto t
	}
	L = a2
u:
	N = f + L
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	a3 = an << (uint(ao&31) % 32)
	if a3 == 0 {
		v = L
		goto h
	}
	a4 = 12
	base.MemoryCopy(m, N+a4, J+a4, a3)
	v = L
h:
	w = f + v
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if b4 == 0 {
		goto v
	}
	b5 = 92
	*(*uint16)(unsafe.Add(a, uint32(w+aq<<1)+12)) = uint16(b5)
w:
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + a5
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	O = ar + v
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	a6 = as + a5
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if a6 <= b7 {
		e = v
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(O)+8))
	a7 = a6 << 1
	a8 = a7 << (uint(at) % 32)
	a9 = int32(int64(a8) + int64(int32(12)))
	if uint32(a9) < 8193 {
		goto x
	}
	b8 = Fn1985(m, a9, 0)
	a = m.M
	x = b8
c:
	bb = 2147483647
	if uint32(x) < uint32(bb) {
		goto y
	}
	Q = bb
z:
	R = ar + Q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(R))) = as
	bc = as << (uint(at&31) % 32)
	if bc == 0 {
		e = Q
		goto i
	}
	bd = 12
	base.MemoryCopy(m, R+bd, O+bd, bc)
	e = Q
i:
	c = f + e
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g + -8 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto j
	case 4:
		goto D
	case 5:
		goto E
	case 26:
		goto F
	default:
	}
	if g != 92 {
		goto j
	}
F:
	if h == 0 {
		goto G
	}
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(g)
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
a:
	m.G0 = b + 176
	return i
s:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aZ)+int64(int32(19))))>>3))+uint32(_consts[71]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[5]))))
	ap = a1 * 12
	o = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[6])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[7])))
	if uint32(bZ) <= uint32(o) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[6]))) = o + K
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[8]))
	b2 = 254
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(o)>>4)))) = uint8(b2)
	if K == b0 {
		u = o
		goto b
	}
	base.MemoryFill(m, f+o, int32(0), K)
	u = o
	goto b
I:
	b3 = Fn1985(m, K, 0)
	a = m.M
	u = b3
	goto b
t:
	L = u
	goto u
v:
	b6 = 92
	*(*uint8)(unsafe.Add(a, uint32(w+aq)+12)) = uint8(b6)
	goto w
x:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(a8)+int64(int32(19))))>>3))+uint32(_consts[71]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[5]))))
	au = ba * 12
	p = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6])))
	b9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7])))
	if uint32(b9) <= uint32(p) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6]))) = p + P
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[8]))
	cc = 254
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(p)>>4)))) = uint8(cc)
	if P == ca {
		x = p
		goto c
	}
	base.MemoryFill(m, ar+p, int32(0), P)
	x = p
	goto c
J:
	cd = Fn1985(m, P, 0)
	a = m.M
	x = cd
	goto c
y:
	Q = x
	goto z
j:
	if h == 0 {
		goto K
	}
	co = 117
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(co)
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	av = g >> 12
	if 9 < av {
		goto M
	}
	j = base.F64_convert_i32_s(av + 48)
N:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aw = base.I32_trunc_sat_f64_s(j)
O:
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	S = ax + e
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	bg = ay + 1
	cq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bg <= cq {
		z = e
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bh = bg << 1
	bi = bh << (uint(az) % 32)
	bj = int32(int64(bi) + int64(int32(12)))
	if uint32(bj) < 8193 {
		goto P
	}
	cr = Fn1985(m, bj, 0)
	a = m.M
	y = cr
d:
	bl = 2147483647
	if uint32(y) < uint32(bl) {
		goto Q
	}
	U = bl
R:
	V = ax + U
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(V))) = ay
	bm = ay << (uint(az&31) % 32)
	if bm == 0 {
		z = U
		goto l
	}
	bn = 12
	base.MemoryCopy(m, V+bn, S+bn, bm)
	z = U
l:
	A = f + z
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cx == 0 {
		goto S
	}
	*(*uint16)(unsafe.Add(a, uint32(A+aB<<1)+12)) = uint16(aw)
T:
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
	aC = int32(uint32(g)>>8) & 15
	if 9 < uint32(aC) {
		goto U
	}
	k = base.F64_convert_i32_u(aC | 48)
V:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aD = base.I32_trunc_sat_f64_s(k)
W:
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	W = aE + z
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	bq = aF + 1
	cy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bq <= cy {
		C = z
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	br = bq << 1
	bs = br << (uint(aG) % 32)
	bt = int32(int64(bs) + int64(int32(12)))
	if uint32(bt) < 8193 {
		goto X
	}
	cz = Fn1985(m, bt, 0)
	a = m.M
	B = cz
e:
	bv = 2147483647
	if uint32(B) < uint32(bv) {
		goto Y
	}
	Y = bv
Z:
	Z = aE + Y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF
	bw = aF << (uint(aG&31) % 32)
	if bw == 0 {
		C = Y
		goto n
	}
	bx = 12
	base.MemoryCopy(m, Z+bx, W+bx, bw)
	C = Y
n:
	D = f + C
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	cF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if cF == 0 {
		goto aa
	}
	*(*uint16)(unsafe.Add(a, uint32(D+aI<<1)+12)) = uint16(aD)
ab:
	*(*int32)(unsafe.Add(a, uint32(D))) = aI + 1
	aJ = int32(uint32(g)>>4) & 15
	if 9 < uint32(aJ) {
		goto ac
	}
	l = base.F64_convert_i32_u(aJ | 48)
ad:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aK = base.I32_trunc_sat_f64_s(l)
ae:
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = aL + C
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	bA = aM + 1
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bA <= cG {
		F = C
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bB = bA << 1
	bC = bB << (uint(aN) % 32)
	bD = int32(int64(bC) + int64(int32(12)))
	if uint32(bD) < 8193 {
		goto af
	}
	cH = Fn1985(m, bD, 0)
	a = m.M
	E = cH
f:
	bF = 2147483647
	if uint32(E) < uint32(bF) {
		goto ag
	}
	ac = bF
ah:
	ad = aL + ac
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM
	bG = aM << (uint(aN&31) % 32)
	if bG == 0 {
		F = ac
		goto p
	}
	bH = 12
	base.MemoryCopy(m, ad+bH, aa+bH, bG)
	F = ac
p:
	G = f + F
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	cN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if cN == 0 {
		goto ai
	}
	*(*uint16)(unsafe.Add(a, uint32(G+aP<<1)+12)) = uint16(aK)
aj:
	*(*int32)(unsafe.Add(a, uint32(G))) = aP + 1
	aQ = g & 15
	if 9 < uint32(aQ) {
		goto ak
	}
	n = base.F64_convert_i32_u(aQ | 48)
al:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aR = base.I32_trunc_sat_f64_s(n)
am:
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = aS + F
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	bK = aT + 1
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bK <= cO {
		ai = F
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bL = bK << 1
	bM = bL << (uint(aU) % 32)
	bN = int32(int64(bM) + int64(int32(12)))
	if uint32(bN) < 8193 {
		goto an
	}
	cP = Fn1985(m, bN, 0)
	a = m.M
	H = cP
g:
	bP = 2147483647
	if uint32(H) < uint32(bP) {
		goto ao
	}
	ag = bP
ap:
	ah = aS + ag
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(ah))) = aT
	bQ = aT << (uint(aU&31) % 32)
	if bQ == 0 {
		ai = ag
		goto r
	}
	bR = 12
	base.MemoryCopy(m, ah+bR, ae+bR, bQ)
	ai = ag
r:
	I = f + ai
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	cV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if cV == 0 {
		goto aq
	}
	*(*uint16)(unsafe.Add(a, uint32(I+aW<<1)+12)) = uint16(aR)
ar:
	*(*int32)(unsafe.Add(a, uint32(I))) = aW + 1
	i = ai
	goto a
E:
	if h == 0 {
		goto as
	}
	cm = 114
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(cm)
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
D:
	if h == 0 {
		goto au
	}
	ck = 102
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(ck)
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
C:
	if h == 0 {
		goto aw
	}
	ci = 110
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(ci)
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
B:
	if h == 0 {
		goto ay
	}
	cg = 116
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(cg)
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
A:
	if h == 0 {
		goto aA
	}
	ce = 98
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(ce)
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
G:
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(g)
	goto H
aA:
	cf = 98
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cf)
	goto aB
ay:
	ch = 116
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(ch)
	goto az
aw:
	cj = 110
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cj)
	goto ax
au:
	cl = 102
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cl)
	goto av
as:
	cn = 114
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cn)
	goto at
K:
	cp = 117
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cp)
	goto L
M:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(av)
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	bS = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	cW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cW
	Fn2085(m, b+128, b+112, b+96)
	a = m.M
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	j = c0
	goto N
k:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aC
	}
	be = 2147483647
aD:
	if base.F64_ne(j, j) != 0 {
		goto aE
	}
	bf = be
aF:
	aw = bf
	goto O
aC:
	be = -2147483648
	goto aD
aE:
	bf = 0
	goto aF
P:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bi)+int64(int32(19))))>>3))+uint32(_consts[71]))))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[5]))))
	aA = bk * 12
	q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[6])))
	cs = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[7])))
	if uint32(cs) <= uint32(q) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[6]))) = q + T
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[8]))
	cv = 254
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(q)>>4)))) = uint8(cv)
	if T == ct {
		y = q
		goto d
	}
	base.MemoryFill(m, ax+q, int32(0), T)
	y = q
	goto d
aG:
	cw = Fn1985(m, T, 0)
	a = m.M
	y = cw
	goto d
Q:
	U = y
	goto R
S:
	*(*uint8)(unsafe.Add(a, uint32(A+aB)+12)) = uint8(aw)
	goto T
U:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(aC)
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	bT = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	cX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	Fn2085(m, b+128, b+80, b+64)
	a = m.M
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	k = c1
	goto V
m:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aH
	}
	bo = 2147483647
aI:
	if base.F64_ne(k, k) != 0 {
		goto aJ
	}
	bp = bo
aK:
	aD = bp
	goto W
aH:
	bo = -2147483648
	goto aI
aJ:
	bp = 0
	goto aK
X:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bs)+int64(int32(19))))>>3))+uint32(_consts[71]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(bu<<1)+uint32(_consts[5]))))
	aH = bu * 12
	r = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6])))
	cA = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[7])))
	if uint32(cA) <= uint32(r) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6]))) = r + X
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[8]))
	cD = 254
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(r)>>4)))) = uint8(cD)
	if X == cB {
		B = r
		goto e
	}
	base.MemoryFill(m, aE+r, int32(0), X)
	B = r
	goto e
aL:
	cE = Fn1985(m, X, 0)
	a = m.M
	B = cE
	goto e
Y:
	Y = B
	goto Z
aa:
	*(*uint8)(unsafe.Add(a, uint32(D+aI)+12)) = uint8(aD)
	goto ab
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(aJ)
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	bU = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	cY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cY
	Fn2085(m, b+128, b+48, b+32)
	a = m.M
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	l = c2
	goto ad
o:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aM
	}
	by = 2147483647
aN:
	if base.F64_ne(l, l) != 0 {
		goto aO
	}
	bz = by
aP:
	aK = bz
	goto ae
aM:
	by = -2147483648
	goto aN
aO:
	bz = 0
	goto aP
af:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bC)+int64(int32(19))))>>3))+uint32(_consts[71]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[5]))))
	aO = bE * 12
	s = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6])))
	cI = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[7])))
	if uint32(cI) <= uint32(s) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6]))) = s + ab
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[8]))
	cL = 254
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(s)>>4)))) = uint8(cL)
	if ab == cJ {
		E = s
		goto f
	}
	base.MemoryFill(m, aL+s, int32(0), ab)
	E = s
	goto f
aQ:
	cM = Fn1985(m, ab, 0)
	a = m.M
	E = cM
	goto f
ag:
	ac = E
	goto ah
ai:
	*(*uint8)(unsafe.Add(a, uint32(G+aP)+12)) = uint8(aK)
	goto aj
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(aQ)
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	bV = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	Fn2085(m, b+128, b+16, b)
	a = m.M
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	n = c3
	goto al
q:
	if base.F64_lt(n, float64(0)) != 0 {
		goto aR
	}
	bI = 2147483647
aS:
	if base.F64_ne(n, n) != 0 {
		goto aT
	}
	bJ = bI
aU:
	aR = bJ
	goto am
aR:
	bI = -2147483648
	goto aS
aT:
	bJ = 0
	goto aU
an:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bM)+int64(int32(19))))>>3))+uint32(_consts[71]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[5]))))
	aV = bO * 12
	t = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[6])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[7])))
	if uint32(cQ) <= uint32(t) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[6]))) = t + af
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[8]))
	cT = 254
	*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(t)>>4)))) = uint8(cT)
	if af == cR {
		H = t
		goto g
	}
	base.MemoryFill(m, aS+t, int32(0), af)
	H = t
	goto g
aV:
	cU = Fn1985(m, af, 0)
	a = m.M
	H = cU
	goto g
ao:
	ag = H
	goto ap
aq:
	*(*uint8)(unsafe.Add(a, uint32(I+aW)+12)) = uint8(aR)
	goto ar
}
func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, W, i, x, d, y, X, Y, z, A, Z, aa, n, B, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, o, am, an, p, ao, ap int64
	var aq, ar, C, D, as, at, E, au, av, F, aw, ax, q, ay, az, G int64
	var aA int64
	var aB, b, j, f, aC, aD, aE, H, aF, aG, aH, I, aI, aJ, aK, r int32
	var aL, aM, aN, k, aO, aP, aQ, aR, aS, aT, aU, g, J, aV, s, aW int32
	var aX, aY, l, aZ, K, a0, a1 int32
	var a2, a3, t, L, u, N, O, P, v, a4, a5, Q, R, S, T, U float64
	var w, a6, h, V float64
	e = 0
	aB = m.G0
	b = aB - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = j + base.I32_trunc_sat_f64_u(a2)
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aC) < 2 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aD) < 2 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(j+aE)+8))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
p:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aG != 0 {
		goto q
	}
r:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	z = 4675765556094173184
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	Fn1182(m, b+384, b+240, b+224)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+384))
	n = *(*int64)(unsafe.Add(a, uint32(b)+392))
	B = n & 4294967295
	if B != 0 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(L) != 0 {
		goto i
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn659(m, l0, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
j:
	m.G0 = b + 400
	return
d:
	Fn1983(m, 42, 51344)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn664(m, b+288, b+128, b+112)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aR != 0 {
		goto s
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(a4) == 0 {
		goto e
	}
s:
	C = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn662(m, b+384, b+96, b+80, 378559351)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if aT != 2 {
		goto l
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(a5) != 0 {
		goto l
	}
	Fn1983(m, 42, 51272)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1983(m, 42, 51200)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1983(m, 42, 7248)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+aH)))
	if d != 0 {
		goto u
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	goto c
o:
	if c&4398046511104 == 0 {
		goto v
	}
	H = b + 384
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	i = W
	t = a3
w:
	if i == 0 {
		goto b
	}
	if i != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto b
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = t
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF == 0 {
		goto r
	}
	goto p
v:
	i = int64(uint64(c)>>43) & 255
	t = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto w
u:
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		I = b + 384
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
i:
	if B != 6 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	Fn1298(m, b+384, b+208, b+192, b+176, b+160)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+384))
	o = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = u
	if 1 < uint64(o+-1) {
		goto y
	}
	N = float64(0)
	if base.F64_gt(u, N)|base.F64_lt(u, N) == 1 {
		goto k
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
y:
	if o == 0 {
		goto m
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	r = b + 144
	p = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if p != 1 {
		goto z
	}
	O = *(*float64)(unsafe.Add(a, uint32(r)))
	P = float64(0)
	k = base.F64_gt(O, P) | base.F64_lt(O, P)
f:
	if k != 0 {
		goto k
	}
	goto m
z:
	v = *(*float64)(unsafe.Add(a, uint32(r)))
	if p&-129 == 67 {
		aL = 0
		aM = *(*int32)(unsafe.Add(a, _consts[3]))
		aN = *(*int32)(unsafe.Add(a, uint32(aM+base.I32_trunc_sat_f64_u(v))))
		k = base.B2i32(aN != aL)
		goto f
	}
	if p == 4 {
		k = base.F64_ne(v, float64(0))
		goto f
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(v) != 0)
	goto f
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto j
l:
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	g = base.I32_wrap_i64(E)
	if g&-129 == 67 {
		goto d
	}
	if g < 6 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+320))
	J = base.I32_trunc_sat_f64_u(Q)
	if base.B2i32(g == 7)&base.B2i32(J == 0) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = Q
	if g == 7 {
		K = J
		goto n
	}
	if g != 33 {
		goto A
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	Fn782(m, b+384, b+64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(F+-1) {
		goto B
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+384))
	S = float64(0)
	h = base.F64_convert_i32_u(base.F64_gt(R, S) | base.F64_lt(R, S) ^ 1)
g:
	V = float64(0)
	if base.F64_gt(h, V)|base.F64_lt(h, V) == 1 {
		goto d
	}
	goto e
n:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+K)+4)))
	h = base.F64_convert_i32_u(a0 & 1)
	goto g
A:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn653(m, b+368, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	if base.I32_wrap_i64(G) != 7 {
		goto e
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	K = base.I32_trunc_sat_f64_u(a6)
	goto n
B:
	if base.B2i32(F == 0) != 0 {
		h = base.F64_convert_i32_u(int32(1))
		goto g
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	s = b + 48
	q = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if q != 1 {
		goto C
	}
	T = *(*float64)(unsafe.Add(a, uint32(s)))
	U = float64(0)
	l = base.F64_gt(T, U) | base.F64_lt(T, U)
h:
	h = base.F64_convert_i32_u(base.B2i32(l == 0))
	goto g
C:
	w = *(*float64)(unsafe.Add(a, uint32(s)))
	if q&-129 == 67 {
		aW = 0
		aX = *(*int32)(unsafe.Add(a, _consts[3]))
		aY = *(*int32)(unsafe.Add(a, uint32(aX+base.I32_trunc_sat_f64_u(w))))
		l = base.B2i32(aY != aW)
		goto h
	}
	if q == 4 {
		l = base.F64_ne(w, float64(0))
		goto h
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(w) != 0)
	goto h
}
func Fn674(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, ad, h, q, B, e, C, ae, af, D, E, ag, ah, r, F int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, G, at, au, s, i int64
	var av, aw, H, ax, ay, t, az, aA, I, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, J, aL, aM, u, K, L, aN, aO int64
	var aP, b, j, g, aQ, aR, aS, N, aT, aU, aV, O, aW, aX, aY, v int32
	var aZ, a0, a1, l, a2, a3, n, c, a4, w, a5, a6, a7, o, a8, P int32
	var a9, ba, bb, Q, R, bc, bd, be, bf, bg int32
	var bh, bi, p, x, S, T, U, V, W, y, z, X, Y, Z, aa, A float64
	var bj, k, ab, bk, bl, ac, bm float64
	f = 0
	aP = m.G0
	b = aP - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	bh = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = j + base.I32_trunc_sat_f64_u(bh)
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aQ) < 2 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aR) < 2 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+aS)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto r
	}
	x = base.F64_reinterpret_i64(d)
	q = 1
i:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = x
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aU != 0 {
		goto t
	}
s:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
c:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	D = 4675806238024400896
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	Fn1182(m, b+384, b+240, b+224)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+384))
	r = *(*int64)(unsafe.Add(a, uint32(b)+392))
	F = r & 4294967295
	if F != 0 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto j
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn684(m, l0, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
d:
	m.G0 = b + 400
	return
u:
	Fn1983(m, 42, 50784)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1983(m, 42, 5720)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	z = *(*float64)(unsafe.Add(a, uint32(b)+320))
	n = base.I32_trunc_sat_f64_u(z)
	i = *(*int64)(unsafe.Add(a, uint32(b)+328))
	c = base.I32_wrap_i64(i)
	if c&-129 == 67 {
		goto e
	}
	if c < 6 {
		goto e
	}
	if base.B2i32(c == 7)&base.B2i32(n == 0) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = z
	if c == 7 {
		P = n
		goto m
	}
	if c != 33 {
		goto v
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn782(m, b+384, b+128)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(H+-1) {
		goto w
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+384))
	Y = float64(0)
	k = base.F64_convert_i32_u(base.F64_gt(X, Y) | base.F64_lt(X, Y) ^ 1)
f:
	ab = float64(0)
	if base.F64_gt(k, ab)|base.F64_lt(k, ab) != 1 {
		goto n
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
x:
	if i != 7 {
		goto y
	}
	if n == 0 {
		goto k
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = z
	if c == 7 {
		Q = n
		goto o
	}
	if c != 33 {
		goto z
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	Fn655(m, b+352, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+352))
	u = aI
	ac = bk
A:
	if base.I32_wrap_i64(u) == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ac
B:
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn597(m, b+384, b+48, b+32)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_eq(bm, float64(0)) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
C:
	Fn1983(m, 42, 50712)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1983(m, 42, 7248)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if d&4398046511104 == 0 {
		goto D
	}
	N = b + 384
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+384))
	p = bi
	h = ad
E:
	if h == 0 {
		goto b
	}
	if h != 7 {
		x = p
		q = h
		goto i
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto b
	}
	x = p
	q = h
	goto i
D:
	p = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	h = int64(uint64(d)>>43) & 255
	goto E
t:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aV)))
	if e == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = C
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		O = b + 384
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
j:
	if F != 6 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	Fn1298(m, b+304, b+208, b+192, b+176, b+160)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(G+-1) {
		goto F
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+304))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto l
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
F:
	if G == 0 {
		goto q
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	v = b + 144
	s = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if s != 1 {
		goto G
	}
	V = *(*float64)(unsafe.Add(a, uint32(v)))
	W = float64(0)
	l = base.F64_gt(V, W) | base.F64_lt(V, W)
g:
	if l != 0 {
		goto l
	}
	goto q
G:
	y = *(*float64)(unsafe.Add(a, uint32(v)))
	if s&-129 == 67 {
		aZ = 0
		a0 = *(*int32)(unsafe.Add(a, _consts[3]))
		a1 = *(*int32)(unsafe.Add(a, uint32(a0+base.I32_trunc_sat_f64_u(y))))
		l = base.B2i32(a1 != aZ)
		goto g
	}
	if s == 4 {
		l = base.F64_ne(y, float64(0))
		goto g
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(y) != 0)
	goto g
e:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	if i == 0 {
		goto k
	}
	goto x
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
m:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(j+P)+4)))
	k = base.F64_convert_i32_u(a9 & 1)
	goto f
v:
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	Fn653(m, b+368, b+96)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	if base.I32_wrap_i64(I) != 7 {
		goto n
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+352))
	P = base.I32_trunc_sat_f64_u(bj)
	goto m
w:
	if base.B2i32(H == 0) != 0 {
		k = base.F64_convert_i32_u(int32(1))
		goto f
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	w = b + 112
	t = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if t != 1 {
		goto H
	}
	Z = *(*float64)(unsafe.Add(a, uint32(w)))
	aa = float64(0)
	o = base.F64_gt(Z, aa) | base.F64_lt(Z, aa)
h:
	k = base.F64_convert_i32_u(base.B2i32(o == 0))
	goto f
H:
	A = *(*float64)(unsafe.Add(a, uint32(w)))
	if t&-129 == 67 {
		a5 = 0
		a6 = *(*int32)(unsafe.Add(a, _consts[3]))
		a7 = *(*int32)(unsafe.Add(a, uint32(a6+base.I32_trunc_sat_f64_u(A))))
		o = base.B2i32(a7 != a5)
		goto h
	}
	if t == 4 {
		o = base.F64_ne(A, float64(0))
		goto h
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto h
p:
	Fn1030(m, b+256, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto B
o:
	R = j + Q
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	bc = *(*int32)(unsafe.Add(a, uint32(R)+8))
	u = aM
	ac = base.F64_convert_i32_s(bc)
	goto A
z:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	Fn653(m, b+384, b+64)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	if base.I32_wrap_i64(J) != 7 {
		goto p
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+368))
	Q = base.I32_trunc_sat_f64_u(bl)
	goto o
}
func Fn686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aU, b, W, aV, X, r, B, aW, C, aX, aY, D, aZ, Y, a0, Z int32
	var aa, E, F, G, p, H, I, J, ab, K, e, ac, ad, a1, a2, ae int32
	var af, L, a3, a4, a5, ag, N, a6, a7, O, a8, ah, ai, s, P, j int32
	var a9, ba, bb, bc, bd, be, aj, Q, ak, R, k, bf, bg, al, am, an int32
	var ao, ap, aq, ar, as, bh, at, au, av, aw, t, u, bi, v, w, ax int32
	var x, S, l, bj, bk, bl, bm, bn, bo, ay, T, az, U, aA, aB, aC int32
	var bp, aD, d, aE, aF, bq, aG, aH, aI, aJ, aK int32
	var br, bs, y, bt, aL, aM, bu, bv, aN, bw, bx, by, V, bz, bA, n int64
	var aO, aP, bB, z, h, aQ, aR, bC int64
	var i, c, aS, aT, q, f, A, o, g float64
	_, _, _ = aZ, a4, bi
	aU = m.G0
	b = aU - 192
	m.G0 = b
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	W = Fn1190(m, b+144)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = 195
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = base.B2i32(base.I32_wrap_i64(y) == X) & base.B2i32(base.I32_wrap_i64(bt) == X)
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = base.I32_trunc_sat_f64_u(i)
	aW = *(*int32)(unsafe.Add(a, _consts[72]))
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = base.I32_trunc_sat_f64_u(c)
	if aW != C {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[73]))
	if aX != B {
		goto b
	}
	aY = 0
	D = *(*int32)(unsafe.Add(a, _consts[74]))
	if D == aY {
		goto b
	}
	aZ = 0
	Y = *(*int32)(unsafe.Add(a, _consts[75]))
	aL = *(*int64)(unsafe.Add(a, _consts[76]))
	aS = *(*float64)(unsafe.Add(a, _consts[77]))
	if r != 0 {
		t = D
		u = Y
		z = aL
		A = aS
		goto c
	}
	v = D
	w = Y
	h = aL
	o = aS
d:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[5]))))
	S = ax * 12
	l = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	bj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	if uint32(bj) <= uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))) = l + x
	bk = *(*int32)(unsafe.Add(a, _consts[8]))
	bl = -2
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(l)>>4)))) = uint8(bl)
	if x == 0 {
		ay = l
		goto h
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, bn+l, bm, x)
	T = l
u:
	az = 2147483647
	if uint32(T) < uint32(az) {
		goto v
	}
	U = az
w:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto i
	}
	aC = base.I32_trunc_sat_f64_s(c)
x:
	bp = 0
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	d = aD + U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	bC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	aE = Fn2088(m, b+16, b)
	a = m.M
	if aE != 2 {
		aG = aE
		goto j
	}
	if base.I32_wrap_i64(h) == 2 {
		goto e
	}
	if h&4294967167 != 67 {
		goto e
	}
	aF = base.I32_trunc_sat_f64_u(o)
	if aF != 0 {
		goto y
	}
	g = float64(0)
k:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aJ = base.I32_trunc_sat_f64_s(g)
z:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(U)
	m.G0 = b + 192
	return
g:
	return
c:
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = B
	*(*int32)(unsafe.Add(a, _consts[72])) = C
	*(*int32)(unsafe.Add(a, _consts[74])) = t
	*(*int64)(unsafe.Add(a, _consts[76])) = z
	*(*float64)(unsafe.Add(a, _consts[77])) = A
	*(*int32)(unsafe.Add(a, _consts[75])) = u
	v = t
	w = u
	h = z
	o = A
	goto d
b:
	if r == 0 {
		goto a
	}
	a0 = 0
	Z = *(*int32)(unsafe.Add(a, _consts[79]))
	if Z == a0 {
		goto a
	}
	aa = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	G = aa
	H = Z
	J = aa
	F = G
	p = H
	I = J
A:
	ab = F + 1
	if ab < F {
		goto B
	}
	K = ab
C:
	if K != 512 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E+p))) = 0
D:
	e = E + p
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ad != C {
		goto E
	}
	if ac == B {
		goto F
	}
E:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(ad)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	bu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	a1 = Fn2075(m, b+128, b+112)
	a = m.M
	if a1 == 0 {
		goto m
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(ac)
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	a2 = Fn2075(m, b+96, b+80)
	a = m.M
	if a2 == 0 {
		goto m
	}
F:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I == 0 {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(E+I))) = a3
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	*(*int32)(unsafe.Add(a, _consts[79])) = p
G:
	if L == 0 {
		goto a
	}
	if ae != 0 {
		goto H
	}
	V = 1
I:
	aT = base.F64_convert_i32_s(ae)
	if r != 0 {
		t = L
		u = af
		z = V
		A = aT
		goto c
	}
	v = L
	w = af
	h = V
	o = aT
	goto d
a:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	N = Fn854(m, b+64, W)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto g
	}
	a7 = 0
	O = *(*int32)(unsafe.Add(a, _consts[80]))
	n = *(*int64)(unsafe.Add(a, _consts[81]))
	q = *(*float64)(unsafe.Add(a, _consts[82]))
	if r == a7 {
		v = N
		w = O
		h = n
		o = q
		goto d
	}
	a8 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[5]))))
	P = ai * 12
	j = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	if uint32(a9) <= uint32(j) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))) = j + s
	ba = *(*int32)(unsafe.Add(a, _consts[8]))
	bb = -2
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(j)>>4)))) = uint8(bb)
	if s == 0 {
		aj = j
		goto n
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, bd+j, bc, s)
	Q = j
K:
	ak = 2147483647
	if uint32(Q) < uint32(ak) {
		goto L
	}
	R = ak
M:
	k = ah + R
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if base.F64_gt(c, float64(-2.147483649e+09)) == bf {
		goto o
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto o
	}
	an = base.I32_trunc_sat_f64_s(c)
N:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = an
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aq = base.I32_trunc_sat_f64_s(i)
O:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	bB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	ar = Fn2088(m, b+48, b+32)
	a = m.M
	if ar != 2 {
		at = ar
		goto q
	}
	if base.I32_wrap_i64(n) == 2 {
		goto f
	}
	if n&4294967167 != 67 {
		goto f
	}
	as = base.I32_trunc_sat_f64_u(q)
	if as != 0 {
		goto P
	}
	f = float64(0)
r:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aw = base.I32_trunc_sat_f64_s(f)
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aw
	*(*uint16)(unsafe.Add(a, uint32(k)+20)) = uint16(O)
	*(*int32)(unsafe.Add(a, _consts[79])) = R
	t = N
	u = O
	z = n
	A = q
	goto c
B:
	K = 2147483647
	goto C
m:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag != 0 {
		G = K
		H = ag
		J = p
		F = G
		p = H
		I = J
		goto A
	}
	goto a
H:
	V = 72
	goto I
n:
	Q = aj
	goto K
J:
	be = Fn1985(m, s, a8)
	a = m.M
	aj = be
	goto n
L:
	R = Q
	goto M
o:
	if base.F64_lt(c, float64(0)) != 0 {
		goto R
	}
	al = 2147483647
S:
	if base.F64_ne(c, c) != 0 {
		goto T
	}
	am = al
U:
	an = am
	goto N
R:
	al = -2147483648
	goto S
T:
	am = 0
	goto U
p:
	if base.F64_lt(i, float64(0)) != 0 {
		goto V
	}
	ao = 2147483647
W:
	if base.F64_ne(i, i) != 0 {
		goto X
	}
	ap = ao
Y:
	aq = ap
	goto O
V:
	ao = -2147483648
	goto W
X:
	ap = 0
	goto Y
f:
	f = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(q))
	goto r
q:
	if at != 0 {
		f = float64(0)
		goto r
	}
	goto f
P:
	bh = *(*int32)(unsafe.Add(a, uint32(ah+as)))
	at = base.B2i32(bh == 0)
	goto q
s:
	if base.F64_lt(f, float64(0)) != 0 {
		goto Z
	}
	au = 2147483647
aa:
	if base.F64_ne(f, f) != 0 {
		goto ab
	}
	av = au
ac:
	aw = av
	goto Q
Z:
	au = -2147483648
	goto aa
ab:
	av = 0
	goto ac
h:
	T = ay
	goto u
t:
	bo = Fn1985(m, x, 0)
	a = m.M
	ay = bo
	goto h
v:
	U = T
	goto w
i:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ad
	}
	aA = 2147483647
ae:
	if base.F64_ne(c, c) != 0 {
		goto af
	}
	aB = aA
ag:
	aC = aB
	goto x
ad:
	aA = -2147483648
	goto ae
af:
	aB = 0
	goto ag
e:
	g = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(o))
	goto k
j:
	if aG != 0 {
		g = float64(0)
		goto k
	}
	goto e
y:
	bq = *(*int32)(unsafe.Add(a, uint32(aD+aF)))
	aG = base.B2i32(bq == 0)
	goto j
l:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ah
	}
	aH = 2147483647
ai:
	if base.F64_ne(g, g) != 0 {
		goto aj
	}
	aI = aH
ak:
	aJ = aI
	goto z
ah:
	aH = -2147483648
	goto ai
aj:
	aI = 0
	goto ak
}
func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, N, ay, az, O, e, aA, aB, aC, z, h, aD, j, P, Q, aE int64
	var aF, aG, aH, aI, R, aJ, aK, aL, S, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, A, T, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, U, bb, bc, bd, be, bf int64
	var bg, b, bh, B, bi, bj, C, bk, V, q, D, W, X, f, Y, c int32
	var E, bl, bm, bn, Z, aa, bo, r, s, F, ab, ac, ad, ae, G, bp int32
	var bq, br, bs, bt, bu, bv, bw, af, ag, bx, ah, t, by, u, ai, bz int32
	var v, aj, l, ak, al, n, H, bA, I, J, bB, am, an, ao, bC, ap int32
	var aq, bD, ar, bE, bF int32
	var bG, bH, K, bI, k, w, d, as, at, au, o, av, bJ, bK, i, bL float64
	var x, y, g, aw, L, ax float64
	p = 0
	bg = m.G0
	b = bg - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh != 0 {
		goto q
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l3))) = N
q:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	B = Fn721(m, b+320)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bj != 6 {
		goto r
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	Fn723(m, l0, b+304, b+288, b+272, b+256)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if B == 0 {
		goto s
	}
	V = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	D = q + 4
	bG = *(*float64)(unsafe.Add(a, uint32(l0)))
	W = base.I32_trunc_sat_f64_u(bG)
	X = q + W
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = q + base.I32_trunc_sat_f64_u(bH)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = V
	E = V
t:
	switch C + -67 {
	case 0:
		goto h
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto u
	case 5:
		goto v
	case 14:
		goto w
	default:
	}
	if C == 195 {
		goto h
	}
u:
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	at = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = at
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	Fn647(m, b+480, b+208, b+192)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	o = at
e:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = o
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	aR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	Fn1921(m, b+480, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+488))
	T = A & 4294967295
	av = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if 4294967293 < uint32(C+-89) {
		goto i
	}
	if T != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = av
x:
	switch Y + -72 {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto z
	case 9:
		goto A
	default:
	}
	if Y == 0 {
		goto B
	}
z:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = o
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l0)))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	be = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	Fn650(m, b+480, b+32, b+16, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
f:
	ar = c + 1
	if B != ar {
		c = ar
		E = E + 8
		goto t
	}
s:
	m.G0 = b + 496
	return
a:
	return
B:
	Fn1983(m, 42, 48960)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1983(m, 42, 43472)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	au = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = au
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	Fn688(m, b+464, b+240, b+224)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	o = au
	goto e
w:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != -1 {
		G = aa
		goto j
	}
	w = float64(0)
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = *(*int32)(unsafe.Add(a, uint32(q+(bo-r)+-4)))
	if s < 0 {
		d = w
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if -1 < F {
		goto C
	}
	if s < r {
		d = w
		goto c
	}
	ab = s - r
	if 0 <= ab {
		ac = ab
		goto k
	}
	d = w
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto l
	}
	G = base.I32_trunc_sat_f64_s(d)
j:
	if uint32(c) < uint32(G) {
		goto D
	}
	as = float64(0)
	P = 0
E:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = as
	o = base.F64_convert_i32_u(c)
	goto e
v:
	K = float64(0)
	z = 0
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bl) <= uint32(c) {
		k = K
		j = z
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bm) <= uint32(c) {
		k = K
		j = z
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int64)(unsafe.Add(a, uint32(D+(E+bn)+-4)))
	if h == 0 {
		k = K
		j = z
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto F
	}
	k = base.F64_reinterpret_i64(h)
	j = 1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = k
	o = base.F64_convert_i32_u(c)
	goto e
F:
	if h&4398046511104 != 0 {
		Z = b + 480
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
		bI = *(*float64)(unsafe.Add(a, uint32(b)+480))
		k = bI
		j = aD
		goto b
	}
	k = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	j = int64(uint64(h)>>43) & 255
	goto b
k:
	d = base.F64_convert_i32_u(ac)
	goto c
C:
	if s < F+r {
		d = w
		goto c
	}
	ac = F
	goto k
l:
	if base.F64_lt(d, float64(0)) != 0 {
		goto G
	}
	ad = 2147483647
H:
	if base.F64_ne(d, d) != 0 {
		goto I
	}
	ae = ad
J:
	G = ae
	goto j
G:
	ad = -2147483648
	goto H
I:
	ae = 0
	goto J
D:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(D+(c+bp)))))
	as = base.F64_convert_i32_u(bq)
	P = 1
	goto E
i:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = av
	if T != 1 {
		goto K
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
L:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	goto x
K:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	Fn740(m, b+352, b+96)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto L
A:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if a3 != 1 {
		goto M
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	i = bJ
N:
	af = *(*int32)(unsafe.Add(a, uint32(X)))
	if af != -1 {
		ao = af
		goto O
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ag = b + 64
	bx = 0
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	bL = *(*float64)(unsafe.Add(a, uint32(ag)))
	t = ah + base.I32_trunc_sat_f64_u(bL)
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ai = by - u + ah
	bz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bz&2147483647 == 2147483646 {
		am = bx
		goto m
	}
	x = float64(0)
	v = *(*int32)(unsafe.Add(a, uint32(ai+-4)))
	if v < 0 {
		g = x
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if -1 < aj {
		J = aj
		goto n
	}
	ba = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	l = base.I32_wrap_i64(ba)
	if 83 <= l {
		goto P
	}
	n = 1
g:
	H = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if -1 < H {
		goto Q
	}
	if v < u {
		g = x
		goto d
	}
	y = base.F64_floor(base.F64_div(base.F64_convert_i32_s(v-u), base.F64_convert_i32_u(n)))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto o
	}
	I = base.I32_trunc_sat_f64_s(y)
R:
	if I < 0 {
		g = x
		goto d
	}
	J = I
n:
	g = base.F64_convert_i32_u(J)
d:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto p
	}
	an = base.I32_trunc_sat_f64_s(g)
S:
	ao = an
O:
	if uint32(ao) <= uint32(c) {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
U:
	*(*uint8)(unsafe.Add(a, uint32(D+(c+bC)))) = uint8(aq)
	goto f
y:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	Fn2059(m, W, c, b+48)
	a = m.M
	goto f
M:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bv != 1 {
		goto V
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a5
W:
	bK = *(*float64)(unsafe.Add(a, uint32(b)+480))
	i = bK
	goto N
V:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	Fn740(m, b+480, b+80)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto W
m:
	an = am
	goto S
P:
	if !(85 <= uint32(l)) {
		n = 2
		goto g
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto g
	}
	if l == 90 {
		goto X
	}
	ak = 8
Y:
	if l == 89 {
		goto Z
	}
	al = ak
aa:
	n = al
	goto g
X:
	ak = 4
	goto Y
Z:
	al = 2
	goto aa
o:
	bA = Fn1972(m, y)
	a = m.M
	I = bA
	goto R
Q:
	if H*n+u <= v {
		J = H
		goto n
	}
	g = x
	goto d
p:
	bB = Fn1972(m, g)
	a = m.M
	am = bB
	goto m
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ap = 0
		goto ab
	}
	aw = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aw)), i)
	if base.F64_lt(L, float64(0)) != 0 {
		goto ac
	}
	ax = L
ad:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ax))
ab:
	aq = ap
	goto U
ac:
	ax = base.F64_add(L, aw)
	goto ad
}
func Fn782(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, aw, h, u, O, d, P, ax, ay, Q, R, az, aA, v, S int64
	var T, aB, aC, U, aD, aE, w, aF, aG, V, aH, aI, aJ, aK, aL, aM int64
	var x, aN, aO, y, W, aP, aQ, X, aR, aS, z, aT, aU, Y, aV, o int64
	var aW, aX int64
	var aY, b, i, e, aZ, a0, a1, Z, a2, a3, a4, aa, a5, j, ab, a6 int32
	var A, a7, a8, a9, p, ba, ac, bb, bc, B, bd, be, bf, q, C, k int32
	var ad, bg, D, bh, bi, bj, r, bk, ae, bl, bm, bn, bo, bp int32
	var bq, br, s, E, af, F, ag, ah, ai, aj, ak, G, bs, f, H, al float64
	var I, am, an, ao, J, ap, K, aq, ar, as, at, au, L, bt, g, N float64
	var av, t, l float64
	n = 0
	aY = m.G0
	b = aY - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = i + base.I32_trunc_sat_f64_u(bq)
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aZ) < 2 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(a0) < 2 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(i+a1)+8))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto p
	}
	E = base.F64_reinterpret_i64(c)
	u = 1
k:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = E
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a3 != 0 {
		goto r
	}
q:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
c:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	Q = 4675777650722078720
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	az = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	Fn1182(m, b+304, b+208, b+192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+304))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	S = v & 4294967295
	if S != 0 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto l
	}
	F = float64(0)
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	j = base.I32_wrap_i64(T)
	if j&-129 == 67 {
		l = F
		goto d
	}
	if j < 6 {
		l = F
		goto d
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ab = base.I32_trunc_sat_f64_u(ag)
	if base.B2i32(j == 7)&base.B2i32(ab == 0) != 0 {
		l = F
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ag
	if j == 7 {
		ac = ab
		goto m
	}
	if j != 33 {
		goto s
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn782(m, b+304, b+32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(U+-1) {
		goto t
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ai = float64(0)
	f = base.F64_convert_i32_u(base.F64_gt(ah, ai) | base.F64_lt(ah, ai) ^ 1)
e:
	H = float64(0)
	if base.F64_gt(f, H)|base.F64_lt(f, H) != 0 {
		goto u
	}
	al = float64(1)
v:
	l = al
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 320
	return
b:
	Fn1983(m, 42, 7248)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if c&4398046511104 == 0 {
		goto w
	}
	Z = b + 304
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	br = *(*float64)(unsafe.Add(a, uint32(b)+304))
	s = br
	h = aw
x:
	if h == 0 {
		goto b
	}
	if h != 7 {
		E = s
		u = h
		goto k
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto b
	}
	E = s
	u = h
	goto k
w:
	s = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	h = int64(uint64(c)>>43) & 255
	goto x
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+a4)))
	if d == 0 {
		P = 0
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		aa = b + 304
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
l:
	if S != 6 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	aI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	Fn1291(m, b+304, b+176, b+160, b+144)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+304))
	x = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	if 1 < uint64(x+-1) {
		goto z
	}
	am = float64(0)
	C = base.F64_gt(I, am) | base.F64_lt(I, am)
n:
	ap = base.F64_convert_i32_s(C)
	K = float64(0)
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	k = base.I32_wrap_i64(W)
	if k&-129 == 67 {
		t = K
		goto g
	}
	if k < 6 {
		t = K
		goto g
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ad = base.I32_trunc_sat_f64_u(aq)
	if base.B2i32(k == 7)&base.B2i32(ad == 0) != 0 {
		t = K
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aq
	if k == 7 {
		ae = ad
		goto o
	}
	if k != 33 {
		goto A
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	Fn782(m, b+304, b+112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(X+-1) {
		goto B
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+304))
	as = float64(0)
	g = base.F64_convert_i32_u(base.F64_gt(ar, as) | base.F64_lt(ar, as) ^ 1)
f:
	N = float64(0)
	if base.F64_gt(g, N)|base.F64_lt(g, N) != 0 {
		goto C
	}
	av = float64(1)
D:
	t = av
g:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = t
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	aW = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	bm = Fn2088(m, b+64, b+48)
	a = m.M
	switch bm {
	case 0, 2:
		goto E
	default:
		l = ap
		goto d
	}
m:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i+ac)+4)))
	f = base.F64_convert_i32_u(bb & 1)
	goto e
s:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn653(m, b+304, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	if base.I32_wrap_i64(V) != 7 {
		f = float64(0)
		goto e
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+288))
	ac = base.I32_trunc_sat_f64_u(bs)
	goto m
t:
	if base.B2i32(U == 0) != 0 {
		f = base.F64_convert_i32_u(int32(1))
		goto e
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	A = b + 16
	w = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if w != 1 {
		goto F
	}
	aj = *(*float64)(unsafe.Add(a, uint32(A)))
	ak = float64(0)
	p = base.F64_gt(aj, ak) | base.F64_lt(aj, ak)
h:
	f = base.F64_convert_i32_u(base.B2i32(p == 0))
	goto e
F:
	G = *(*float64)(unsafe.Add(a, uint32(A)))
	if w&-129 == 67 {
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[3]))
		a9 = *(*int32)(unsafe.Add(a, uint32(a8+base.I32_trunc_sat_f64_u(G))))
		p = base.B2i32(a9 != a7)
		goto h
	}
	if w == 4 {
		p = base.F64_ne(G, float64(0))
		goto h
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(G) != 0)
	goto h
u:
	al = H
	goto v
E:
	Fn1983(m, 42, 51528)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn1983(m, 42, 51456)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if base.B2i32(x == 0) != 0 {
		C = 0
		goto n
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	B = b + 128
	y = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if y != 1 {
		goto G
	}
	an = *(*float64)(unsafe.Add(a, uint32(B)))
	ao = float64(0)
	q = base.F64_gt(an, ao) | base.F64_lt(an, ao)
i:
	C = q
	goto n
G:
	J = *(*float64)(unsafe.Add(a, uint32(B)))
	if y&-129 == 67 {
		bd = 0
		be = *(*int32)(unsafe.Add(a, _consts[3]))
		bf = *(*int32)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(J))))
		q = base.B2i32(bf != bd)
		goto i
	}
	if y == 4 {
		q = base.F64_ne(J, float64(0))
		goto i
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(J) != 0)
	goto i
o:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i+ae)+4)))
	g = base.F64_convert_i32_u(bl & 1)
	goto f
A:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn653(m, b+304, b+80)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	aV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	if base.I32_wrap_i64(Y) != 7 {
		g = float64(0)
		goto f
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+288))
	ae = base.I32_trunc_sat_f64_u(bt)
	goto o
B:
	if base.B2i32(X == 0) != 0 {
		g = base.F64_convert_i32_u(int32(1))
		goto f
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	D = b + 96
	z = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if z != 1 {
		goto H
	}
	at = *(*float64)(unsafe.Add(a, uint32(D)))
	au = float64(0)
	r = base.F64_gt(at, au) | base.F64_lt(at, au)
j:
	g = base.F64_convert_i32_u(base.B2i32(r == 0))
	goto f
H:
	L = *(*float64)(unsafe.Add(a, uint32(D)))
	if z&-129 == 67 {
		bh = 0
		bi = *(*int32)(unsafe.Add(a, _consts[3]))
		bj = *(*int32)(unsafe.Add(a, uint32(bi+base.I32_trunc_sat_f64_u(L))))
		r = base.B2i32(bj != bh)
		goto j
	}
	if z == 4 {
		r = base.F64_ne(L, float64(0))
		goto j
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto j
C:
	av = N
	goto D
}
func Fn788(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, J, h, l, t, d, u, K, L, v, w, N, O, n, x int64
	var P, Q, R, S, T, U, V, y, W, X, o, Y, Z int64
	var aa, b, p, f, ab, ac, ad, z, ae, af, ag, A, ah, ai, aj, q int32
	var ak, al, am, i, j, an, B, C, D, ao, ap, aq int32
	var ar, as, k, r, E, F, G, H, I, s, g float64
	e = 0
	aa = m.G0
	b = aa - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = p + base.I32_trunc_sat_f64_u(ar)
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ab) < 2 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ac) < 2 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(p+ad)+8))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto i
	}
	r = base.F64_reinterpret_i64(c)
	l = 1
e:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if af != 0 {
		goto k
	}
j:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	v = 4675784247791845376
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	Fn1182(m, b+208, b+112, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+208))
	n = *(*int64)(unsafe.Add(a, uint32(b)+216))
	x = n & 4294967295
	if x != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(E) != 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	Fn811(m, l0, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
l:
	m.G0 = b + 224
	return
m:
	Fn1983(m, 42, 61576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn1983(m, 42, 61504)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1983(m, 42, 7248)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if c&4398046511104 == 0 {
		goto o
	}
	z = b + 208
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	as = *(*float64)(unsafe.Add(a, uint32(b)+208))
	k = as
	h = J
p:
	if h == 0 {
		goto b
	}
	if h != 7 {
		r = k
		l = h
		goto e
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		goto b
	}
	r = k
	l = h
	goto e
o:
	k = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	h = int64(uint64(c)>>43) & 255
	goto p
k:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(p+ag)))
	if d == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		A = b + 208
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
f:
	if x != 6 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	Fn1291(m, b+160, b+80, b+64, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(y+-1) {
		goto q
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+160))
	G = float64(0)
	j = base.F64_gt(F, G) | base.F64_lt(F, G)
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn779(m, b+208, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto h
	}
	D = base.I32_trunc_sat_f64_s(g)
r:
	if D&j != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(j)
	goto l
q:
	if base.B2i32(y == 0) != 0 {
		j = 0
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	q = b + 32
	o = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if o != 1 {
		goto s
	}
	H = *(*float64)(unsafe.Add(a, uint32(q)))
	I = float64(0)
	i = base.F64_gt(H, I) | base.F64_lt(H, I)
d:
	j = i
	goto g
s:
	s = *(*float64)(unsafe.Add(a, uint32(q)))
	if o&-129 == 67 {
		ak = 0
		al = *(*int32)(unsafe.Add(a, _consts[3]))
		am = *(*int32)(unsafe.Add(a, uint32(al+base.I32_trunc_sat_f64_u(s))))
		i = base.B2i32(am != ak)
		goto d
	}
	if o == 4 {
		i = base.F64_ne(s, float64(0))
		goto d
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(s) != 0)
	goto d
h:
	if base.F64_lt(g, float64(0)) != 0 {
		goto t
	}
	B = 2147483647
u:
	if base.F64_ne(g, g) != 0 {
		goto v
	}
	C = B
w:
	D = C
	goto r
t:
	B = -2147483648
	goto u
v:
	C = 0
	goto w
}
func Fn811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, i, j, d, k, D, E, F, l, n, G, H, o, e, f int32
	var c, p, I, J, q, K, r, L, s, t, u, v, N, O, P, w int32
	var Q, R, S, T, U, x, y, g, z, A, V, h, W, X, Y, Z int32
	var aa int32
	var ab, ac, ad float64
	var ae, af, B, ag, ah, ai, aj, ak, al int64
	_, _, _, _, _ = F, H, I, X, Z
	C = m.G0
	b = C - 96
	m.G0 = b
	i = -1
	j = 0
h:
	if i == 1 {
		u = j
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto e
	}
	if d < 6 {
		goto e
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = 0
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ab) == k) == k {
		goto i
	}
e:
	Fn1983(m, 42, 40360)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = aa + -1
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = Y + -1
	goto b
a:
	U = int32(m.ExcTag)
	al = int64(m.ExcVals[0])
	m.ExcPending = 0
	if U == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
d:
	if u != 0 {
		goto k
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	v = base.I32_wrap_i64(B)
	if v == 33 {
		goto n
	}
	if v == 7 {
		goto o
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn653(m, b+64, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 7 {
		goto c
	}
o:
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+64))
	w = P + base.I32_trunc_sat_f64_u(ac)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	R = Q | 1
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(R)
	goto c
i:
	if d != 33 {
		goto p
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn788(m, l0, b+40)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
p:
	F = 0
	l = *(*int32)(unsafe.Add(a, _consts[44]))
	n = l + 1
	*(*int32)(unsafe.Add(a, _consts[44])) = n
	G = *(*int32)(unsafe.Add(a, _consts[45]))
	if l < G {
		r = n
		goto f
	}
	H = 0
	o = *(*int32)(unsafe.Add(a, _consts[44]))
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	if o <= e {
		p = e
		goto q
	}
	f = e
r:
	if f != 0 {
		goto s
	}
	c = 8
t:
	if c < o {
		f = c
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = c
	p = c
q:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[46]))
	q = Fn461(m, J, p*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[46])) = q
	if q != 0 {
		goto u
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = *(*int32)(unsafe.Add(a, _consts[46]))
	s = L + r*164 + -164
	t = b + 60
	if t == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	goto d
u:
	K = *(*int32)(unsafe.Add(a, _consts[44]))
	r = K
	goto f
s:
	c = f << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn788(m, b+80, b+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(ad, float64(0)) != 0 {
		goto c
	}
	Fn1983(m, 42, 61656)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto j
l:
	x = int32(al)
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	z = b + 60
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A == 0 {
		goto g
	}
	if z == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V == z {
		goto w
	}
	h = 0
x:
	if h != 0 {
		goto y
	}
	Fn23(m, g, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	i = h
	j = y
	goto h
g:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h = A
	goto x
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, aO, aP, F, W, X, aQ, aR, aS, j, aT, aU, aV, aW, Y, Z int64
	var aX, aY, aZ, a0, aa, ab, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var ac, f, ad, bb, bc, bd, be, bf, ae, bg, bh, bi, G, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, af, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, ag, ah int64
	var bF, b, bG, h, H, bH, ai, bI, bJ, aj, ak, bK, bL, bM, bN, al int32
	var i, c, am, I, bO, bP, bQ, bR, an, r, ao, ap, aq, ar, bS, as int32
	var s, bT, t, u, at, k, au, av, l, J, bU, K, L, bV, aw, ax int32
	var bW, bX, bY, bZ, v, N, ay, az, b0, aA, w, b1, x, y, aB, n int32
	var aC, aD, o, O, b2, P, Q, b3, aE, aF, b4, b5, b6, b7, aG, aH int32
	var aI, R, z, b8, b9, ca, S, aJ, cb int32
	var cc, T, cd, A, aK, aL, p, ce, q, aM, B, cf, C, d, U, g float64
	var cg, D, ch, E, e, ci, aN float64
	V = 0
	bF = m.G0
	b = bF - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG != 0 {
		goto z
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aP
z:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&-129 == 67 {
		goto g
	}
	if h < 6 {
		goto g
	}
	cc = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = base.I32_trunc_sat_f64_u(cc)
	if base.B2i32(h == 7)&base.B2i32(H == 0) != 0 {
		goto g
	}
	if h != 33 {
		goto A
	}
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(F) != 7 {
		A = T
		j = F
		goto k
	}
	if base.I32_trunc_sat_f64_u(T) == 0 {
		A = T
		j = F
		goto k
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	X = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn651(m, b+368, b+80, b+64)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	A = cd
	j = aS
k:
	ai = base.I32_wrap_i64(j)
	if ai != 5 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = A
l:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Z
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn652(m, l0, b+32, b+16, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
m:
	m.G0 = b + 400
	return
h:
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bN != 1 {
		goto C
	}
	switch h + -67 {
	case 0:
		goto n
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto D
	case 5:
		goto E
	case 14:
		goto F
	default:
	}
	if h == 195 {
		goto n
	}
D:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	Fn647(m, b+352, b+160, b+144)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
c:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	goto m
g:
	Fn1983(m, 42, 40000)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aK = *(*float64)(unsafe.Add(a, uint32(l3)))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ab != 1 {
		goto G
	}
	if aa != 1 {
		goto d
	}
	if base.F64_eq(aK, aL) != 0 {
		goto h
	}
d:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	Fn670(m, l0, b+128, b+112, b+96)
	a = m.M
	bL = m.ExcPending
	if bL == 0 {
		goto m
	}
a:
	return
B:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = A
	if ai&-129 == 67 {
		aT = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
		aU = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
		goto l
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	Fn566(m, b+368, b+48)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto l
G:
	aj = base.I32_wrap_i64(aa)
	ak = base.I32_wrap_i64(ab)
	if ak&-129 != 67 {
		goto H
	}
	if aj&-129 == 67 {
		goto I
	}
H:
	if ak != aj {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aK) != base.I32_trunc_sat_f64_u(aL) {
		goto d
	}
	goto h
I:
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	bK = Fn2075(m, b+336, b+320)
	a = m.M
	if bK != 0 {
		goto h
	}
	goto d
n:
	br = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	cg = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.I32_trunc_sat_f64_u(cg)
	ay = *(*int32)(unsafe.Add(a, uint32(v+N)))
	if ay != -1 {
		aF = ay
		goto J
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	az = b + 256
	D = float64(0)
	b0 = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	ch = *(*float64)(unsafe.Add(a, uint32(az)))
	w = aA + base.I32_trunc_sat_f64_u(ch)
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	y = *(*int32)(unsafe.Add(a, uint32(aA+(b1-x)+-4)))
	if y < b0 {
		e = D
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if -1 < aB {
		Q = aB
		goto o
	}
	bu = *(*int64)(unsafe.Add(a, uint32(az)+8))
	n = base.I32_wrap_i64(bu)
	if 83 <= n {
		goto K
	}
	o = 1
i:
	O = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if -1 < O {
		goto L
	}
	if y < x {
		e = D
		goto e
	}
	E = base.F64_floor(base.F64_div(base.F64_convert_i32_s(y-x), base.F64_convert_i32_u(o)))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto p
	}
	P = base.I32_trunc_sat_f64_s(E)
M:
	if P < 0 {
		e = D
		goto e
	}
	Q = P
o:
	e = base.F64_convert_i32_u(Q)
e:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aE = base.I32_trunc_sat_f64_s(e)
N:
	aF = aE
J:
	if af == 1 {
		aN = g
		goto O
	}
	if base.I32_wrap_i64(af) != 1 {
		goto P
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
Q:
	ci = *(*float64)(unsafe.Add(a, uint32(b)+384))
	aN = ci
O:
	if (base.F64_lt(g, float64(0))|base.F64_ge(g, base.F64_convert_i32_s(aF))^-1)&base.F64_eq(base.F64_trunc(aN), g) != 0 {
		goto R
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	Fn647(m, b+384, b+224, b+208)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
r:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bE
	goto c
C:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bq
	Fn647(m, b+352, b+304, b+288)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto c
F:
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(q, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto s
	}
	r = base.I32_trunc_sat_f64_u(q)
S:
	aM = float64(0)
	ae = 0
	if base.F64_ne(q, base.F64_convert_i32_u(r)) != 0 {
		G = ae
		U = aM
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = ao + H
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq != -1 {
		ax = aq
		goto T
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	ar = b + 272
	B = float64(0)
	bS = 0
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	cf = *(*float64)(unsafe.Add(a, uint32(ar)))
	s = as + base.I32_trunc_sat_f64_u(cf)
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(as+(bT-t)+-4)))
	if u < bS {
		d = B
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if -1 < at {
		L = at
		goto u
	}
	bi = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	k = base.I32_wrap_i64(bi)
	if 83 <= k {
		goto U
	}
	l = 1
j:
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < J {
		goto V
	}
	if u < t {
		d = B
		goto f
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(l)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto v
	}
	K = base.I32_trunc_sat_f64_s(C)
W:
	if K < 0 {
		d = B
		goto f
	}
	L = K
u:
	d = base.F64_convert_i32_u(L)
f:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto w
	}
	aw = base.I32_trunc_sat_f64_s(d)
X:
	ax = aw
T:
	if uint32(ax) <= uint32(r) {
		G = ae
		U = aM
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ao+bW+r)+4)))
	G = 1
	U = base.F64_convert_i32_u(bX)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = U
	goto c
E:
	p = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(p, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto x
	}
	i = base.I32_trunc_sat_f64_u(p)
Y:
	if 2147483646 < uint32(i) {
		goto y
	}
	if base.F64_ne(p, base.F64_convert_i32_u(i)) != 0 {
		goto y
	}
	c = b + 384
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	I = am + H
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(bO) <= uint32(i) {
		goto Z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(i) < uint32(bP) {
		goto aa
	}
Z:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
b:
	ce = *(*float64)(unsafe.Add(a, uint32(b)+384))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ce
	goto c
x:
	if base.F64_gt(p, float64(0)) != 0 {
		goto ab
	}
	al = 0
ac:
	i = al
	goto Y
ab:
	al = -1
	goto ac
y:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	Fn647(m, b+384, b+192, b+176)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f = *(*int64)(unsafe.Add(a, uint32(am+bQ+i<<3)))
	if f == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
		*(*int64)(unsafe.Add(a, uint32(c))) = ad
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = f
		goto b
	}
	if f&4398046511104 != 0 {
		Fn1964(m, c, f)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
s:
	if base.F64_gt(q, float64(0)) != 0 {
		goto ad
	}
	an = 0
ae:
	r = an
	goto S
ad:
	an = -1
	goto ae
U:
	if !(85 <= uint32(k)) {
		l = 2
		goto j
	}
	if !(87 <= uint32(k)) {
		l = 4
		goto j
	}
	if k == 90 {
		goto af
	}
	au = 8
ag:
	if k == 89 {
		goto ah
	}
	av = au
ai:
	l = av
	goto j
af:
	au = 4
	goto ag
ah:
	av = 2
	goto ai
v:
	bU = Fn1972(m, C)
	a = m.M
	K = bU
	goto W
V:
	if J*l+t <= u {
		L = J
		goto u
	}
	d = B
	goto f
w:
	bV = Fn1972(m, d)
	a = m.M
	aw = bV
	goto X
K:
	if !(85 <= uint32(n)) {
		o = 2
		goto i
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto i
	}
	if n == 90 {
		goto aj
	}
	aC = 8
ak:
	if n == 89 {
		goto al
	}
	aD = aC
am:
	o = aD
	goto i
aj:
	aC = 4
	goto ak
al:
	aD = 2
	goto am
p:
	b2 = Fn1972(m, E)
	a = m.M
	P = b2
	goto M
L:
	if O*o+x <= y {
		Q = O
		goto o
	}
	e = D
	goto e
q:
	b3 = Fn1972(m, e)
	a = m.M
	aE = b3
	goto N
P:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	Fn740(m, b+384, b+240)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto Q
R:
	if br == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 195
		b6 = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(base.F64_add(g, base.F64_convert_i32_u(N))))+4)))
		*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(b6<<3 + 376)
		goto r
	}
	b7 = 1
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	aH = 67
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<(uint(b7)%32))+uint32(_consts[5]))))
	R = aG * 12
	z = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[6])))
	b8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	if uint32(b8) <= uint32(z) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[6]))) = z + aI
	b9 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(z)>>4)))) = uint8(aH)
	S = z
ao:
	aJ = v + S
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 1
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(g, g), base.F64_convert_i32_u(N))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(aJ)+4)) = uint16(cb)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(S)
	goto r
an:
	ca = Fn1985(m, aI, aH)
	a = m.M
	S = ca
	goto ao
}
func Fn841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, f, ai, o, aj, ak, t, G, H, u, g, p, al, v, q, am int64
	var an, I, h, ao, d, J, K, ap, L, N, aq, ar, O, w, as, at int64
	var au, av, x, y, e, aw, i, P, Q, ax, R int64
	var ay, b, j, S, c, az, aA, aB, T, z, aC, aD, aE, r, aF, aG int32
	var aH, U, aI, aJ, aK, aL, aM, V, W, X, aN, Y, aO, aP, aQ, aR int32
	var aS, Z, aT, aU, aa, aV, aW int32
	var aX, aY, A, B, ab, ac, ad, C, D, s, aZ, ae, E, a0, k, af float64
	var ag, F, a1, ah, l float64
	_ = aI
	n = 0
	ay = m.G0
	b = ay - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = base.I32_trunc_sat_f64_u(aX)
	c = j + S
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(az) < 3 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aA) < 3 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+aB)+16))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto j
	}
	B = base.F64_reinterpret_i64(f)
k:
	ab = float64(0)
	if base.F64_gt(B, ab)|base.F64_lt(B, ab) != 1 {
		goto b
	}
a:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 304
	return
f:
	Fn1983(m, 42, 4616)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1983(m, 42, 4504)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	Fn2059(m, S, 2, b+160)
	a = m.M
	D = float64(0)
	u = 0
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF == 0 {
		p = u
		s = D
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG == 0 {
		p = u
		s = D
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+aH)))
	if g == 0 {
		p = u
		s = D
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto m
	}
	p = 1
	s = base.F64_reinterpret_i64(g)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = s
n:
	E = float64(0)
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4 <= uint32(aK) {
		goto o
	}
	d = 0
	k = E
d:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	W = Fn2088(m, b+112, b+96)
	a = m.M
	if W != 2 {
		Y = W
		goto p
	}
	if base.I32_wrap_i64(d) == 2 {
		goto i
	}
	if d&4294967167 != 67 {
		goto i
	}
	X = base.I32_trunc_sat_f64_u(k)
	if X == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+X)))
	Y = base.B2i32(aN == 0)
p:
	if Y != 0 {
		goto a
	}
i:
	L = 4661656622886551552
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn662(m, b+288, b+80, b+64, 1607383141)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	af = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = af
	w = O & 4294967295
	if base.B2i32(w != 7)&base.B2i32(w != 0) != 0 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(af) == 0 {
		goto a
	}
q:
	if w != 6 {
		goto l
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	Fn1302(m, b+288, b+48, b+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	x = int64(*(*uint32)(unsafe.Add(a, uint32(b)+296)))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+288))
	F = float64(0)
	y = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aQ) < 4 {
		i = y
		l = F
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aR) < 4 {
		i = y
		l = F
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aS)+24))
	if e == 0 {
		i = y
		l = F
		goto e
	}
	if 18444492273895866367 < uint64(e) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	i = 1
	l = base.F64_reinterpret_i64(e)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	P = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	ax = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	aT = Fn2088(m, b+16, b)
	a = m.M
	switch aT {
	case 0, 2:
		goto s
	default:
	}
	if x != 32 {
		goto a
	}
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(ag))+34)) = uint8(aU)
	goto a
t:
	if o == 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	z = b + 176
	t = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if t != 1 {
		goto u
	}
	ac = *(*float64)(unsafe.Add(a, uint32(z)))
	ad = float64(0)
	r = base.F64_gt(ac, ad) | base.F64_lt(ac, ad)
h:
	if r != 0 {
		goto a
	}
	goto b
j:
	if f&4398046511104 == 0 {
		goto v
	}
	T = b + 288
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+288))
	A = aY
	o = ai
w:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	if 1 < uint64(o+-1) {
		goto t
	}
	B = A
	goto k
v:
	A = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	o = int64(uint64(f)>>43) & 255
	goto w
u:
	C = *(*float64)(unsafe.Add(a, uint32(z)))
	if t&-129 == 67 {
		aC = 0
		aD = *(*int32)(unsafe.Add(a, _consts[3]))
		aE = *(*int32)(unsafe.Add(a, uint32(aD+base.I32_trunc_sat_f64_u(C))))
		r = base.B2i32(aE != aC)
		goto h
	}
	if t == 4 {
		r = base.F64_ne(C, float64(0))
		goto h
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(C) != 0)
	goto h
m:
	if g&4398046511104 == 0 {
		goto x
	}
	U = b + 288
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	v = al
	ae = aZ
y:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	if v&4294967294 != 38 {
		goto n
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	aI = Fn1924(m, b+144, b+128, 2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	goto a
x:
	v = int64(uint64(g)>>43) & 255
	ae = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto y
c:
	return
o:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(4 <= uint32(aL)) {
		d = 0
		k = E
		goto d
	}
	I = 0
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aM)+24))
	if h == I {
		d = I
		k = E
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		d = 1
		k = base.F64_reinterpret_i64(h)
		goto d
	}
	if h&4398046511104 != 0 {
		V = b + 288
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
		a0 = *(*float64)(unsafe.Add(a, uint32(b)+288))
		d = ao
		k = a0
		goto d
	}
	d = int64(uint64(h)>>43) & 255
	k = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
r:
	if e&4398046511104 != 0 {
		Z = b + 288
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
		a1 = *(*float64)(unsafe.Add(a, uint32(b)+288))
		i = aw
		l = a1
		goto e
	}
	ah = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ah
	i = int64(uint64(e)>>43) & 255
	l = ah
	goto e
s:
	aa = base.I32_wrap_i64(x)
	if aa&-129 == 67 {
		goto f
	}
	if aa < 6 {
		goto f
	}
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0) != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, b, w, ai, p, i, x, aj, d, g, y, z, A, q, j, ak int32
	var al, am, an, e, ao, B, k, C, D, ap, E, aq, ar, as, F, r int32
	var G, at, au, s, H, av, aw, I, J, K, L, ax, N, O, h, ay int32
	var az, aA, aB, aC, aD, P, Q, R, S, T, U, V, W, aE, aF int32
	var t, X, u, Y, Z, aG, aH, aI, f, l, aa, aJ, ab, ac, aK, c float64
	var v, ad, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, ae, n int64
	var aX, aY, aZ, af, o, a0, a1, a2, ag, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd int64
	ah = m.G0
	b = ah - 352
	m.G0 = b
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if v != 9 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(t))+4)))
	d = w
	u = base.F64_convert_i32_u(ai & 1)
h:
	Y = float64(0)
	if base.F64_gt(u, Y)|base.F64_lt(u, Y) != 1 {
		F = d
		goto e
	}
	g = d + base.I32_trunc_sat_f64_u(t)
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	z = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[5]))))
	q = z * 12
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	if uint32(ak) <= uint32(j) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6]))) = j + A
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	am = 72
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(j)>>4)))) = uint8(am)
	e = j
j:
	ao = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	k = B + e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	C = e + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	base.MemoryFill(m, B+C, int32(0), int32(32))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Z = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = base.I32_trunc_sat_f64_u(Z)
	ap = *(*int32)(unsafe.Add(a, uint32(d+D)))
c:
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = d + base.I32_trunc_sat_f64_u(aI)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+20)))
	if av == 0 {
		goto k
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	Fn911(m, b+336, b+272, b+256, 2, H)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
l:
	f = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto f
	}
	h = base.I32_trunc_sat_f64_s(f)
m:
	if h == -1 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 0
	l = base.F64_convert_i32_s(h)
	aa = base.F64_convert_i32_s(ay)
	if ad&4294967295 != 195 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = l
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	aX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	aY = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	Fn1145(m, b+288, b+160, b+144, b+128)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
p:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	Fn2067(m, b+336, e, b+112)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[84]))
	if h != aB {
		goto c
	}
	if h < ap {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
n:
	aC = *(*int32)(unsafe.Add(a, uint32(d+e)))
	if aC != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 352
	return
b:
	Fn1983(m, 42, 39944)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	S = 0
	if G&33 == S {
		W = S
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+8))
	U = 0
	if U < T {
		goto u
	}
	V = U
v:
	W = V
t:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	Fn857(m, l0, b+16, b, 0, W)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
e:
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = F + base.I32_trunc_sat_f64_u(aH)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	if at == 0 {
		goto s
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn911(m, l0, b+48, b+32, 0, G)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
w:
	if i&-129 == 67 {
		goto b
	}
	if i < 6 {
		goto b
	}
	E = 0
	if base.B2i32(v != 7)|base.B2i32(p != E) == E {
		goto b
	}
	Fn1030(m, b+336, 9)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if i != ar {
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if p != base.I32_trunc_sat_f64_u(aG) {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	F = as
	goto e
g:
	p = base.I32_trunc_sat_f64_u(t)
	i = base.I32_wrap_i64(v)
	if i != 9 {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(x+p)+4)))
	if aj&1 != 0 {
		goto x
	}
	X = float64(0)
y:
	d = x
	u = X
	goto h
x:
	X = float64(1)
	goto y
i:
	an = Fn1985(m, A, 72)
	a = m.M
	e = an
	goto j
a:
	return
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
k:
	if H&33 != 0 {
		goto z
	}
	L = 0
A:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	Fn857(m, b+336, b+240, b+224, 2, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto l
z:
	I = *(*int32)(unsafe.Add(a, uint32(s)+8))
	J = 0
	if J < I {
		goto B
	}
	K = J
C:
	L = K
	goto A
B:
	K = I
	goto C
f:
	if base.F64_lt(f, float64(0)) != 0 {
		goto D
	}
	N = 2147483647
E:
	if base.F64_ne(f, f) != 0 {
		goto F
	}
	O = N
G:
	h = O
	goto m
D:
	N = -2147483648
	goto E
F:
	O = 0
	goto G
q:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	P = aD & 144
	if P != 0 {
		goto H
	}
	ab = float64(0)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ab
	if P != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	ac = base.F64_add(l, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	c = ac
K:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(2.147483648e+09)) != 0 {
		goto M
	}
L:
	if base.F64_lt(c, float64(0)) != 0 {
		goto N
	}
	Q = 2147483647
O:
	if base.F64_ne(c, c) != 0 {
		goto P
	}
	R = Q
Q:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	goto c
o:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = l
	af = 67
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	Fn1186(m, b+288, b+208, b+192, b+176)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto p
H:
	ab = float64(1)
	goto I
J:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	Fn1092(m, b+288, b+96, b+80, b+64)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = aK
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = base.I32_trunc_sat_f64_s(c)
	goto c
N:
	Q = -2147483648
	goto O
P:
	R = 0
	goto Q
u:
	V = T
	goto v
}
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, r, G, ax, ay, H, s, c, g, I, az, aA, aB, J, aC, aD int64
	var K, L, aE, aF, aG, aH, aI, aJ, aK, q, aL, aM, N, O, P, Q int64
	var aN, z, h, R, aO, aP, aQ, S, aR, aS, aT, aU, i, t int64
	var aV, b, T, U, aW, aX, aY, V, A, j, W, aZ, n, X, f, B int32
	var a0, Y, o, a1, a2, a3, Z, a4, aa, a5, ab, a6, ac, a7, a8, ad int32
	var ae, af, ag, ah, a9, ai, aj, ak, ba, al, am, an, C, u, bb, bc int32
	var bd, be, v, bf, ao, w, ap, aq, p, bg, bh, bi, ar, bj, as, D int32
	var bk int32
	var bl, bm, bn, at, au, k, d, av, E, F, x, l, aw, y float64
	_, _, _ = a0, a7, a8
	e = 0
	aV = m.G0
	b = aV - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	T = Fn2088(m, b+224, b+208)
	a = m.M
	if T != 2 {
		V = T
		goto i
	}
	if G == 2 {
		goto b
	}
	if G&4294967167 != 67 {
		goto b
	}
	U = base.I32_trunc_sat_f64_u(bl)
	if U != 0 {
		goto r
	}
	t = r
	y = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 368
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 72
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(bm)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(A)
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	W = j + A
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aZ != 0 {
		goto s
	}
	t = 1
	y = float64(0)
	goto c
i:
	if V == 0 {
		goto b
	}
	t = r
	y = float64(0)
	goto c
r:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[3]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+U)))
	V = base.B2i32(aY == aW)
	goto i
s:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	n = j + A
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = base.I32_trunc_sat_f64_u(bn)
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = float64(0)
	f = 0
	c = 1
	k = au
	d = au
	B = W
t:
	a0 = base.B2i32(-1 < f)
	if -1 < f {
		o = f
		goto u
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto v
	}
	Y = 0
w:
	o = Y
u:
	if 2147483646 < uint32(o) {
		goto j
	}
	if base.F64_ne(k, base.F64_convert_i32_u(o)) != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(a1) <= uint32(o) {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(a2) <= uint32(o) {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+a3+o<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
e:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
y:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	aa = Fn2088(m, b+160, b+144)
	a = m.M
	if aa != 2 {
		ab = aa
		goto z
	}
	if base.B2i32(base.I32_wrap_i64(H) != 2)&base.B2i32(H&4294967167 == 67) == 0 {
		goto k
	}
	if X == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+X)))
	ab = base.B2i32(a5 == 0)
z:
	if ab == 0 {
		goto k
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
B:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	av = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ac = Fn2088(m, b+96, b+80)
	a = m.M
	if ac != 2 {
		ai = ac
		goto l
	}
	a7 = base.B2i32(s&4294967295 == 2)
	if s&4294967295 == 2 {
		goto C
	}
	E = at
D:
	a8 = base.B2i32(base.I32_wrap_i64(q) == 2)
	if base.I32_wrap_i64(q) == 2 {
		goto E
	}
	F = av
F:
	if s&4294967295 == 2 {
		goto G
	}
	N = s
H:
	ad = base.I32_wrap_i64(N)
	if base.I32_wrap_i64(q) == 2 {
		goto I
	}
	O = q
J:
	ae = base.I32_wrap_i64(O)
	if ae&-129 != 67 {
		goto m
	}
	if ad != 1 {
		goto m
	}
	if base.F64_ne(E, float64(0)) != 0 {
		i = c
		l = d
		goto a
	}
	af = base.I32_trunc_sat_f64_u(F)
	if af != 0 {
		ah = af
		goto n
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aj = Fn2088(m, b+64, b+48)
	a = m.M
	if aj != 2 {
		al = aj
		goto K
	}
	if c&4294967167 != 67 {
		z = c
		x = d
		goto p
	}
	ak = base.I32_trunc_sat_f64_u(d)
	if ak == 0 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+ak)))
	al = base.B2i32(ba == 0)
K:
	if al == 0 {
		z = c
		x = d
		goto p
	}
L:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[5]))))
	C = am * 12
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	bb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	if uint32(bb) <= uint32(u) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6]))) = u + an
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	bd = 72
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(u)>>4)))) = uint8(bd)
	v = u
N:
	bf = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	w = ao + v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	ap = v + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, ao+ap, int32(0), int32(32))
	z = 72
	x = base.F64_convert_i32_u(v)
p:
	if -1 < f {
		p = f
		goto O
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto P
	}
	aq = 0
Q:
	p = aq
O:
	if 2147483646 < uint32(p) {
		goto q
	}
	if base.F64_ne(k, base.F64_convert_i32_u(p)) != 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bg) <= uint32(p) {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bh) <= uint32(p) {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+bi+p<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
g:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
S:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn2067(m, b+352, base.I32_trunc_sat_f64_u(x), b)
	a = m.M
	i = z
	l = x
a:
	as = f + 1
	if as < f {
		goto T
	}
	D = as
U:
	aw = base.F64_convert_i32_s(D)
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(aw, base.F64_convert_i32_u(bk)) != 0 {
		f = D
		c = i
		k = aw
		d = l
		B = n
		goto t
	}
	t = i
	y = l
	goto c
v:
	Y = -1
	goto w
d:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	goto e
j:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	aB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	Fn647(m, b+304, b+192, b+176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto h
	}
	goto y
x:
	if g&4398046511104 != 0 {
		Z = b + 352
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
h:
	return
k:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn1192(m, b+256, b+128, b+112)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto h
	}
	goto B
l:
	if ai == 0 {
		i = c
		l = d
		goto a
	}
	goto o
C:
	E = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(at))
	goto D
E:
	F = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(av))
	goto F
G:
	N = 1
	goto H
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+ah)))
	ai = base.B2i32(a9 == 0)
	goto l
m:
	if ae != 1 {
		i = c
		l = d
		goto a
	}
	if ad&-129 != 67 {
		i = c
		l = d
		goto a
	}
	if base.F64_ne(F, float64(0)) != 0 {
		i = c
		l = d
		goto a
	}
	ag = base.I32_trunc_sat_f64_u(E)
	if ag == 0 {
		goto o
	}
	ah = ag
	goto n
I:
	O = 1
	goto J
M:
	be = Fn1985(m, an, 72)
	a = m.M
	v = be
	goto N
P:
	aq = -1
	goto Q
f:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	goto g
q:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	aO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	Fn647(m, b+288, b+32, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto h
	}
	goto S
R:
	if h&4398046511104 != 0 {
		ar = b + 352
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
T:
	D = 2147483647
	goto U
}
func Fn889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, e, B, C, D, E, F, l, n, G, H, I, J, o, K int32
	var L, N, p, q, O, h, P, Q int32
	var i, R, r, s, d, t, S, T, u, U, f, v, c, V float64
	var W, X, Y, Z, aa, ab, ac, j, w, ad, ae, af, ag, ah, ai, aj int64
	var k, ak, g, x, al, am, an, ao, y, ap, aq, ar, as, at, au, av int64
	var aw, z, ax, ay, az, aA, aB, aC, aD, aE int64
	A = m.G0
	b = A - 288
	m.G0 = b
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(W)
	switch e {
	case 0:
		goto j
	default:
	case 7:
		goto k
	}
d:
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Fn885(m, b+272, b+192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_eq(R, float64(0)) != 0 {
		goto l
	}
	d = float64(32248)
b:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn647(m, b+272, b+176, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+272))
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	l = base.I32_wrap_i64(j)
	if l|128 == 195 {
		goto m
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	n = base.I32_wrap_i64(w)
	if n == 7 {
		goto e
	}
	if n != 33 {
		goto n
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn655(m, b+256, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	S = *(*float64)(unsafe.Add(a, uint32(b)+256))
	k = ag
	u = S
o:
	if base.I32_wrap_i64(k) != 0 {
		g = k
		f = u
		goto p
	}
q:
	Fn1030(m, b+272, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	U = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = ak
	f = U
p:
	Fn1030(m, b+224, 7)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if g != 1 {
		goto r
	}
	h = base.B2i32(x == 1) & base.F64_eq(f, v)
f:
	if base.B2i32(l|base.I32_trunc_sat_f64_u(t) == 0)&h != 1 {
		c = d
		goto a
	}
	switch e + -4 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		c = d
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 24:
		goto z
	case 25:
		goto A
	case 26:
		goto B
	case 27:
		goto C
	case 28:
		goto D
	case 45:
		goto E
	case 46:
		goto F
	}
a:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4674699029815230464
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
g:
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn887(m, b+208, b+64, b+48)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4664515353118769152
	if z&4294967167 == 67 {
		goto G
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn566(m, b+272, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
G:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn887(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 288
	return
k:
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674582481582686208
	goto h
j:
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674575884512919552
	goto h
c:
	return
l:
	if e != 6 {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[12]))))
	if E&7 == 1 {
		goto I
	}
	r = float64(32288)
J:
	d = r
	goto b
H:
	if 9 <= uint32(e+-40) {
		goto K
	}
	d = float64(32304)
	goto b
I:
	r = float64(32264)
	goto J
K:
	if e&-33 == 2 {
		d = float64(32320)
		goto b
	}
	s = float64(32232)
	switch e + -1 {
	case 0, 34:
		goto L
	case 1, 2, 3, 4, 5, 6, 7, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33:
		d = s
		goto b
	case 8:
		goto M
	case 9:
		goto N
	case 35:
		goto i
	default:
	}
	if e == 67 {
		goto i
	}
	if e != 195 {
		d = s
		goto b
	}
i:
	d = float64(32352)
	goto b
L:
	d = float64(32336)
	goto b
M:
	d = float64(32376)
	goto b
N:
	d = float64(32368)
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4674699029815230464
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	if j&4294967167 == 67 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	Fn566(m, b+272, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	goto g
e:
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	T = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = J + base.I32_trunc_sat_f64_u(T)
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	k = aj
	u = base.F64_convert_i32_s(K)
	goto o
n:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	Fn653(m, b+272, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if I != 7 {
		goto q
	}
	goto e
r:
	p = base.I32_wrap_i64(x)
	q = base.I32_wrap_i64(g)
	if q&-129 != 67 {
		goto O
	}
	if p&-129 == 67 {
		al = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
		am = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
		an = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
		O = Fn2075(m, b+96, b+80)
		a = m.M
		h = base.B2i32(O != 0)
		goto f
	}
O:
	if q != p {
		c = d
		goto a
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(f) == base.I32_trunc_sat_f64_u(v))
	goto f
F:
	c = float64(32608)
	goto a
E:
	c = float64(32584)
	goto a
A:
	c = float64(32560)
	goto a
y:
	c = float64(32544)
	goto a
x:
	c = float64(32520)
	goto a
w:
	c = float64(32504)
	goto a
s:
	c = float64(32488)
	goto a
t:
	c = float64(32472)
	goto a
D:
	c = float64(32456)
	goto a
z:
	c = float64(32440)
	goto a
B:
	c = float64(32424)
	goto a
C:
	c = float64(32408)
	goto a
u:
	c = float64(32400)
	goto a
v:
	c = float64(32392)
	goto a
}
func Fn919(m *base.Module) int32 {
	a := m.M
	var aA, aB, b, i, x, K, aC, L, aD, aE, N, aF, h, r, aG, O int32
	var P, y, z, Q, aH, aI, A, R, k, l, n, S, aJ, aK, aL, d int32
	var aM, aN, T, j, aO, f, e, B, U, V, aP, W, X, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, Y, s, aZ, a0, o, Z, a1, aa, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ab, ac, C, t, ba, bb, bc, bd, be, bf int32
	var bg, bh, ad, ae, D, bi, u, af, bj, v, bk, bl, E, p, w, bm int32
	var bn, F, ag, bo, ah, bp, ai, bq, br, bs, bt, bu, bv, g, bw, bx int32
	var G, by, bz, bA, bB, bC, bD, H, q, bE, bF, bG, c, bH int32
	var I, aj, ak, J, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, al, bS float64
	var bT, bU, bV, bW, bX, bY float64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aA, aC, aE, aG, aO, aT, aW, aZ, a4, a7, bc, bf, bj, bp, bq, bt
	_, _, _ = by, bB, bE
	aA = 0
	aB = m.G0
	b = aB - 240
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[87]))
	x = *(*int32)(unsafe.Add(a, _consts[88]))
	if i < x {
		goto m
	}
	K = 1
	*(*int32)(unsafe.Add(a, _consts[92])) = K
	k = -1
	l = K
c:
	*(*int32)(unsafe.Add(a, _consts[87])) = l + i
	c = k
a:
	m.G0 = b + 240
	return c
n:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = 4673738056652554240
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn893(m, B, b+32)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	n = i + 1
	*(*int32)(unsafe.Add(a, _consts[87])) = n
	if x <= n {
		goto p
	}
	S = r + base.I32_trunc_sat_f64_u(J)
	if base.F64_eq(I, float64(0)) != 0 {
		goto q
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(S+n<<1)+4)))
	d = aJ
r:
	aM = Fn1100(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM <= -1 {
		goto s
	}
	c = -2
	goto a
m:
	I = *(*float64)(unsafe.Add(a, _consts[89]))
	if base.F64_eq(I, float64(0)) != 0 {
		goto t
	}
	aC = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*float64)(unsafe.Add(a, _consts[90]))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aj)+i<<1)+4)))
	h = aD
	r = L
	J = aj
u:
	aG = 0
	O = *(*int32)(unsafe.Add(a, _consts[91]))
	P = 1
	*(*int32)(unsafe.Add(a, _consts[92])) = P
	if h&64512 != 55296 {
		goto e
	}
	if O&144 == 0 {
		goto e
	}
	y = 1
	z = i + y
	if x <= z {
		k = h
		l = y
		goto c
	}
	Q = r + base.I32_trunc_sat_f64_u(J)
	if base.F64_eq(I, float64(0)) != 0 {
		goto v
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(Q+z<<1)+4)))
	A = aH
w:
	if A&64512 != 56320 {
		k = h
		l = y
		goto c
	}
	R = 2
	*(*int32)(unsafe.Add(a, _consts[92])) = R
	k = h<<10 + A + -56613888
	l = R
	goto c
t:
	aE = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = *(*float64)(unsafe.Add(a, _consts[90]))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(ak)+i)+4)))
	h = aF
	r = N
	J = ak
	goto u
e:
	if h == 92 {
		goto o
	}
	k = h
	l = P
	goto c
v:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+z)+4)))
	A = aI
	goto w
q:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(S+n)+4)))
	d = aL
	goto r
p:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = 4665509311630278656
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn893(m, n, b+96)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
s:
	T = 1
	j = int32(uint32(O)>>4) & T
	aO = 0
	f = *(*int32)(unsafe.Add(a, _consts[87]))
	e = f + T
	*(*int32)(unsafe.Add(a, _consts[87])) = e
	B = 8
	switch d + -98 {
	case 0:
		c = B
		goto a
	case 1:
		goto x
	default:
	case 4:
		goto y
	case 12:
		goto z
	case 16:
		goto A
	case 18:
		goto B
	case 19:
		goto C
	case 20:
		goto D
	case 22:
		goto E
	}
	if d&65528 != 48 {
		goto F
	}
	if j == 0 {
		goto G
	}
	if d != 48 {
		D = B
		goto f
	}
	aa = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[88]))
	if a2 <= e {
		c = aa
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[88]))
	if a3 <= e {
		ab = -1
		goto g
	}
	bL = *(*float64)(unsafe.Add(a, _consts[89]))
	if base.F64_eq(bL, float64(0)) != 0 {
		goto H
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	bM = *(*float64)(unsafe.Add(a, _consts[90]))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5+base.I32_trunc_sat_f64_u(bM)+e<<1)+4)))
	ac = a6
I:
	if ac < 48 {
		c = aa
		goto a
	}
	C = 0
	t = *(*int32)(unsafe.Add(a, _consts[87]))
	ba = *(*int32)(unsafe.Add(a, _consts[88]))
	if ba <= t {
		D = C
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, _consts[88]))
	if bb <= t {
		ad = -1
		goto h
	}
	bO = *(*float64)(unsafe.Add(a, _consts[89]))
	if base.F64_eq(bO, float64(0)) != 0 {
		goto J
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	bP = *(*float64)(unsafe.Add(a, _consts[90]))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd+base.I32_trunc_sat_f64_u(bP)+t<<1)+4)))
	ae = be
K:
	if 57 < ae {
		c = C
		goto a
	}
	D = C
f:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	av = 4673839211722309632
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn893(m, D, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aR = *(*int32)(unsafe.Add(a, _consts[88]))
	if aR <= e {
		o = -1
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[88]))
	if aS <= e {
		Y = -1
		goto j
	}
	bI = *(*float64)(unsafe.Add(a, _consts[89]))
	if base.F64_eq(bI, float64(0)) != 0 {
		goto L
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	bJ = *(*float64)(unsafe.Add(a, _consts[90]))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU+base.I32_trunc_sat_f64_u(bJ)+e<<1)+4)))
	s = aV
M:
	if uint32(s&-33+-91) < 4294967270 {
		o = s
		goto i
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = a0 + 1
	c = s & 31
	goto a
C:
	W = Fn634(m, 117)
	a = m.M
	if -1 < W {
		c = W
		goto a
	}
	X = 117
	if j == 0 {
		c = X
		goto a
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = 4673716066419998720
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	Fn893(m, X, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	U = Fn634(m, 120)
	a = m.M
	if -1 < U {
		c = U
		goto a
	}
	V = 120
	if j == 0 {
		c = V
		goto a
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = 4673705071303720960
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn893(m, V, b+48)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	c = 12
	goto a
D:
	c = 11
	goto a
B:
	c = 9
	goto a
A:
	c = 13
	goto a
z:
	c = 10
	goto a
i:
	if j != 0 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, _consts[87]))
	if o == 95 {
		goto O
	}
	if uint32(o+-58) < 4294967286 {
		goto P
	}
O:
	*(*int32)(unsafe.Add(a, _consts[87])) = Z + 1
	c = o & 31
	goto a
j:
	s = Y
	goto M
L:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[3]))
	bK = *(*float64)(unsafe.Add(a, _consts[90]))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+base.I32_trunc_sat_f64_u(bK)+e)+4)))
	Y = aY
	goto j
P:
	*(*int32)(unsafe.Add(a, _consts[87])) = Z + -1
	c = 92
	goto a
N:
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = 4673727061536276480
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn893(m, o, b+80)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if d&65534 != 56 {
		goto Q
	}
	if j == 0 {
		c = d
		goto a
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = 4673839211722309632
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	Fn893(m, d, b+16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	u = d + -48
	af = *(*int32)(unsafe.Add(a, _consts[88]))
	if af <= e {
		c = u
		goto a
	}
	bj = 0
	bR = *(*float64)(unsafe.Add(a, _consts[90]))
	v = r + base.I32_trunc_sat_f64_u(bR)
	al = *(*float64)(unsafe.Add(a, _consts[89]))
	if base.F64_eq(al, float64(0)) != 0 {
		goto R
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(v+e<<1)+4)))
	E = bk
S:
	if uint32(E+-56) < 4294967288 {
		c = u
		goto a
	}
	p = E + u<<3 + -48
	if 255 < uint32(p) {
		c = u
		goto a
	}
	w = f + 2
	*(*int32)(unsafe.Add(a, _consts[87])) = w
	if w < af {
		goto T
	}
	c = p
	goto a
g:
	ac = ab
	goto I
H:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	bN = *(*float64)(unsafe.Add(a, _consts[90]))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+base.I32_trunc_sat_f64_u(bN)+e)+4)))
	ab = a9
	goto g
h:
	ae = ad
	goto K
J:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[3]))
	bQ = *(*float64)(unsafe.Add(a, _consts[90]))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+base.I32_trunc_sat_f64_u(bQ)+t)+4)))
	ad = bh
	goto h
R:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(v+e)+4)))
	E = bl
	goto S
T:
	if base.F64_ne(al, float64(0)) != 0 {
		goto U
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(v+w)+4)))
	F = bm
V:
	if 4294967288 <= uint32(F+-56) {
		goto W
	}
	c = p
	goto a
U:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(v+w<<1)+4)))
	F = bn
	goto V
W:
	ag = F + p<<3 + -48
	if 255 < uint32(ag) {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = f + 3
	c = ag
	goto a
Q:
	if j == 0 {
		goto k
	}
	ah = b + 128
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_convert_i32_u((base.B2i32(uint32(d+-123) < 3) | (base.B2i32(d == 93) | (base.B2i32(d == 91) | (base.B2i32(d&-2 == 40) | (base.B2i32(d == 63) | (base.B2i32(d == 43) | (base.B2i32(d&-5 == 42) | (base.B2i32(d == 36) | base.B2i32(d&-3 == 92))))))))) & 1)
	if d&65533 == 45 {
		goto k
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(bS, float64(0)) != 0 {
		goto n
	}
k:
	bp = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = f
	ai = *(*int32)(unsafe.Add(a, _consts[88]))
	if ai <= f {
		g = -1
		goto l
	}
	bT = *(*float64)(unsafe.Add(a, _consts[89]))
	if base.F64_eq(bT, float64(0)) != 0 {
		goto X
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	bU = *(*float64)(unsafe.Add(a, _consts[90]))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br+base.I32_trunc_sat_f64_u(bU)+f<<1)+4)))
	g = bs
l:
	*(*int32)(unsafe.Add(a, _consts[92])) = 1
	if g&-1024 != 55296 {
		q = g
		goto d
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[91]))
	if bx&144 == bw {
		q = g
		goto d
	}
	G = f + 1
	if ai <= G {
		q = g
		goto d
	}
	bW = *(*float64)(unsafe.Add(a, _consts[89]))
	if base.F64_eq(bW, float64(0)) != 0 {
		goto Y
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[3]))
	bX = *(*float64)(unsafe.Add(a, _consts[90]))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(bX)+G<<1)+4)))
	H = bA
Z:
	if H&64512 != 56320 {
		q = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = 2
	q = g<<10 + H + -56613888
d:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[92]))
	bG = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = bF + bG
	c = q
	goto a
X:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	bV = *(*float64)(unsafe.Add(a, _consts[90]))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu+base.I32_trunc_sat_f64_u(bV)+f)+4)))
	g = bv
	goto l
Y:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[3]))
	bY = *(*float64)(unsafe.Add(a, _consts[90]))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC+base.I32_trunc_sat_f64_u(bY)+G)+4)))
	H = bD
	goto Z
}
func Fn940(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, X, Y, Z, bb, aa, u, bc, bd, be, bf, ab, h, ac, ad, ae int64
	var af, i, ag, ah, ai, bg, bh, aj, j, ak, al, am, f, bi, bj, bk int64
	var bl, an, ao, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, l, bC, ap, v, bD, aq int64
	var bE, b, bF, w, ar, as, at, J, x, bG, bH, bI, K, n, L, au int32
	var av, aw, bJ, d, bK, y, z, N, ax, O, ay, bL, bM, az, aA, P int32
	var A, bN, bO, bP, bQ, k, bR, aB, B, aC, aD, o, bS, bT, bU, aE int32
	var bV, bW, bX, aF, q, Q, bY, c, aG, bZ, aH, R, b0, b1, b2, b3 int32
	var b4, b5, aI, aJ, S, C, b6, b7, b8, b9, g, ca, aK, D, aL, aM int32
	var cb, r, aN, aO, T, E, cc, cd, ce, cf, e, cg, aP, ch, aQ, ci int32
	var aR, cj, ck, aS, cl, aT, aU, cm, cn, co, cp, aV, cq, aW, aX, aY int32
	var U, F, cr, cs, ct, cu, s, cv, aZ, G, a0, a1, a2, a3, V, H int32
	var cw, cx, cy, I, W, a4, a5, a6, cz, cA, cB, p, cC, cD, cE, a7 int32
	var cF, cG, cH, a8, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, a9, ba float64
	t = 0
	bE = m.G0
	b = bE - 416
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bF != 6 {
		goto g
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cL) != 62376 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	as = 32
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[5]))))
	J = ar * 12
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	bG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	if uint32(bG) <= uint32(x) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6]))) = x + at
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(x)>>4)))) = uint8(as)
	K = x
k:
	n = w + K
	X = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = X
	Y = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(n))) = Y
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = X
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+34)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(K)
	Z = 32
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	au = b + 384
	av = 48
	aw = b + av
	bJ = m.G0
	d = bJ - av
	m.G0 = d
	bK = *(*int32)(unsafe.Add(a, _consts[3]))
	y = Fn2061(m, L, 2)
	a = m.M
	z = bK + y
	cM = *(*float64)(unsafe.Add(a, uint32(aw)))
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = cM
	aa = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*uint8)(unsafe.Add(a, uint32(z)+32)) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto l
	}
	Fn2012(m, y)
	a = m.M
l:
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	ax = 0
	O = Fn2053(m, ax, N)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, _consts[93]))
	bL = Fn2060(m, ay+N, y)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(bL)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	bc = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bc
	Fn2059(m, O, ax, d+16)
	a = m.M
	bM = Fn2060(m, ay+3, y)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(bM)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	bd = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bd
	Fn2059(m, O, 1, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_convert_i32_u(O)
	m.G0 = d + 48
	cN = *(*float64)(unsafe.Add(a, uint32(b)+384))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[5]))))
	P = az * 12
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	bN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	if uint32(bN) <= uint32(A) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))) = A + aA
	bO = *(*int32)(unsafe.Add(a, _consts[8]))
	bP = 72
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(A)>>4)))) = uint8(bP)
	k = A
n:
	bR = 0
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	B = aB + k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	aC = k + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, aB+aC, int32(0), int32(32))
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	aD = 0
	Fn2059(m, k, aD, b+32)
	a = m.M
	o = w + base.I32_trunc_sat_f64_u(cN)
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if bS == aD {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bT != 0 {
		goto p
	}
o:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
c:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	Fn2059(m, k, 1, b+16)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bV) < 2 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 < uint32(bW) {
		goto r
	}
q:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
d:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn2059(m, k, 2, b)
	a = m.M
	ba = base.F64_convert_i32_u(k)
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = ba
	m.G0 = b + 416
	return
b:
	Fn1983(m, 42, 31480)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1983(m, 42, 31528)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1983(m, 42, 31328)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	q = b + 400
	Q = b + 256
	bY = m.G0
	c = bY - 48
	m.G0 = c
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aG == 6 {
		goto u
	}
	if aG != 33 {
		goto v
	}
	bZ = 0
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	cO = *(*float64)(unsafe.Add(a, uint32(Q)))
	R = aH + base.I32_trunc_sat_f64_u(cO)
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if b0 == bZ {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if b1 != 0 {
		goto x
	}
w:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aj
f:
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	Fn1031(m, q, c)
	a = m.M
h:
	m.G0 = c + 48
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_eq(cQ, float64(0)) != 0 {
		goto t
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[5]))))
	S = aI * 12
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	if uint32(b6) <= uint32(C) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))) = C + aJ
	b7 = *(*int32)(unsafe.Add(a, _consts[8]))
	b8 = 72
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(C)>>4)))) = uint8(b8)
	g = C
z:
	ca = 0
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	D = aK + g
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 4
	aL = g + 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	base.MemoryFill(m, aK+aL, int32(0), int32(32))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	aM = 1
	Fn2059(m, g, aM, b+240)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	Fn2059(m, g, 2, b+224)
	a = m.M
	cb = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[5]))))
	T = aN * 12
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	cc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	if uint32(cc) <= uint32(E) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6]))) = E + aO
	cd = *(*int32)(unsafe.Add(a, _consts[8]))
	ce = 37
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(E)>>4)))) = uint8(ce)
	e = E
B:
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cg+e))) = cb
	aP = 0
	ch = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = ch + e + aP
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ)+16)) = uint8(aP)
	ci = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ci+e)+4)) = aM
	aR = r + e
	cj = 72
	*(*uint8)(unsafe.Add(a, uint32(aR)+16)) = uint8(cj)
	a9 = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(aR)+8)) = a9
	ck = 0
	aS = *(*int32)(unsafe.Add(a, _consts[51]))
	if aS == ck {
		goto i
	}
	if uint32(e) < uint32(aS) {
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, _consts[52]))
	aT = int32(uint32(e) >> 5)
	aU = cl + aT&134217472 + aT&224
	bi = *(*int64)(unsafe.Add(a, uint32(aU)))
	bj = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	if bi&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(bj^-1) == 0 {
		goto i
	}
C:
	cm = *(*int32)(unsafe.Add(a, _consts[53]))
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(e)>>9)))) = uint8(cn)
i:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[93]))
	aV = Fn1963(m, co, 6)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, _consts[3]))
	aW = aV + cq
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aW))) = cp + 4
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aV)
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[5]))))
	U = aX * 12
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
	cr = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7])))
	if uint32(cr) <= uint32(F) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6]))) = F + aY
	cs = *(*int32)(unsafe.Add(a, _consts[8]))
	ct = 72
	*(*uint8)(unsafe.Add(a, uint32(cs+int32(uint32(F)>>4)))) = uint8(ct)
	s = F
E:
	cv = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[3]))
	G = aZ + s
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	a0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	base.MemoryFill(m, aZ+a0, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(s)
	bk = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn2059(m, s, 0, b+208)
	a = m.M
	a1 = 7
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[5]))))
	V = a2 * 12
	H = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	cw = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	if uint32(cw) <= uint32(H) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6]))) = H + a3
	cx = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(H)>>4)))) = uint8(a1)
	I = H
G:
	W = r + I
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 281474976972800
	a4 = I + 16
	a5 = 2147483647
	if uint32(a4) < uint32(a5) {
		goto H
	}
	a6 = a5
I:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 7
	an = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(I)
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	Fn662(m, b+368, b+192, b+176, 132808088)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn672(m, b+272, b+160, b+144)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bv = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	Fn1928(m, b+336, b+128, b+112, b+96, b+80)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	Fn2059(m, g, 0, b+64)
	a = m.M
	p = r + g
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cC) < 2 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cD) < 2 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l = *(*int64)(unsafe.Add(a, uint32(r+cE)+8))
	if l == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	goto b
j:
	bI = Fn1985(m, at, as)
	a = m.M
	K = bI
	goto k
m:
	bQ = Fn1985(m, aA, 72)
	a = m.M
	k = bQ
	goto n
p:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(w+bU)))
	if h == 0 {
		ac = 0
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		aE = b + 352
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
r:
	bX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = *(*int64)(unsafe.Add(a, uint32(w+bX)+8))
	if i == 0 {
		ag = 0
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		aF = b + 352
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
u:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	b3 = *(*int32)(unsafe.Add(a, _consts[3]))
	cP = *(*float64)(unsafe.Add(a, uint32(Q)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+base.I32_trunc_sat_f64_u(cP))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(b5)>>4) & 1)
	goto h
v:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto h
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	j = *(*int64)(unsafe.Add(a, uint32(aH+b2)))
	if j == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ak
		goto f
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		goto f
	}
	if j&4398046511104 != 0 {
		Fn1964(m, c+32, j)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
y:
	b9 = Fn1985(m, aJ, 72)
	a = m.M
	g = b9
	goto z
A:
	cf = Fn1985(m, aO, 37)
	a = m.M
	e = cf
	goto B
D:
	cu = Fn1985(m, aY, 72)
	a = m.M
	s = cu
	goto E
F:
	cy = Fn1985(m, a3, a1)
	a = m.M
	I = cy
	goto G
H:
	a6 = a4
	goto I
a:
	return
J:
	if l&4398046511104 == 0 {
		goto K
	}
	a7 = b + 272
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+280)))
	ap = bC
L:
	if ap != 6 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cF) < 3 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cG) < 3 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	v = *(*int64)(unsafe.Add(a, uint32(r+cH)+16))
	if uint64(v) < 18444492273895866368 {
		goto e
	}
	if v&4398046511104 == 0 {
		goto M
	}
	a8 = b + 272
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+280)))
	aq = bD
N:
	if aq != 6 {
		goto e
	}
	ba = a9
	goto s
K:
	ap = int64(uint64(l)>>43) & 255
	goto L
M:
	aq = int64(uint64(v)>>43) & 255
	goto N
}
func Fn1222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, S, T, U, V, w, W, X, Y, l, x, Z, aa, y, ab, ac int64
	var ad, z, A, n, B, ae, af, ag, ah, ai, aj, ak, C, al, am, an int64
	var ao, ap, j, D, E, F, aq, G, ar, as, at int64
	var au, b, av, o, H, I, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, J, K, k, L, aH, aI int32
	var aJ, aK, aL, f, p, N, O, e, aM, aN, g, q, P, Q, h, c float64
	var r, s, R, t, u, aO, v, d, aP float64
	i = 0
	au = m.G0
	b = au - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if av != 14 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = base.I32_trunc_sat_f64_u(aJ)
	I = *(*int32)(unsafe.Add(a, uint32(o+H)))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw != 1 {
		goto j
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	f = aK
k:
	p = float64(0)
	if base.F64_gt(f, p)|base.F64_lt(f, p) != 1 {
		e = p
		goto c
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto l
	}
	e = f
c:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = e
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay != 0 {
		goto m
	}
	h = base.F64_convert_i32_s(I)
a:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = h
	c = base.F64_convert_i32_s(I)
	if base.F64_lt(e, float64(0)) == 0 {
		s = e
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	r = base.F64_add(e, c)
	*(*float64)(unsafe.Add(a, uint32(l2))) = r
	if base.F64_lt(r, float64(0)) == 0 {
		s = r
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	s = float64(0)
e:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	aB = Fn2086(m, b+272, b+256)
	a = m.M
	if aB != 1 {
		R = s
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = c
	R = c
n:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	aC = Fn2086(m, b+240, b+224)
	a = m.M
	if aC != -1 {
		u = h
		n = l
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = c
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	Fn2085(m, b+432, b+208, b+192)
	a = m.M
	t = *(*float64)(unsafe.Add(a, uint32(b)+432))
	z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l3))) = t
	if base.F64_lt(t, float64(0)) == 0 {
		u = t
		n = z
		goto f
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	u = float64(0)
	n = A
f:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = c
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aD = Fn2086(m, b+176, b+160)
	a = m.M
	if aD == 1 {
		goto o
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	aE = Fn2086(m, b+144, b+128)
	a = m.M
	if aE == 1 {
		goto p
	}
	d = float64(0)
g:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	k = base.I32_trunc_sat_f64_s(d)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_s(k)
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	D = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
	F = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	L = Fn1135(m, b+64, b+48, b+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 14
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(H + 8)
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn2085(m, b+432, b+16, b)
	a = m.M
	if k == 0 {
		goto r
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+432))
	base.MemoryCopy(m, o+L+8, o+base.I32_trunc_sat_f64_u(aP), k)
r:
	m.G0 = b + 448
	return
i:
	Fn1983(m, 42, 41472)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	Fn740(m, b+432, b+304)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		aL = *(*float64)(unsafe.Add(a, uint32(b)+432))
		f = aL
		goto k
	}
b:
	return
l:
	N = float64(0)
	O = base.F64_trunc(f)
	if base.F64_eq(O, N) != 0 {
		e = N
		goto c
	}
	e = O
	goto c
m:
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az != 1 {
		goto s
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = aM
t:
	q = float64(0)
	if base.F64_gt(g, q)|base.F64_lt(g, q) != 1 {
		h = q
		goto a
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	h = g
	goto a
s:
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	Fn740(m, b+432, b+288)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+432))
	g = aN
	goto t
u:
	P = float64(0)
	Q = base.F64_trunc(g)
	if base.F64_eq(Q, P) != 0 {
		h = P
		goto a
	}
	h = Q
	goto a
d:
	d = base.F64_sub(v, R)
	goto g
p:
	if n == 1 {
		v = u
		goto d
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	Fn773(m, b+432, b+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+432))
	v = aO
	goto d
o:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l3))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	aF = Fn2086(m, b+96, b+80)
	a = m.M
	if aF != 1 {
		d = float64(0)
		goto g
	}
	v = c
	goto d
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto v
	}
	J = 2147483647
w:
	if base.F64_ne(d, d) != 0 {
		goto x
	}
	K = J
y:
	k = K
	goto q
v:
	J = -2147483648
	goto w
x:
	K = 0
	goto y
}
func Fn1269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	a := m.M
	var dy, l, P, dz, dA, bh, bi, Q, dB, dC, R, bj, n, S, T, bk int32
	var bl, o, U, V, dD, dE, bm, bn, W, dF, dG, X, bo, p, Y, Z int32
	var bp, bq, q, g, aa, dH, dI, br, bs, ab, dJ, dK, ac, bt, r, ad int32
	var ae, bu, bv, F, af, dL, dM, bw, bx, ag, dN, dO, ah, by, s, ai int32
	var aj, bz, bA, ak, bB, dP, bC, dQ, dR, dS, al, dT, dU, dV, dW, dX int32
	var am, an, ao, bD, bE, ap, dY, dZ, bF, bG, aq, d0, d1, ar, bH, t int32
	var as, at, bI, bJ, bK, au, av, aw, ax, d2, d3, bL, bM, ay, d4, d5 int32
	var az, bN, u, aA, aB, bO, bP, G, aC, b, h, bQ, bR, bS, bT, bU int32
	var aD, d6, d7, bV, bW, aE, d8, d9, aF, bX, v, aG, aH, bY, bZ, H int32
	var b0, b1, w, ea, b2, aI, eb, ec, b3, b4, aJ, ed, ee, aK, b5, x int32
	var aL, aM, b6, b7, I, b8, b9, ca, aN, ef, eg, cb, cc, aO, eh, ei int32
	var aP, cd, y, aQ, aR, ce, cf, J, aS, z, ej, cg, ch, aT, ek, el int32
	var ci, cj, aU, em, en, aV, ck, A, aW, aX, cl, cm, B, cn, c, d int32
	var eo, aY, ep, eq, co, cp, aZ, er, es, a0, cq, C, a1, a2, cr, cs int32
	var ct, et, eu, cu, D, ev int32
	var ew, a3, cv, cw, cx, cy, ex, a4, cz, cA, cB, cC, ey, a5, cD, cE int64
	var cF, cG, ez, a6, cH, cI, cJ, cK, a7, eA, cL, cM, eB, eC, a8, cN int64
	var cO, cP, cQ, a9, cR, cS, eD, ba, cT, cU, cV, cW, E, cX, cY, eE int64
	var bb, cZ, c0, c1, c2, K, c3, c4, c5, eF, bc, c6, c7, c8, c9, L int64
	var eG, bd, da, db, dc, dd, de, N, be, df, dg, eH, bf, dh, di, dj int64
	var dk, i, dl, j, dm, dn, O, do, dp, dq, dr, ds, eI, e, eJ, bg int64
	var dt, du, dv, dw, k, eK, dx, f int64
	_, _ = ea, ej
	dy = m.G0
	l = dy - 16
	m.G0 = l
	if 36 < uint32(l1) {
		goto e
	}
	if l1 == 1 {
		goto e
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if P == dz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P + 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	o = dA
y:
	if uint32(o+-9) < 5 {
		goto f
	}
	switch o + -32 {
	case 0:
		goto f
	default:
	case 11, 13:
		goto z
	}
	q = o
	g = 0
g:
	if base.B2i32(l1 != 0)&base.B2i32(l1 != 16) != 0 {
		goto h
	}
	if q != 48 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aa == dH {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa + 1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	F = dI
B:
	if F&-33 != 88 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if af == dL {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ak = dM
E:
	bB = 16
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[94]))))
	if uint32(dP) < uint32(bB) {
		b = bB
		h = ak
		goto d
	}
	a7 = 0
	eA = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eA < a7 {
		goto F
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC + -1
	if l2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC + -2
	f = a7
b:
	m.G0 = l + 16
	return f
c:
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eK < 0 {
		goto G
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ev + -1
G:
	if uint64(k) < uint64(l3) {
		goto j
	}
	if base.I32_wrap_i64(l3)&1 != 0 {
		goto k
	}
	if D != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = 68
	f = l3 + -1
	goto b
a:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))))
	if uint32(c) <= uint32(eo) {
		D = g
		k = e
		goto c
	}
H:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aY == ep {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY + 1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	ct = eq
J:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[94]))))
	if uint32(et) < uint32(c) {
		goto H
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = 68
	if l3&1 == 0 {
		goto K
	}
	cu = eu
L:
	D = cu
	k = l3
	goto c
d:
	if b&(b+-1) == 0 {
		goto M
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[94]))))
	if uint32(bQ) < uint32(b) {
		goto N
	}
	c = b
	d = h
	e = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[95])) = 28
	f = 0
	goto b
z:
	if o == 45 {
		goto O
	}
	U = 0
P:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if V == dD {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V + 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	q = dE
	g = U
	goto g
x:
	ew = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a3 = ew + base.I64_extend_i32_s(bh-bi)
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cv == 0 {
		goto R
	}
	if cv <= a3 {
		R = bh
		bj = bi
		goto S
	}
R:
	Q = Fn1265(m, l0)
	a = m.M
	if -1 < Q {
		goto T
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = dB
	bj = dC
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a3 + base.I64_extend_i32_s(bj-R)
	bl = -1
U:
	o = bl
	goto y
T:
	cw = a3 + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cx == 0 {
		T = S
		goto l
	}
	cy = cx - cw
	if base.I64_extend_i32_s(S-n) <= cy {
		T = S
		goto l
	}
	T = n + base.I32_wrap_i64(cy)
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = T
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cw + base.I64_extend_i32_s(bk-n)
	if uint32(bk) < uint32(n) {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(n+-1))) = uint8(Q)
V:
	bl = Q
	goto U
O:
	U = -1
	goto P
Q:
	ex = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a4 = ex + base.I64_extend_i32_s(bm-bn)
	cz = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cz == 0 {
		goto W
	}
	if cz <= a4 {
		X = bm
		bo = bn
		goto X
	}
W:
	W = Fn1265(m, l0)
	a = m.M
	if -1 < W {
		goto Y
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = dF
	bo = dG
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a4 + base.I64_extend_i32_s(bo-X)
	bq = -1
Z:
	q = bq
	g = U
	goto g
Y:
	cA = a4 + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cB == 0 {
		Z = Y
		goto m
	}
	cC = cB - cA
	if base.I64_extend_i32_s(Y-p) <= cC {
		Z = Y
		goto m
	}
	Z = p + base.I32_wrap_i64(cC)
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = Z
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cA + base.I64_extend_i32_s(bp-p)
	if uint32(bp) < uint32(p) {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(p+-1))) = uint8(W)
aa:
	bq = W
	goto Z
n:
	if am != 10 {
		b = am
		h = an
		goto d
	}
	ao = an + -48
	if 9 < uint32(ao) {
		aw = ao
		a9 = 0
		goto ab
	}
	bD = ao
	bE = 0
ac:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ap == dY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap + 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bK = dZ
ae:
	au = bE*10 + bD
	av = bK + -48
	if 9 < uint32(av) {
		goto af
	}
	if uint32(au) < 429496729 {
		bD = av
		bE = au
		goto ac
	}
af:
	aw = av
	a9 = base.I64_extend_i32_u(au)
ab:
	if 9 < uint32(aw) {
		D = g
		k = a9
		goto c
	}
	cR = a9 * 10
	cS = base.I64_extend_i32_u(aw)
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ax == d2 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax + 1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	G = d3
ai:
	E = cR + cS
	aC = G + -48
	if 9 < uint32(aC) {
		goto aj
	}
	if uint64(E) < 1844674407370955162 {
		goto ak
	}
aj:
	if 9 < uint32(aC) {
		D = g
		k = E
		goto c
	}
	c = 10
	d = G
	e = E
	goto a
h:
	if l1 != 0 {
		goto al
	}
	al = 10
am:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[94]))))
	if uint32(dT) < uint32(al) {
		am = al
		an = q
		goto n
	}
	cM = 0
	eB = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eB < cM {
		goto an
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dU + -1
an:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(dV - dW)
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dX
	*(*int32)(unsafe.Add(a, _consts[95])) = 28
	f = cM
	goto b
A:
	ey = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a5 = ey + base.I64_extend_i32_s(br-bs)
	cD = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cD == 0 {
		goto ao
	}
	if cD <= a5 {
		ac = br
		bt = bs
		goto ap
	}
ao:
	ab = Fn1265(m, l0)
	a = m.M
	if -1 < ab {
		goto aq
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = dJ
	bt = dK
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a5 + base.I64_extend_i32_s(bt-ac)
	bv = -1
ar:
	F = bv
	goto B
aq:
	cE = a5 + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cF == 0 {
		ae = ad
		goto o
	}
	cG = cF - cE
	if base.I64_extend_i32_s(ad-r) <= cG {
		ae = ad
		goto o
	}
	ae = r + base.I32_wrap_i64(cG)
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ae
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cE + base.I64_extend_i32_s(bu-r)
	if uint32(bu) < uint32(r) {
		goto as
	}
	*(*uint8)(unsafe.Add(a, uint32(r+-1))) = uint8(ab)
as:
	bv = ab
	goto ar
C:
	if l1 != 0 {
		am = l1
		an = F
		goto n
	}
	b = 8
	h = F
	goto d
D:
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = ez + base.I64_extend_i32_s(bw-bx)
	cH = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cH == 0 {
		goto at
	}
	if cH <= a6 {
		ah = bw
		by = bx
		goto au
	}
at:
	ag = Fn1265(m, l0)
	a = m.M
	if -1 < ag {
		goto av
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = dN
	by = dO
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a6 + base.I64_extend_i32_s(by-ah)
	bA = -1
aw:
	ak = bA
	goto E
av:
	cI = a6 + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cJ == 0 {
		aj = ai
		goto p
	}
	cK = cJ - cI
	if base.I64_extend_i32_s(ai-s) <= cK {
		aj = ai
		goto p
	}
	aj = s + base.I32_wrap_i64(cK)
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aj
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cI + base.I64_extend_i32_s(bz-s)
	if uint32(bz) < uint32(s) {
		goto ax
	}
	*(*uint8)(unsafe.Add(a, uint32(s+-1))) = uint8(ag)
ax:
	bA = ag
	goto aw
i:
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = cL
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(dQ - dR)
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dS
	f = cL
	goto b
F:
	if l2 != 0 {
		f = a7
		goto b
	}
	goto i
al:
	al = l1
	goto am
ad:
	eC = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a8 = eC + base.I64_extend_i32_s(bF-bG)
	cN = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cN == 0 {
		goto ay
	}
	if cN <= a8 {
		ar = bF
		bH = bG
		goto az
	}
ay:
	aq = Fn1265(m, l0)
	a = m.M
	if -1 < aq {
		goto aA
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = d0
	bH = d1
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a8 + base.I64_extend_i32_s(bH-ar)
	bJ = -1
aB:
	bK = bJ
	goto ae
aA:
	cO = a8 + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cP = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cP == 0 {
		at = as
		goto q
	}
	cQ = cP - cO
	if base.I64_extend_i32_s(as-t) <= cQ {
		at = as
		goto q
	}
	at = t + base.I32_wrap_i64(cQ)
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = at
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cO + base.I64_extend_i32_s(bI-t)
	if uint32(bI) < uint32(t) {
		goto aC
	}
	*(*uint8)(unsafe.Add(a, uint32(t+-1))) = uint8(aq)
aC:
	bJ = aq
	goto aB
aD:
	c = 10
	d = G
	e = E
	goto a
ah:
	eD = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ba = eD + base.I64_extend_i32_s(bL-bM)
	cT = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cT == 0 {
		goto aE
	}
	if cT <= ba {
		az = bL
		bN = bM
		goto aF
	}
aE:
	ay = Fn1265(m, l0)
	a = m.M
	if -1 < ay {
		goto aG
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	az = d4
	bN = d5
aF:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ba + base.I64_extend_i32_s(bN-az)
	bP = -1
aH:
	G = bP
	goto ai
aG:
	cU = ba + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cV == 0 {
		aB = aA
		goto r
	}
	cW = cV - cU
	if base.I64_extend_i32_s(aA-u) <= cW {
		aB = aA
		goto r
	}
	aB = u + base.I32_wrap_i64(cW)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aB
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cU + base.I64_extend_i32_s(bO-u)
	if uint32(bO) < uint32(u) {
		goto aI
	}
	*(*uint8)(unsafe.Add(a, uint32(u+-1))) = uint8(ay)
aI:
	bP = ay
	goto aH
ak:
	cX = E * 10
	cY = base.I64_extend_i32_u(aC)
	if uint64(cX) <= uint64(cY^-1) {
		cR = cX
		cS = cY
		goto ag
	}
	goto aD
N:
	b9 = 0
	ca = bQ
aJ:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aN == ef {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN + 1
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	J = eg
aL:
	aS = ca + b9*b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[94]))))
	ej = base.B2i32(uint32(b) <= uint32(z))
	if uint32(b) <= uint32(z) {
		goto aM
	}
	if uint32(aS) < 119304647 {
		b9 = aS
		ca = z
		goto aJ
	}
aM:
	de = base.I64_extend_i32_u(aS)
	if uint32(b) <= uint32(z) {
		c = b
		d = J
		e = de
		goto a
	}
	N = base.I64_extend_i32_u(b)
	cg = J
	be = de
	ch = z
aN:
	df = be * N
	dg = base.I64_extend_i32_u(ch) & 255
	if uint64(dg^-1) < uint64(df) {
		c = b
		d = cg
		e = be
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aT == ek {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT + 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	B = el
aP:
	i = df + dg
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[94]))))
	if uint32(b) <= uint32(cn) {
		c = b
		d = B
		e = i
		goto a
	}
	dl = 0
	j = 32
	dm = int64(uint64(i) >> (uint(j) % 64))
	dn = int64(uint64(N) >> (uint(j) % 64))
	O = 4294967295
	do = i & O
	dp = N & O
	dq = do * dp
	dr = int64(uint64(dq)>>(uint(j)%64)) + do*dn
	ds = dr&O + dm*dp
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dl*N + dl*i + dm*dn + int64(uint64(dr)>>(uint(j)%64)) + int64(uint64(ds)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(l))) = ds<<(uint(j)%64) | dq&O
	eI = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if eI == 0 {
		cg = B
		be = i
		ch = cn
		goto aN
	}
	c = b
	d = B
	e = i
	goto a
M:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[94]))))
	if !(uint32(bR) < uint32(b)) {
		c = b
		d = h
		e = 0
		goto a
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(b*23)>>5)&7)+uint32(_consts[96]))))
	bT = bR
	bU = 0
aQ:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aD == d6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD + 1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	H = d7
aS:
	b0 = bU << (uint(bS) % 32)
	b1 = int32(int64(bT) | int64(b0))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[94]))))
	ea = base.B2i32(uint32(b) <= uint32(w))
	if uint32(b) <= uint32(w) {
		goto aT
	}
	if uint32(b0) < 134217728 {
		bT = w
		bU = b1
		goto aQ
	}
aT:
	K = base.I64_extend_i32_u(b1)
	if uint32(b) <= uint32(w) {
		c = b
		d = H
		e = K
		goto a
	}
	c3 = base.I64_extend_i32_u(bS)
	c4 = int64(base.Ui64(int64(-1)) >> (uint(c3) % 64))
	if uint64(c4) < uint64(K) {
		c = b
		d = H
		e = K
		goto a
	}
	b2 = w
	c5 = K
aU:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aI == eb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI + 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	I = ec
aW:
	L = c5<<(uint(c3)%64) | base.I64_extend_i32_u(b2)&255
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[94]))))
	if uint32(b) <= uint32(b8) {
		c = b
		d = I
		e = L
		goto a
	}
	if uint64(L) <= uint64(c4) {
		b2 = b8
		c5 = L
		goto aU
	}
	c = b
	d = I
	e = L
	goto a
aR:
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bb = eE + base.I64_extend_i32_s(bV-bW)
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cZ == 0 {
		goto aX
	}
	if cZ <= bb {
		aF = bV
		bX = bW
		goto aY
	}
aX:
	aE = Fn1265(m, l0)
	a = m.M
	if -1 < aE {
		goto aZ
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aF = d8
	bX = d9
aY:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bb + base.I64_extend_i32_s(bX-aF)
	bZ = -1
a0:
	H = bZ
	goto aS
aZ:
	c0 = bb + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c1 == 0 {
		aH = aG
		goto s
	}
	c2 = c1 - c0
	if base.I64_extend_i32_s(aG-v) <= c2 {
		aH = aG
		goto s
	}
	aH = v + base.I32_wrap_i64(c2)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aH
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = c0 + base.I64_extend_i32_s(bY-v)
	if uint32(bY) < uint32(v) {
		goto a1
	}
	*(*uint8)(unsafe.Add(a, uint32(v+-1))) = uint8(aE)
a1:
	bZ = aE
	goto a0
aV:
	eF = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bc = eF + base.I64_extend_i32_s(b3-b4)
	c6 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c6 == 0 {
		goto a2
	}
	if c6 <= bc {
		aK = b3
		b5 = b4
		goto a3
	}
a2:
	aJ = Fn1265(m, l0)
	a = m.M
	if -1 < aJ {
		goto a4
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aK = ed
	b5 = ee
a3:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bc + base.I64_extend_i32_s(b5-aK)
	b7 = -1
a5:
	I = b7
	goto aW
a4:
	c7 = bc + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c8 == 0 {
		aM = aL
		goto t
	}
	c9 = c8 - c7
	if base.I64_extend_i32_s(aL-x) <= c9 {
		aM = aL
		goto t
	}
	aM = x + base.I32_wrap_i64(c9)
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aM
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = c7 + base.I64_extend_i32_s(b6-x)
	if uint32(b6) < uint32(x) {
		goto a6
	}
	*(*uint8)(unsafe.Add(a, uint32(x+-1))) = uint8(aJ)
a6:
	b7 = aJ
	goto a5
aK:
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = eG + base.I64_extend_i32_s(cb-cc)
	da = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if da == 0 {
		goto a7
	}
	if da <= bd {
		aP = cb
		cd = cc
		goto a8
	}
a7:
	aO = Fn1265(m, l0)
	a = m.M
	if -1 < aO {
		goto a9
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = eh
	cd = ei
a8:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bd + base.I64_extend_i32_s(cd-aP)
	cf = -1
ba:
	J = cf
	goto aL
a9:
	db = bd + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dc == 0 {
		aR = aQ
		goto u
	}
	dd = dc - db
	if base.I64_extend_i32_s(aQ-y) <= dd {
		aR = aQ
		goto u
	}
	aR = y + base.I32_wrap_i64(dd)
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aR
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = db + base.I64_extend_i32_s(ce-y)
	if uint32(ce) < uint32(y) {
		goto bb
	}
	*(*uint8)(unsafe.Add(a, uint32(y+-1))) = uint8(aO)
bb:
	cf = aO
	goto ba
aO:
	eH = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = eH + base.I64_extend_i32_s(ci-cj)
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dh == 0 {
		goto bc
	}
	if dh <= bf {
		aV = ci
		ck = cj
		goto bd
	}
bc:
	aU = Fn1265(m, l0)
	a = m.M
	if -1 < aU {
		goto be
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aV = em
	ck = en
bd:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bf + base.I64_extend_i32_s(ck-aV)
	cm = -1
bf:
	B = cm
	goto aP
be:
	di = bf + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dj == 0 {
		aX = aW
		goto v
	}
	dk = dj - di
	if base.I64_extend_i32_s(aW-A) <= dk {
		aX = aW
		goto v
	}
	aX = A + base.I32_wrap_i64(dk)
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = di + base.I64_extend_i32_s(cl-A)
	if uint32(cl) < uint32(A) {
		goto bg
	}
	*(*uint8)(unsafe.Add(a, uint32(A+-1))) = uint8(aU)
bg:
	cm = aU
	goto bf
I:
	eJ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bg = eJ + base.I64_extend_i32_s(co-cp)
	dt = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dt == 0 {
		goto bh
	}
	if dt <= bg {
		a0 = co
		cq = cp
		goto bi
	}
bh:
	aZ = Fn1265(m, l0)
	a = m.M
	if -1 < aZ {
		goto bj
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a0 = er
	cq = es
bi:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bg + base.I64_extend_i32_s(cq-a0)
	cs = -1
bk:
	ct = cs
	goto J
bj:
	du = bg + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dv == 0 {
		a2 = a1
		goto w
	}
	dw = dv - du
	if base.I64_extend_i32_s(a1-C) <= dw {
		a2 = a1
		goto w
	}
	a2 = C + base.I32_wrap_i64(dw)
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a2
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = du + base.I64_extend_i32_s(cr-C)
	if uint32(cr) < uint32(C) {
		goto bl
	}
	*(*uint8)(unsafe.Add(a, uint32(C+-1))) = uint8(aZ)
bl:
	cs = aZ
	goto bk
K:
	cu = g
	goto L
j:
	dx = base.I64_extend_i32_s(D)
	f = k ^ dx - dx
	goto b
k:
	if uint64(k) <= uint64(l3) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = 68
	f = l3
	goto b
}
func Fn2043(m *base.Module) {
	a := m.M
	var aX, b, V, B, C, aY, e, D, W, q, n, r, E, F, o, G int32
	var H, X, Y, i, c, s, aZ, a0, f, g, I, Z, aa, J, p, t int32
	var a1, a2, ab, K, h, L, ac, ad, ae, a3, a4, a5, N, d, af, ag int32
	var O, ah, u, ai, aj, ak, al, am, an, a6, a7, ao, ap, aq, ar, as int32
	var at, a8, a9, au, ba, av, P, aw, bb, ax, ay, Q, R, S, az, aA int32
	var v, aB, aC, aD, aE, w, aF, aG, bc, bd, be, bf, aH, aI, aJ, aK int32
	var bg, x, aL int32
	var bh, bi, y, bj, aM, bk, z, bl, aN, j, bm, bn, k, bo, aO, aP int64
	var bp, aQ, bq, l, br, aR, aS, bs, aT, bt int64
	var A, aU, bu, T, aV, U, aW float64
	_, _, _ = a3, bb, bc
	aX = m.G0
	b = aX - 64
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, _consts[97]))
	if V < 1 {
		goto k
	}
	B = V
	C = 0
l:
	aY = *(*int32)(unsafe.Add(a, _consts[98]))
	e = *(*int32)(unsafe.Add(a, uint32(aY+C<<2)))
	if e < 1 {
		x = B
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[52]))
	W = int32(uint32(e) >> 5)
	bh = *(*int64)(unsafe.Add(a, uint32(D+W&67108608+W&224)))
	if int64(uint64(bh)>>(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&1 == 0 {
		x = B
		goto f
	}
	q = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	r = n + e
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	o = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G == q {
		f = q
		g = q
		goto b
	}
	H = n + G
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(X) < uint32(Y) {
		goto m
	}
	i = Y
n:
	c = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if c == G+16 {
		f = i
		g = c
		goto b
	}
	if c < 1 {
		f = i
		g = c
		goto b
	}
	s = D + int32(uint32(c)>>5)&67108832
	bi = *(*int64)(unsafe.Add(a, uint32(s)))
	y = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if bi&y == 0 {
		f = i
		g = c
		goto b
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[99]))
	if a0 == aZ {
		goto o
	}
	bj = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if bj&y == 0 {
		f = i
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 1
o:
	aM = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if aM&y != 0 {
		f = i
		g = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aM | y
	f = i
	g = c
b:
	if o == 0 {
		K = q
		h = f
		goto p
	}
	I = n + o
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(Z) < uint32(aa) {
		goto q
	}
	J = aa
r:
	p = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if p == o+16 {
		goto d
	}
	if p < 1 {
		goto d
	}
	t = D + int32(uint32(p)>>5)&67108832
	bk = *(*int64)(unsafe.Add(a, uint32(t)))
	z = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(p)>>4))) % 64)
	if bk&z == 0 {
		goto d
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[99]))
	if a2 == a1 {
		goto s
	}
	bl = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if bl&z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 1
s:
	aN = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if aN&z != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aN | z
d:
	if uint32(f) < uint32(J) {
		goto t
	}
	ab = J
u:
	K = p
	h = ab
p:
	L = 0
	ac = *(*int32)(unsafe.Add(a, _consts[99]))
	ad = base.B2i32(F != L) & base.B2i32(E != L) & base.B2i32(ac == L)
	if ad != 1 {
		N = ac
		d = n
		goto v
	}
	ae = E << 2
	if ae == 0 {
		goto w
	}
	base.MemoryFill(m, n+F, int32(0), ae)
w:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	a5 = *(*int32)(unsafe.Add(a, _consts[99]))
	N = a5
	d = a4
v:
	if N != 0 {
		goto x
	}
	O = 0
y:
	if uint32(h) <= uint32(O) {
		av = N
		goto z
	}
	ah = d + e
	u = O
A:
	ai = u << 3
	aj = d + g + ai
	j = *(*int64)(unsafe.Add(a, uint32(aj)))
	if j == -1 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
g:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	A = *(*float64)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if al != 4 {
		aU = A
		goto C
	}
	if base.F64_lt(A, float64(2.251799813685248e+15)) != 0 {
		goto h
	}
	aU = base.F64_add(A, float64(-2.251799813685248e+15))
C:
	am = 1
	an = base.I32_trunc_sat_f64_s(aU)
	if an < am {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(an) < uint32(a6) {
		ao = am
		goto D
	}
h:
	a7 = Fn2021(m, A, al)
	a = m.M
	ao = a7
D:
	if ao == 0 {
		goto E
	}
	if ad == 0 {
		goto e
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+48))
	ap = base.I32_trunc_sat_f64_u(bu)
	aq = (int32(uint32(ap)>>3) ^ int32(uint32(ap)>>19)) * 2146121005
	ar = int32(uint32(aq)>>15) ^ aq
F:
	as = ar & (E + -1)
	at = d + F + as<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a8 != 0 {
		ar = as + 1
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = u + 1
e:
	au = u + 1
	if au != h {
		u = au
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, _consts[99]))
	av = ba
z:
	if av == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+e)+20))
	if uint32(h) <= uint32(P) {
		goto i
	}
	aw = P << 3
	bb = 0
	ax = *(*int32)(unsafe.Add(a, _consts[52]))
	ay = *(*int32)(unsafe.Add(a, _consts[51]))
	Q = d + (g + aw)
	R = d + (K + aw)
	S = P
G:
	k = *(*int64)(unsafe.Add(a, uint32(Q)))
	if k == -1 {
		goto a
	}
	if 18444492273895866367 < uint64(k) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
c:
	if o == 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(R)))
	if 18444492273895866367 < uint64(l) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
a:
	aH = 8
	aI = S + 1
	if h != aI {
		Q = Q + aH
		R = R + aH
		S = aI
		goto G
	}
i:
	aJ = d
	aK = h
J:
	*(*int32)(unsafe.Add(a, uint32(aJ+e)+20)) = aK
	bg = *(*int32)(unsafe.Add(a, _consts[97]))
	x = bg
f:
	aL = C + 1
	if aL < x {
		B = x
		C = aL
		goto l
	}
k:
	m.G0 = b + 64
	return
m:
	i = X
	goto n
q:
	J = Z
	goto r
t:
	ab = f
	goto u
x:
	af = *(*int32)(unsafe.Add(a, uint32(d+e)+20))
	if uint32(af) < uint32(h) {
		goto K
	}
	ag = h
L:
	O = ag
	goto y
K:
	ag = af
	goto L
B:
	if j&4398046511104 != 0 {
		ak = b + 48
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
E:
	*(*int64)(unsafe.Add(a, uint32(aj))) = -1
	if o == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(d+K+ai))) = -2251799813685248
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = a9 + 1
	goto e
j:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[53]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(e)>>9)))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = bf
	aK = S
	goto J
H:
	if k&4398046511104 == 0 {
		goto N
	}
	az = b + 32
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aP = bo
O:
	aA = base.I32_wrap_i64(aP)
	if uint32(aA) < 3 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if aA != 4 {
		aV = T
		goto P
	}
	if base.F64_lt(T, float64(2.251799813685248e+15)) != 0 {
		goto c
	}
	aV = base.F64_add(T, float64(-2.251799813685248e+15))
P:
	v = base.I32_trunc_sat_f64_s(aV)
	if uint32(v) < uint32(ay) {
		goto c
	}
	if v < 1 {
		goto c
	}
	aB = int32(uint32(v) >> 5)
	aC = ax + aB&67108608 + aB&224
	bp = *(*int64)(unsafe.Add(a, uint32(aC)))
	aQ = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(v)>>4))) % 64)
	if bp&aQ == 0 {
		goto c
	}
	bq = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	if bq&aQ != 0 {
		goto j
	}
	goto c
N:
	aO = int64(uint64(k)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	aP = aO
	goto O
I:
	if l&4398046511104 == 0 {
		goto Q
	}
	aD = b + 16
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aS = br
R:
	aE = base.I32_wrap_i64(aS)
	if uint32(aE) < 3 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if aE != 4 {
		aW = U
		goto S
	}
	if base.F64_lt(U, float64(2.251799813685248e+15)) != 0 {
		goto a
	}
	aW = base.F64_add(U, float64(-2.251799813685248e+15))
S:
	w = base.I32_trunc_sat_f64_s(aW)
	if uint32(w) < uint32(ay) {
		goto a
	}
	if w < 1 {
		goto a
	}
	aF = int32(uint32(w) >> 5)
	aG = ax + aF&67108608 + aF&224
	bs = *(*int64)(unsafe.Add(a, uint32(aG)))
	aT = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(w)>>4))) % 64)
	if bs&aT == 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	if bt&aT == 0 {
		goto a
	}
	goto j
Q:
	aR = int64(uint64(l)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	aS = aR
	goto R
}
func Fn2077(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, eE, b, o, az, bs, f, bt, bu, bv, bw, c, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, u, aA, aB, bN int32
	var bO, bP, bQ, d, bR, bS, bT, bU, bV, bW, bX, bY, p, q, r, S int32
	var P, aC, bZ, b0, aD, b1, aE, b2, aF, b3, aG, T, aH, aI, aJ, v int32
	var aK, aL, aM, b4, b5, b6, aN, b7, b8, b9, w, U, V, W, ca, cb int32
	var cc, cd, aO, ce, cf, cg, ch, ci, cj, ck, X int32
	var aP, cl, Y, Q, e, h, cm, x, cn, co, Z, cp, cq, cr, cs, ct int64
	var i, cu, y, cv, cw, aa, cx, cy, cz, cA, cB, cC, eF, aQ, eG, ab int64
	var cD, aR, aS, cE, s, z, cF, cG, ac, cH, cI, cJ, cK, cL, cM, A int64
	var cN, cO, ad, cP, cQ, cR, cS, cT, cU, eH, aT, eI, ae, cV, aU, aV int64
	var cW, t, B, cX, cY, af, cZ, c0, c1, c2, c3, c4, C, c5, c6, ag int64
	var c7, c8, c9, da, db, dc, eJ, aW, eK, ah, dd, aX, aY, ai, aj, ak int64
	var eL, de, df, dg, eM, eN, dh, di, dj, eO, eP, dk, dl, dm, eQ, j int64
	var dn, D, do, dp, al, dq, dr, ds, dt, du, k, dv, E, dw, dx, am int64
	var dy, dz, dA, dB, dC, dD, eR, aZ, eS, an, dE, a0, a1, dF, F, G int64
	var dG, dH, ao, dI, dJ, dK, dL, dM, dN, H, dO, dP, ap, dQ, dR, dS int64
	var dT, dU, dV, eT, a2, eU, aq, dW, a3, a4, dX, I, J, dY, dZ, ar int64
	var d0, d1, d2, d3, d4, d5, K, d6, d7, as, d8, d9, ea, eb, ec, ed int64
	var eV, a5, eW, at, ee, a6, a7, a8, a9, ba, ef, l, g, n, L, R int64
	var bb, eg, eh, ei, ej, bc, bd, be, ek, bf, N, bg, bh, au, el, em int64
	var av, bi, en, bj, aw, eo, bk, ep, eq, ax, O, er, es, et, eu, bl int64
	var ev, bm, ew, ex, ey, bn, ez, bo, bp, bq, eA, eB, br, eC, eD int64
	ay = 0
	eE = m.G0
	b = eE - 288
	m.G0 = b
	aP = base.I64_reinterpret_f64(l0)
	o = base.I32_wrap_i64(int64(uint64(aP)>>52)) & 2047
	if 2045 < uint32(o+-1) {
		X = ay
		goto b
	}
	cl = aP & 4503599627370495
	az = base.B2i32(cl != 0) | base.B2i32(uint32(o) < 2)
	Y = aP & 1
	bs = o + -1077
	Q = cl << 2
	e = Q | 18014398509481984
	if uint32(o) < 1077 {
		goto k
	}
	f = int32(uint32(bs*78913)>>18) - base.B2i32(1080 < uint32(o))
	if 31 < uint32(f) {
		X = ay
		goto b
	}
	bt = b + 128
	bu = f << 4
	h = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[103])))
	cm = 0
	x = 32
	cn = int64(uint64(e) >> (uint(x) % 64))
	co = int64(uint64(h) >> (uint(x) % 64))
	Z = 4294967295
	cp = e & Z
	cq = h & Z
	cr = cp * cq
	cs = int64(uint64(cr)>>(uint(x)%64)) + cp*co
	ct = cs&Z + cn*cq
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = cm*h + cm*e + cn*co + int64(uint64(cs)>>(uint(x)%64)) + int64(uint64(ct)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(bt))) = ct<<(uint(x)%64) | cr&Z
	bv = b + 112
	i = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[104])))
	cu = 0
	y = 32
	cv = int64(uint64(e) >> (uint(y) % 64))
	cw = int64(uint64(i) >> (uint(y) % 64))
	aa = 4294967295
	cx = e & aa
	cy = i & aa
	cz = cx * cy
	cA = int64(uint64(cz)>>(uint(y)%64)) + cx*cw
	cB = cA&aa + cv*cy
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = cu*i + cu*e + cv*cw + int64(uint64(cA)>>(uint(y)%64)) + int64(uint64(cB)>>(uint(y)%64))
	*(*int64)(unsafe.Add(a, uint32(bv))) = cB<<(uint(y)%64) | cz&aa
	bw = b + 96
	cC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	aQ = cC + eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ab = eG + base.I64_extend_i32_u(base.B2i32(uint64(aQ) < uint64(cC)))
	c = f - o + int32(uint32(f*1217359)>>19) + 1138
	if c <= 63 {
		goto l
	}
	aR = int64(uint64(ab) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aS = 0
d:
	*(*int64)(unsafe.Add(a, uint32(bw))) = aR
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = aS
	bx = b + 80
	cE = 0
	s = Q | 18014398509481986
	z = 32
	cF = int64(uint64(s) >> (uint(z) % 64))
	cG = int64(uint64(h) >> (uint(z) % 64))
	ac = 4294967295
	cH = s & ac
	cI = h & ac
	cJ = cH * cI
	cK = int64(uint64(cJ)>>(uint(z)%64)) + cH*cG
	cL = cK&ac + cF*cI
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = cE*h + cE*s + cF*cG + int64(uint64(cK)>>(uint(z)%64)) + int64(uint64(cL)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(bx))) = cL<<(uint(z)%64) | cJ&ac
	by = b + 64
	cM = 0
	A = 32
	cN = int64(uint64(s) >> (uint(A) % 64))
	cO = int64(uint64(i) >> (uint(A) % 64))
	ad = 4294967295
	cP = s & ad
	cQ = i & ad
	cR = cP * cQ
	cS = int64(uint64(cR)>>(uint(A)%64)) + cP*cO
	cT = cS&ad + cN*cQ
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = cM*i + cM*s + cN*cO + int64(uint64(cS)>>(uint(A)%64)) + int64(uint64(cT)>>(uint(A)%64))
	*(*int64)(unsafe.Add(a, uint32(by))) = cT<<(uint(A)%64) | cR&ad
	bz = b + 48
	cU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aT = cU + eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	ae = eI + base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(cU)))
	if c <= 63 {
		goto m
	}
	aU = int64(uint64(ae) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aV = 0
e:
	*(*int64)(unsafe.Add(a, uint32(bz))) = aU
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = aV
	bA = b + 32
	cW = 0
	t = Q - base.I64_extend_i32_u(az) + 18014398509481983
	B = 32
	cX = int64(uint64(t) >> (uint(B) % 64))
	cY = int64(uint64(h) >> (uint(B) % 64))
	af = 4294967295
	cZ = t & af
	c0 = h & af
	c1 = cZ * c0
	c2 = int64(uint64(c1)>>(uint(B)%64)) + cZ*cY
	c3 = c2&af + cX*c0
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = cW*h + cW*t + cX*cY + int64(uint64(c2)>>(uint(B)%64)) + int64(uint64(c3)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(bA))) = c3<<(uint(B)%64) | c1&af
	bB = b + 16
	c4 = 0
	C = 32
	c5 = int64(uint64(t) >> (uint(C) % 64))
	c6 = int64(uint64(i) >> (uint(C) % 64))
	ag = 4294967295
	c7 = t & ag
	c8 = i & ag
	c9 = c7 * c8
	da = int64(uint64(c9)>>(uint(C)%64)) + c7*c6
	db = da&ag + c5*c8
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = c4*i + c4*t + c5*c6 + int64(uint64(da)>>(uint(C)%64)) + int64(uint64(db)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(bB))) = db<<(uint(C)%64) | c9&ag
	dc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aW = dc + eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = eK + base.I64_extend_i32_u(base.B2i32(uint64(aW) < uint64(dc)))
	if c <= 63 {
		goto n
	}
	aX = int64(uint64(ah) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aY = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	ai = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint32(f) <= 21 {
		goto o
	}
	l = ak
	g = aj
	p = 0
	q = 0
	r = f
	n = ai
a:
	if p != 0 {
		L = l
		R = g
		S = p
		P = q
		aC = r
		bb = n
		goto g
	}
	if q == 0 {
		goto p
	}
	L = l
	R = g
	S = p
	P = q
	aC = r
	bb = n
g:
	eg = 10
	eh = base.I64_div_u_s(bb, eg)
	ei = base.I64_div_u_s(L, eg)
	if uint64(eh) <= uint64(ei) {
		goto q
	}
	bZ = 0
	aD = bZ
	bc = L
	aE = bZ
	be = R
	aF = S
	aG = P
	bf = eh
	bg = ei
	b0 = aD
	ej = bc
	b1 = aE
	bd = be
	b2 = aF
	b3 = aG
	ek = bf
	N = bg
r:
	if b0 != 0 {
		goto s
	}
	T = b3
t:
	if base.I32_wrap_i64(ej+N*4294967286) != 0 {
		goto u
	}
	aH = b2
v:
	aI = b1 + 1
	bh = 10
	au = base.I64_div_u_s(bd, bh)
	aJ = base.I32_wrap_i64(bd + au*4294967286)
	el = base.I64_div_u_s(ek, bh)
	em = base.I64_div_u_s(N, bh)
	if uint64(em) < uint64(el) {
		aD = aJ
		bc = N
		aE = aI
		be = au
		aF = aH
		aG = T
		bf = el
		bg = em
		b0 = aD
		ej = bc
		b1 = aE
		bd = be
		b2 = aF
		b3 = aG
		ek = bf
		N = bg
		goto r
	}
	if aH == 0 {
		goto w
	}
	av = N
	aK = aI
	bi = au
	aL = T
	aM = aJ
x:
	en = base.I64_div_u_s(av, int64(10))
	if base.I32_wrap_i64(en*4294967286+av) == 0 {
		goto y
	}
	w = aM
	ax = av
	U = aK
	O = bi
	V = aL
	W = 1
c:
	if O&1 == 0 {
		goto z
	}
	ca = 5
A:
	if w == 5 {
		goto B
	}
	cb = w
C:
	if V != 0 {
		goto D
	}
	cc = w
E:
	ci = (base.I32_wrap_i64(Y)|(W^-1))&base.B2i32(O == ax) | base.B2i32(4 < uint32(cc))
	cj = U
	eD = O
	ck = aC
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj + ck
	*(*int64)(unsafe.Add(a, uint32(l1))) = eD + base.I64_extend_i32_u(ci)&1
	X = 1
b:
	m.G0 = b + 288
	return X
p:
	er = 100
	es = base.I64_div_u_s(n, er)
	et = base.I64_div_u_s(l, er)
	if uint64(et) < uint64(es) {
		goto G
	}
	cd = 0
	bl = g
	aO = 0
	ev = n
	bm = l
H:
	ew = 10
	ex = base.I64_div_u_s(ev, ew)
	ey = base.I64_div_u_s(bm, ew)
	if uint64(ex) <= uint64(ey) {
		cg = cd
		br = bl
		ch = aO
		eC = bm
		goto I
	}
	bn = bl
	ce = aO
	ez = ex
	bo = ey
J:
	cf = ce + 1
	bp = 10
	bq = base.I64_div_u_s(bn, bp)
	eA = base.I64_div_u_s(ez, bp)
	eB = base.I64_div_u_s(bo, bp)
	if uint64(eB) < uint64(eA) {
		bn = bq
		ce = cf
		ez = eA
		bo = eB
		goto J
	}
	cg = base.B2i32(4 < uint64(bq*-10+bn))
	br = bq
	ch = cf
	eC = bo
I:
	ci = base.B2i32(br == eC) | cg
	cj = ch
	eD = br
	ck = r
	goto F
k:
	bM = 1077 - o
	u = int32(uint32(bM*732923)>>20) - base.B2i32(o != 1076)
	aA = bM - u
	if 63 < aA {
		X = ay
		goto b
	}
	aB = u + bs
	bN = b + 272
	bO = aA << 4
	j = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[101])))
	dn = 0
	D = 32
	do = int64(uint64(e) >> (uint(D) % 64))
	dp = int64(uint64(j) >> (uint(D) % 64))
	al = 4294967295
	dq = e & al
	dr = j & al
	ds = dq * dr
	dt = int64(uint64(ds)>>(uint(D)%64)) + dq*dp
	du = dt&al + do*dr
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = dn*j + dn*e + do*dp + int64(uint64(dt)>>(uint(D)%64)) + int64(uint64(du)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(bN))) = du<<(uint(D)%64) | ds&al
	bP = b + 256
	k = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[102])))
	dv = 0
	E = 32
	dw = int64(uint64(e) >> (uint(E) % 64))
	dx = int64(uint64(k) >> (uint(E) % 64))
	am = 4294967295
	dy = e & am
	dz = k & am
	dA = dy * dz
	dB = int64(uint64(dA)>>(uint(E)%64)) + dy*dx
	dC = dB&am + dw*dz
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = dv*k + dv*e + dw*dx + int64(uint64(dB)>>(uint(E)%64)) + int64(uint64(dC)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bP))) = dC<<(uint(E)%64) | dA&am
	bQ = b + 240
	dD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	aZ = dD + eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	an = eS + base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(dD)))
	d = u - aA*1217359>>19 + 60
	if d <= 63 {
		goto K
	}
	a0 = int64(uint64(an) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a1 = 0
h:
	*(*int64)(unsafe.Add(a, uint32(bQ))) = a0
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = a1
	bR = b + 224
	dF = 0
	F = Q | 18014398509481986
	G = 32
	dG = int64(uint64(F) >> (uint(G) % 64))
	dH = int64(uint64(j) >> (uint(G) % 64))
	ao = 4294967295
	dI = F & ao
	dJ = j & ao
	dK = dI * dJ
	dL = int64(uint64(dK)>>(uint(G)%64)) + dI*dH
	dM = dL&ao + dG*dJ
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = dF*j + dF*F + dG*dH + int64(uint64(dL)>>(uint(G)%64)) + int64(uint64(dM)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(bR))) = dM<<(uint(G)%64) | dK&ao
	bS = b + 208
	dN = 0
	H = 32
	dO = int64(uint64(F) >> (uint(H) % 64))
	dP = int64(uint64(k) >> (uint(H) % 64))
	ap = 4294967295
	dQ = F & ap
	dR = k & ap
	dS = dQ * dR
	dT = int64(uint64(dS)>>(uint(H)%64)) + dQ*dP
	dU = dT&ap + dO*dR
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = dN*k + dN*F + dO*dP + int64(uint64(dT)>>(uint(H)%64)) + int64(uint64(dU)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(bS))) = dU<<(uint(H)%64) | dS&ap
	bT = b + 192
	dV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	a2 = dV + eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aq = eU + base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(dV)))
	if d <= 63 {
		goto L
	}
	a3 = int64(uint64(aq) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a4 = 0
i:
	*(*int64)(unsafe.Add(a, uint32(bT))) = a3
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = a4
	bU = b + 176
	dX = 0
	I = Q - base.I64_extend_i32_u(az) + 18014398509481983
	J = 32
	dY = int64(uint64(I) >> (uint(J) % 64))
	dZ = int64(uint64(j) >> (uint(J) % 64))
	ar = 4294967295
	d0 = I & ar
	d1 = j & ar
	d2 = d0 * d1
	d3 = int64(uint64(d2)>>(uint(J)%64)) + d0*dZ
	d4 = d3&ar + dY*d1
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = dX*j + dX*I + dY*dZ + int64(uint64(d3)>>(uint(J)%64)) + int64(uint64(d4)>>(uint(J)%64))
	*(*int64)(unsafe.Add(a, uint32(bU))) = d4<<(uint(J)%64) | d2&ar
	bV = b + 160
	d5 = 0
	K = 32
	d6 = int64(uint64(I) >> (uint(K) % 64))
	d7 = int64(uint64(k) >> (uint(K) % 64))
	as = 4294967295
	d8 = I & as
	d9 = k & as
	ea = d8 * d9
	eb = int64(uint64(ea)>>(uint(K)%64)) + d8*d7
	ec = eb&as + d6*d9
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = d5*k + d5*I + d6*d7 + int64(uint64(eb)>>(uint(K)%64)) + int64(uint64(ec)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(bV))) = ec<<(uint(K)%64) | ea&as
	bW = b + 144
	ed = *(*int64)(unsafe.Add(a, uint32(b)+184))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+160))
	a5 = ed + eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	at = eW + base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(ed)))
	if d <= 63 {
		goto M
	}
	a6 = int64(uint64(at) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a7 = 0
j:
	*(*int64)(unsafe.Add(a, uint32(bW))) = a6
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = a7
	bX = 1
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if uint32(bX) < uint32(u) {
		goto N
	}
	L = a8
	R = ba
	S = base.B2i32(Y == 0) & az
	P = bX
	aC = aB
	bb = a9 - Y
	goto g
l:
	if c == 0 {
		aR = aQ
		aS = ab
		goto d
	}
	cD = base.I64_extend_i32_u(c)
	aR = ab<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aQ)>>(uint(cD)%64))
	aS = int64(uint64(ab) >> (uint(cD) % 64))
	goto d
m:
	if c == 0 {
		aU = aT
		aV = ae
		goto e
	}
	cV = base.I64_extend_i32_u(c)
	aU = ae<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aT)>>(uint(cV)%64))
	aV = int64(uint64(ae) >> (uint(cV) % 64))
	goto e
n:
	if c == 0 {
		aX = aW
		aY = ah
		goto f
	}
	dd = base.I64_extend_i32_u(c)
	aX = ah<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aW)>>(uint(dd)%64))
	aY = int64(uint64(ah) >> (uint(dd) % 64))
	goto f
o:
	eL = base.I64_rem_u_s(e, int64(5))
	if eL != 0 {
		goto O
	}
	bC = 0
	de = e
P:
	bD = bC + 1
	df = 5
	dg = base.I64_div_u_s(de, df)
	eM = base.I64_rem_u_s(dg, df)
	if eM == 0 {
		bC = bD
		de = dg
		goto P
	}
	l = ak
	g = aj
	p = 0
	q = base.B2i32(uint32(f) <= uint32(bD))
	r = f
	n = ai
	goto a
O:
	if base.I32_wrap_i64(Y) != 0 {
		goto Q
	}
	bE = 0
	eN = base.I64_rem_u_s(t, int64(5))
	if eN != 0 {
		bH = bE
		goto R
	}
	bF = 0
	dh = t
S:
	bG = bF + 1
	di = 5
	dj = base.I64_div_u_s(dh, di)
	eO = base.I64_rem_u_s(dj, di)
	if eO == 0 {
		bF = bG
		dh = dj
		goto S
	}
	bH = bG
R:
	l = ak
	g = aj
	p = base.B2i32(uint32(f) <= uint32(bH))
	q = bE
	r = f
	n = ai
	goto a
Q:
	bI = 0
	eP = base.I64_rem_u_s(s, int64(5))
	if eP != 0 {
		bL = bI
		goto T
	}
	bJ = 0
	dk = s
U:
	bK = bJ + 1
	dl = 5
	dm = base.I64_div_u_s(dk, dl)
	eQ = base.I64_rem_u_s(dm, dl)
	if eQ == 0 {
		bJ = bK
		dk = dm
		goto U
	}
	bL = bK
T:
	l = ak
	g = aj
	p = 0
	q = bI
	r = f
	n = ai - base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(bL)))
	goto a
K:
	if d == 0 {
		a0 = aZ
		a1 = an
		goto h
	}
	dE = base.I64_extend_i32_u(d)
	a0 = an<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(aZ)>>(uint(dE)%64))
	a1 = int64(uint64(an) >> (uint(dE) % 64))
	goto h
L:
	if d == 0 {
		a3 = a2
		a4 = aq
		goto i
	}
	dW = base.I64_extend_i32_u(d)
	a3 = aq<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(a2)>>(uint(dW)%64))
	a4 = int64(uint64(aq) >> (uint(dW) % 64))
	goto i
M:
	if d == 0 {
		a6 = a5
		a7 = at
		goto j
	}
	ee = base.I64_extend_i32_u(d)
	a6 = at<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(a5)>>(uint(ee)%64))
	a7 = int64(uint64(at) >> (uint(ee) % 64))
	goto j
N:
	bY = 0
	if !(uint32(u) <= 62) {
		l = a8
		g = ba
		p = bY
		q = 0
		r = aB
		n = a9
		goto a
	}
	ef = -1
	l = a8
	g = ba
	p = bY
	q = base.B2i32(e&(ef<<(uint(base.I64_extend_i32_u(u))%64)^ef) == 0)
	r = aB
	n = a9
	goto a
q:
	v = 0
	if S == v {
		w = v
		ax = L
		U = v
		O = R
		V = P
		W = v
		goto c
	}
	av = L
	aK = v
	bi = R
	aL = P
	aM = v
	goto x
s:
	T = 0
	goto t
u:
	aH = 0
	goto v
w:
	w = aJ
	ax = N
	U = aI
	O = au
	V = T
	W = 0
	goto c
y:
	b4 = aM
	b5 = aK
	bj = bi
	b6 = aL
	aw = en
V:
	if b4 != 0 {
		goto W
	}
	aN = b6
X:
	b7 = 1
	b8 = b5 + b7
	eo = 10
	bk = base.I64_div_u_s(bj, eo)
	ep = 4294967286
	b9 = base.I32_wrap_i64(bj + bk*ep)
	eq = base.I64_div_u_s(aw, eo)
	if base.I32_wrap_i64(aw+eq*ep) == 0 {
		b4 = b9
		b5 = b8
		bj = bk
		b6 = aN
		aw = eq
		goto V
	}
	w = b9
	ax = aw
	U = b8
	O = bk
	V = aN
	W = b7
	goto c
W:
	aN = 0
	goto X
z:
	ca = 4
	goto A
B:
	cb = ca
	goto C
D:
	cc = cb
	goto E
G:
	eu = base.I64_div_u_s(g, int64(100))
	cd = base.B2i32(49 < uint64(eu*-100+g))
	bl = eu
	aO = 2
	ev = es
	bm = et
	goto H
}
func Fn2085(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bW, b, P, Q, g, aC, h, aD, e, c, n, aE, aF, bX, i, o int32
	var bY, bZ, b0, R, b1, aG, S, x, b2, b3, aH, b4, b5, b6, b7, aI int32
	var aJ, T, y, b8, b9, ca, aK, cb, j, p, cc, cd, ce, U, cf, aL int32
	var V, z, cg, ch, aM, ci, cj, ck, cl, q, cm, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, cn, k, r, co, cp, cq, W, cr, aV, X, A, cs, ct int32
	var aW, cu, cv, cw, cx, aX, aY, Y, B, cy, cz, cA, aZ, cB, l, s int32
	var cC, cD, cE, Z, cF, a0, aa, C, cG, cH, a1, cI, cJ, cK, cL, d int32
	var f, a2, a3, a4, a5, ab, ac, D, E, F, cM, a6, cN, a7, cO, cP int32
	var ad, ae, a8, af, ag, a9, cQ, ba, bb, bc, cR, bd, ah, ai, G, aj int32
	var H, cS, be, cT, bf, cU, cV, ak, al, bg, bh, am, an, bi, cW, bj int32
	var bk, cX, t int32
	var u, v, cY, cZ, ao, c0, c1, bl, c2, c3, bm, ap, c4, c5, bn, bo int64
	var aq, bp, ar, bq, br, I, bs, bt, bu, c6, c7, c8, bv, as, c9, da int64
	var bw, bx, at, by, au, bz, bA, J, bB, bC, bD, db, dc, dd, bE, av int64
	var de, df, bF, bG, aw, bH, ax, bI, bJ, K, bK, bL, bM, dg, dh, di int64
	var bN, ay, dj, dk, bO, bP, az, bQ, aA, bR, bS, L, bT, bU, bV, dl int64
	var aB, w int64
	var dm, dn, do, dp, dq, dr, ds, N, dt, du, dv, O, dw, dx float64
	_, _, _, _, _, _, _, _, _, _, _, _ = bZ, b4, b7, cd, ci, cl, cp, cu, cx, cD, cI, cL
	bW = m.G0
	b = bW - 80
	m.G0 = b
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v != 1 {
		goto i
	}
	if u != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	dm = *(*float64)(unsafe.Add(a, uint32(l1)))
	dn = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(dm, dn)
j:
	m.G0 = b + 80
	return
i:
	if v == 1 {
		goto d
	}
	P = base.I32_wrap_i64(v)
	if P&-129 == 67 {
		goto a
	}
	switch P + -6 {
	case 0:
		goto a
	case 1:
		goto u
	default:
	}
	if P != 72 {
		goto d
	}
a:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cZ
	Fn2083(m, b+56, b+16)
	a = m.M
	dw = *(*float64)(unsafe.Add(a, uint32(b)+56))
	g = base.I32_trunc_sat_f64_u(dw)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto v
	}
	aC = g
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	Fn2083(m, b+32, b)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	dx = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	h = base.I32_trunc_sat_f64_u(dx)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	e = *(*int32)(unsafe.Add(a, uint32(aD+h)))
	c = *(*int32)(unsafe.Add(a, uint32(aD+g)))
	n = e + c
	if ao != 195 {
		goto k
	}
	if bl != 195 {
		goto k
	}
	aE = n + 4
	if uint32(aE) < 8193 {
		goto x
	}
	aF = 195
	bX = m.G0
	i = bX - 32
	m.G0 = i
	o = aE
l:
	bY = *(*int32)(unsafe.Add(a, _consts[51]))
	if bY != 0 {
		goto y
	}
	Fn1987(m)
	a = m.M
	goto l
d:
	if u == 1 {
		goto m
	}
	Q = base.I32_wrap_i64(u)
	if Q&-129 == 67 {
		goto a
	}
	switch Q + -6 {
	case 0:
		goto a
	case 1:
		goto z
	default:
	}
	if Q == 72 {
		goto a
	}
m:
	if v != 1 {
		goto A
	}
	dq = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = dq
e:
	if u != 1 {
		goto B
	}
	dt = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = dt
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(N, O)
	goto j
u:
	do = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(do) != 0 {
		goto a
	}
	goto d
z:
	dp = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dp) == 0 {
		goto m
	}
	goto a
A:
	switch base.I32_wrap_i64(v) + -2 {
	case 0:
		goto C
	default:
	case 5:
		goto D
	}
E:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	goto e
D:
	ds = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ds) != 0 {
		goto E
	}
	N = float64(0)
	goto e
C:
	dr = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dr))
	goto e
B:
	switch base.I32_wrap_i64(u) + -2 {
	case 0:
		goto F
	default:
	case 5:
		goto G
	}
H:
	O = math.Float64frombits(uint64(0x7ff8000000000000))
	goto f
G:
	dv = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dv) != 0 {
		goto H
	}
	O = float64(0)
	goto f
F:
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(du))
	goto f
v:
	aC = 0
	goto w
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	goto j
k:
	aS = n << 1
	aT = aS + 4
	if uint32(aT) < 8193 {
		goto I
	}
	aU = 67
	cn = m.G0
	k = cn - 32
	m.G0 = k
	r = aT
n:
	co = *(*int32)(unsafe.Add(a, _consts[51]))
	if co != 0 {
		goto J
	}
	Fn1987(m)
	a = m.M
	goto n
g:
	cm = 0
	aN = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = aN + q
	*(*int32)(unsafe.Add(a, uint32(aO))) = n
	if c == cm {
		goto K
	}
	aP = 4
	base.MemoryCopy(m, aO+aP, aN+g+aP, c)
K:
	if e == 0 {
		goto L
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	aR = 4
	base.MemoryCopy(m, aQ+q+c+aR, aQ+h+aR, e)
L:
	w = 195
	t = q
	goto b
x:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+11)>>3))+uint32(_consts[71]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[5]))))
	T = aI * 12
	y = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	b8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	if uint32(b8) <= uint32(y) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6]))) = y + aJ
	b9 = *(*int32)(unsafe.Add(a, _consts[8]))
	ca = 195
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(y)>>4)))) = uint8(ca)
	q = y
	goto g
N:
	q = aH
	goto g
O:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = b5
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	c6 = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(c6) >> 20)
	b6 = *(*int32)(unsafe.Add(a, _consts[107]))
	b7 = Fn1957(m, b6, 33561946, i)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = i + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))) = x + aG
	b3 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(x)>>4)))) = uint8(aF)
	aH = x
	goto o
y:
	bZ = 0
	c2 = *(*int64)(unsafe.Add(a, _consts[108]))
	c3 = *(*int64)(unsafe.Add(a, _consts[109]))
	bm = c2 + c3
	ap = int64(*(*uint32)(unsafe.Add(a, _consts[110])))
	c4 = *(*int64)(unsafe.Add(a, _consts[111]))
	if c4 < 51 {
		ar = ap
		goto Q
	}
	c5 = *(*int64)(unsafe.Add(a, _consts[112]))
	bn = c5 << 1
	bo = 134217728
	if bn < bo {
		goto R
	}
	aq = bo
S:
	if ap < aq {
		goto T
	}
	bp = ap
U:
	ar = bp
Q:
	bq = 134217728
	br = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	if uint64(br) < uint64(bq) {
		goto V
	}
	I = 0
W:
	bs = 1048576
	if uint64(bs) < uint64(I) {
		goto X
	}
	bt = bs
Y:
	if uint64(I) < uint64(ar) {
		goto Z
	}
	bu = ar
aa:
	if bm < bu {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[108])) = 0
	Fn2006(m, bm)
	a = m.M
ab:
	if uint32(o) < 8193 {
		goto ac
	}
	b0 = Fn2007(m, o, aF)
	a = m.M
	aH = b0
	goto o
R:
	aq = bn
	goto S
T:
	bp = aq
	goto U
V:
	I = int64(uint64(bq-br) >> 2)
	goto W
X:
	bt = I
	goto Y
Z:
	bu = bt
	goto aa
ac:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[71]))))
	b1 = Fn2005(m, R)
	a = m.M
	if b1 == 0 {
		goto O
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[5]))))
	S = R * 12
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	if uint32(b2) <= uint32(x) {
		o = aG
		goto l
	}
	goto P
M:
	aK = 195
	cb = m.G0
	j = cb - 32
	m.G0 = j
	p = aJ
p:
	cc = *(*int32)(unsafe.Add(a, _consts[51]))
	if cc != 0 {
		goto ad
	}
	Fn1987(m)
	a = m.M
	goto p
ae:
	q = aM
	goto g
af:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cj
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	db = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(db) >> 20)
	ck = *(*int32)(unsafe.Add(a, _consts[107]))
	cl = Fn1957(m, ck, 33561946, j)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = j + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6]))) = z + aL
	ch = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(z)>>4)))) = uint8(aK)
	aM = z
	goto q
ad:
	cd = 0
	c7 = *(*int64)(unsafe.Add(a, _consts[108]))
	c8 = *(*int64)(unsafe.Add(a, _consts[109]))
	bv = c7 + c8
	as = int64(*(*uint32)(unsafe.Add(a, _consts[110])))
	c9 = *(*int64)(unsafe.Add(a, _consts[111]))
	if c9 < 51 {
		au = as
		goto ah
	}
	da = *(*int64)(unsafe.Add(a, _consts[112]))
	bw = da << 1
	bx = 134217728
	if bw < bx {
		goto ai
	}
	at = bx
aj:
	if as < at {
		goto ak
	}
	by = as
al:
	au = by
ah:
	bz = 134217728
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	if uint64(bA) < uint64(bz) {
		goto am
	}
	J = 0
an:
	bB = 1048576
	if uint64(bB) < uint64(J) {
		goto ao
	}
	bC = bB
ap:
	if uint64(J) < uint64(au) {
		goto aq
	}
	bD = au
ar:
	if bv < bD {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[108])) = 0
	Fn2006(m, bv)
	a = m.M
as:
	if uint32(p) < 8193 {
		goto at
	}
	ce = Fn2007(m, p, aK)
	a = m.M
	aM = ce
	goto q
ai:
	at = bw
	goto aj
ak:
	by = at
	goto al
am:
	J = int64(uint64(bz-bA) >> 2)
	goto an
ao:
	bC = J
	goto ap
aq:
	bD = bC
	goto ar
at:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[71]))))
	cf = Fn2005(m, U)
	a = m.M
	if cf == 0 {
		goto af
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[5]))))
	V = U * 12
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	cg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	if uint32(cg) <= uint32(z) {
		p = aL
		goto p
	}
	goto ag
h:
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	a2 = f + d
	*(*int32)(unsafe.Add(a, uint32(a2))) = n
	a3 = a2 + 4
	if ao != 195 {
		goto au
	}
	if c == 0 {
		goto c
	}
	a4 = c & 3
	if uint32(c) < 4 {
		ae = 0
		goto av
	}
	a5 = 0
	ab = d
	ac = g
aw:
	D = f + ab
	E = 4
	F = f + ac
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	*(*uint16)(unsafe.Add(a, uint32(D+E))) = uint16(cM)
	a6 = 6
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	*(*uint16)(unsafe.Add(a, uint32(D+a6))) = uint16(cN)
	a7 = 8
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(F+a6))))
	*(*uint16)(unsafe.Add(a, uint32(D+a7))) = uint16(cO)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	*(*uint16)(unsafe.Add(a, uint32(D+10))) = uint16(cP)
	ad = a5 + E
	if c&-4 != ad {
		a5 = ad
		ab = ab + a7
		ac = ac + E
		goto aw
	}
	if a4 == 0 {
		goto c
	}
	ae = ad
av:
	a8 = 4
	af = ae + g + f + a8
	ag = d + ae<<1 + f + a8
	a9 = a4
ax:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(cQ)
	ba = a9 + -1
	if ba != 0 {
		af = af + 1
		ag = ag + 2
		a9 = ba
		goto ax
	}
c:
	if bl != 195 {
		goto ay
	}
	aB = 67
	if e == 0 {
		w = aB
		t = d
		goto b
	}
	bc = e & 3
	cR = 0
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(e) < 4 {
		al = cR
		goto az
	}
	ah = 0
	ai = f + c<<1
aA:
	G = ai + d
	aj = 4
	H = bd + h + ah
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(H+aj))))
	*(*uint16)(unsafe.Add(a, uint32(G+aj))) = uint16(cS)
	be = 6
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(H+5))))
	*(*uint16)(unsafe.Add(a, uint32(G+be))) = uint16(cT)
	bf = 8
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(H+be))))
	*(*uint16)(unsafe.Add(a, uint32(G+bf))) = uint16(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(H+7))))
	*(*uint16)(unsafe.Add(a, uint32(G+10))) = uint16(cV)
	ak = ah + aj
	if e&-4 != ak {
		ah = ak
		ai = ai + bf
		goto aA
	}
	if bc == 0 {
		w = aB
		t = d
		goto b
	}
	al = ak
az:
	bg = 1
	bh = 4
	am = d + al<<(uint(bg)%32) + c<<(uint(bg)%32) + f + bh
	an = al + h + bd + bh
	bi = bc
aB:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(cW)
	bj = bi + -1
	if bj != 0 {
		am = am + 2
		an = an + 1
		bi = bj
		goto aB
	}
	w = aB
	t = d
	goto b
I:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aS+11)>>3))+uint32(_consts[71]))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[5]))))
	Y = aX * 12
	B = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	cy = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	if uint32(cy) <= uint32(B) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6]))) = B + aY
	cz = *(*int32)(unsafe.Add(a, _consts[8]))
	cA = 67
	*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(B)>>4)))) = uint8(cA)
	d = B
	goto h
aD:
	d = aW
	goto h
aE:
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cv
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	dg = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(dg) >> 20)
	cw = *(*int32)(unsafe.Add(a, _consts[107]))
	cx = Fn1957(m, cw, 33561946, k)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = k + 32
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6]))) = A + aV
	ct = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(A)>>4)))) = uint8(aU)
	aW = A
	goto r
J:
	cp = 0
	dc = *(*int64)(unsafe.Add(a, _consts[108]))
	dd = *(*int64)(unsafe.Add(a, _consts[109]))
	bE = dc + dd
	av = int64(*(*uint32)(unsafe.Add(a, _consts[110])))
	de = *(*int64)(unsafe.Add(a, _consts[111]))
	if de < 51 {
		ax = av
		goto aG
	}
	df = *(*int64)(unsafe.Add(a, _consts[112]))
	bF = df << 1
	bG = 134217728
	if bF < bG {
		goto aH
	}
	aw = bG
aI:
	if av < aw {
		goto aJ
	}
	bH = av
aK:
	ax = bH
aG:
	bI = 134217728
	bJ = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	if uint64(bJ) < uint64(bI) {
		goto aL
	}
	K = 0
aM:
	bK = 1048576
	if uint64(bK) < uint64(K) {
		goto aN
	}
	bL = bK
aO:
	if uint64(K) < uint64(ax) {
		goto aP
	}
	bM = ax
aQ:
	if bE < bM {
		goto aR
	}
	*(*int64)(unsafe.Add(a, _consts[108])) = 0
	Fn2006(m, bE)
	a = m.M
aR:
	if uint32(r) < 8193 {
		goto aS
	}
	cq = Fn2007(m, r, aU)
	a = m.M
	aW = cq
	goto r
aH:
	aw = bF
	goto aI
aJ:
	bH = aw
	goto aK
aL:
	K = int64(uint64(bI-bJ) >> 2)
	goto aM
aN:
	bL = K
	goto aO
aP:
	bM = bL
	goto aQ
aS:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[71]))))
	cr = Fn2005(m, W)
	a = m.M
	if cr == 0 {
		goto aE
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[5]))))
	X = W * 12
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	if uint32(cs) <= uint32(A) {
		r = aV
		goto n
	}
	goto aF
aC:
	aZ = 67
	cB = m.G0
	l = cB - 32
	m.G0 = l
	s = aY
s:
	cC = *(*int32)(unsafe.Add(a, _consts[51]))
	if cC != 0 {
		goto aT
	}
	Fn1987(m)
	a = m.M
	goto s
aU:
	d = a1
	goto h
aV:
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cJ
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	dl = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(dl) >> 20)
	cK = *(*int32)(unsafe.Add(a, _consts[107]))
	cL = Fn1957(m, cK, 33561946, l)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = l + 32
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6]))) = C + a0
	cH = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(C)>>4)))) = uint8(aZ)
	a1 = C
	goto t
aT:
	cD = 0
	dh = *(*int64)(unsafe.Add(a, _consts[108]))
	di = *(*int64)(unsafe.Add(a, _consts[109]))
	bN = dh + di
	ay = int64(*(*uint32)(unsafe.Add(a, _consts[110])))
	dj = *(*int64)(unsafe.Add(a, _consts[111]))
	if dj < 51 {
		aA = ay
		goto aX
	}
	dk = *(*int64)(unsafe.Add(a, _consts[112]))
	bO = dk << 1
	bP = 134217728
	if bO < bP {
		goto aY
	}
	az = bP
aZ:
	if ay < az {
		goto a0
	}
	bQ = ay
a1:
	aA = bQ
aX:
	bR = 134217728
	bS = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	if uint64(bS) < uint64(bR) {
		goto a2
	}
	L = 0
a3:
	bT = 1048576
	if uint64(bT) < uint64(L) {
		goto a4
	}
	bU = bT
a5:
	if uint64(L) < uint64(aA) {
		goto a6
	}
	bV = aA
a7:
	if bN < bV {
		goto a8
	}
	*(*int64)(unsafe.Add(a, _consts[108])) = 0
	Fn2006(m, bN)
	a = m.M
a8:
	if uint32(s) < 8193 {
		goto a9
	}
	cE = Fn2007(m, s, aZ)
	a = m.M
	a1 = cE
	goto t
aY:
	az = bO
	goto aZ
a0:
	bQ = az
	goto a1
a2:
	L = int64(uint64(bR-bS) >> 2)
	goto a3
a4:
	bU = L
	goto a5
a6:
	bV = bU
	goto a7
a9:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[71]))))
	cF = Fn2005(m, Z)
	a = m.M
	if cF == 0 {
		goto aV
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[5]))))
	aa = Z * 12
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	if uint32(cG) <= uint32(C) {
		s = a0
		goto s
	}
	goto aW
au:
	bb = c << 1
	if bb == 0 {
		goto c
	}
	base.MemoryCopy(m, a3, f+g+4, bb)
	goto c
ay:
	bk = e << 1
	if bk == 0 {
		goto ba
	}
	cX = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, a3+c<<1, cX+h+4, bk)
ba:
	w = 67
	t = d
	goto b
}

package p213

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p212"
	"unsafe"
)

func Fn929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aJ, b, aK, aL, c, D, i, aM, E, q, aN, F, h, aO, G, aP int32
	var aQ, aR, aS, aT, H, j, aU, k, r, aV, I, J, K, aW, aX, aY int32
	var aZ, L, l, a0, n, s, a1, N, O, P, a2, a3, a4, a5, a6, a7 int32
	var a8, Q, a9, t, u, R, v, w, S, d, T, ba, bb, U, bc, bd int32
	var be, bf, V, bg, bh, bi, o, bj, p, x, bk, W, X, Y, bl, Z int32
	var bm, bn int32
	var e, y, aa, ab, bo, bp, bq, br, ac, bs, bt, bu, bv, ad, ae, af int64
	var ag, ah, bw, bx, ai, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, aj, ak, bP, bQ, z, bR, bS, bT, bU, bV int64
	var bW, al, am, bX, bY, A, bZ, b0, b1, b2, b3, b4, b5, an, ao, ap int64
	var aq, ar, b6, b7, as, at, b8, f, b9, ca, cb, cc, g, au, av, cd int64
	var ce, cf, cg, ch, aw, ax, ci, ay, cj, az, aA, ck, cl, cm, cn, co int64
	var cp, B, cq, cr, cs, ct, cu, cv, cw, aB int64
	var aC, cx, cy, cz, cA, cB, cC, cD, C, aD, cE, cF, aE, aF, aG, cG float64
	var cH, aH, aI, cI float64
	aJ = m.G0
	b = aJ - 2896
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aK-(b+832)) < 131073 {
		goto k
	}
	Fn8678(m, b+832)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
k:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	y = 37
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(l1)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	aC = base.F64_convert_i32_u(D)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	i = c + D
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(i)+256)))
	cx = *(*float64)(unsafe.Add(a, uint32(i)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aC
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[2]))))
	cy = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aa
	bo = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	br = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bp
	Fn9876(m, b+736, b+576, b+560, b+544, b+528)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if ac == 0 {
		goto l
	}
	if ac != 7 {
		goto p
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(cz) == 0 {
		goto l
	}
p:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bt
	E = 0
	q = Fn10106(m, E, 2)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bv
	Fn10109(m, q, E, b+512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+q))) = 1
	ad = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(q)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = af
	ag = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ag
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ae
	bw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bw
	Fn8869(m, b+2880, b+496, b+480, b+464)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	F = 2
	Fn9120(m, b+688, F)
	a = m.M
	cB = *(*float64)(unsafe.Add(a, uint32(b)+688))
	h = c + base.I32_trunc_sat_f64_u(cB)
	aO = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bx)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = cA
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693790881000456192
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	if G != 0 {
		goto q
	}
	aP = Fn10115(m, 889016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aP)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	by = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bA
	Fn9394(m, b+2880, b+448, 2602968, b+432)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
r:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bD
	Fn9901(m, b+2880, b+416, b+400, b+384)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bI
	Fn10157(m, b+816, b+368, 139696, 6063576)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bK
	aT = Fn10129(m, b+352, 98552, 18)
	a = m.M
	if aT == 0 {
		goto b
	}
	H = 0
	cC = *(*float64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bL == 7 {
		goto s
	}
	j = H
t:
	if j == 0 {
		k = H
		goto u
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aU
u:
	if k == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[5])))
	if int32(uint32(r)>>16) != k {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	I = c + aV
	J = r & 65535
	K = J << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bM
	cD = *(*float64)(unsafe.Add(a, uint32(I+K+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = cD
v:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	Fn10157(m, b+784, b+320, 482320, 6063720)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bQ
	Fn10157(m, b+2880, b+304, 631424, 6063792)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	z = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = C
	if 1 < uint64(z+-1) {
		goto w
	}
	aD = float64(0)
	if base.F64_gt(C, aD)|base.F64_lt(C, aD) != 1 {
		goto c
	}
d:
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b3
	Fn10157(m, b+800, b+208, 597000, 6064080)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	Fn10157(m, b+2880, b+192, 596928, 6064152)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	Fn10157(m, b+2880, b+176, 263232, 6064224)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aq
	aG = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aG
	Q = 0
	ar = aq & 4294967295
	if ar == 72 {
		t = Q
		goto x
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b7
	Fn9115(m, b+2880, b+160)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	Fn10116(m, b+144)
	a = m.M
	cG = *(*float64)(unsafe.Add(a, uint32(b)+752))
	t = base.I32_trunc_sat_f64_u(cG)
x:
	u = c + t
	R = base.I32_trunc_sat_f64_u(aG)
	v = c + R
	cH = *(*float64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b8 == 7 {
		goto y
	}
	w = 0
z:
	S = c + w
	d = Q
A:
	if ar != 72 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if T <= d {
		goto e
	}
	if uint32(T) <= uint32(d) {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(ba) <= uint32(d) {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+bb+d<<3)))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = f
g:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ci
	if base.I32_wrap_i64(ax) != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(R)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	cj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	Fn9424(m, b+704, b+80, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
D:
	o = d + 1
h:
	az = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = az
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cl
	if w != 0 {
		goto E
	}
	p = 0
F:
	if p == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+6064296+p<<2&28)))
	if int32(uint32(x)>>16) != p {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)+12))
	W = c + bk
	X = x & 65535
	Y = X << 3
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	Z = W + Y + x&65528 + 8
	B = cm
G:
	cI = *(*float64)(unsafe.Add(a, uint32(Z)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	cq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	Fn9876(m, b+2880, b+48, b+32, b+16, b)
	a = m.M
	bm = m.ExcPending
	if bm == 0 {
		d = o
		goto A
	}
a:
	return
b:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	m.G0 = b + 2896
	return
l:
	Fn10017(m, 42, 97192)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(G)
	goto r
s:
	j = base.I32_trunc_sat_f64_u(cC)
	goto t
m:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bO
	Fn9162(m, b+2880, b+336, 316048, 6063648)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto v
c:
	L = 0
	cE = *(*float64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bT == 7 {
		goto H
	}
	l = L
I:
	if l == 0 {
		n = L
		goto J
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a0
J:
	if n == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[6])))
	if int32(uint32(s)>>16) != n {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + a1
	O = s & 65535
	P = O << 3
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bU
	cF = *(*float64)(unsafe.Add(a, uint32(N+P+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = cF
K:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	Fn10157(m, b+752, b+256, 482320, 6063936)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bY
	Fn10157(m, b+2880, b+240, 865664, 6064008)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = A
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bZ
	if 1 < uint64(A+-1) {
		goto L
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto d
	}
	goto b
w:
	if z == 0 {
		goto c
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bS
	aZ = Fn10003(m, b+288)
	a = m.M
	if aZ != 0 {
		goto d
	}
	goto c
H:
	l = base.I32_trunc_sat_f64_u(cE)
	goto I
o:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bW
	Fn9162(m, b+2880, b+272, 316048, 6063864)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto K
L:
	if A == 0 {
		goto b
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b1
	a5 = Fn10003(m, b+224)
	a = m.M
	if a5 == 0 {
		goto b
	}
	goto d
y:
	w = base.I32_trunc_sat_f64_u(cH)
	goto z
f:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aw
	goto g
e:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if cf != 0 {
		goto M
	}
	if t == 0 {
		goto b
	}
M:
	Fn10117(m)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	Fn9116(m, b+2880, b+96)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
B:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	Fn9207(m, b+2880, b+128)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cc
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(bd) < 3 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(be) <= 2 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+bf)+16))
	if g == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(g) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(av+-1) {
		goto O
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) != 1 {
		o = d
		goto h
	}
	goto e
C:
	if f&4398046511104 != 0 {
		U = b + 2880
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
i:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = au
	goto j
N:
	if g&4398046511104 != 0 {
		V = b + 592
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto j
O:
	if av == 0 {
		o = d
		goto h
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	bg = Fn10003(m, b+112)
	a = m.M
	if bg == 0 {
		o = d
		goto h
	}
	goto e
E:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(S)+6)))
	p = bj
	goto F
n:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	Fn9162(m, b+2880, b+64, 653768, 6064296)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	Z = b + 2880
	B = cp
	goto G
}
func Fn1406(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, al, am, an, ao, j, ap, aq, s, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, t int64
	var aM, aN, aO, aP, aQ, u, v, aR, aS, w, x, aT, aU, aV, aW, aX int64
	var aY, y, aZ, a0, a1, a2, a3, a4, a5, z, a6, A, B, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, C, bj, bk, bl, bm, bn, D int64
	var E, bo, bp, bq, br, bs, bt, F, bu, bv, bw, bx, by, bz, bA, G int64
	var d, H, I, bB, bC, bD, bE, k, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, J, K, l, L, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, N int64
	var b0, b, O, b1, b2, b3, P, b4, g, b5, b6, h, n, Q, R, b7 int32
	var b8, b9, ca, cb, S, T, cc, cd, ce, cf, cg, ch, ci, U, V, cj int32
	var ck, cl, cm, cn, o, W, co, X, Y, Z, cp, p, cq, cr, q, cs int32
	var aa, r, ct, cu, cv, ab, cw, i, cx, ac, cy, cz, f, cA, ad, cB int32
	var ae, af, cC, cD int32
	var cE, cF, ag, ah, cG, cH, cI, cJ, cK, cL, ai, aj, ak float64
	_ = b6
	c = 0
	b0 = m.G0
	b = b0 - 896
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	O = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if O != 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= b2 {
		goto n
	}
	j = -2251799813685248
o:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	n = h + b1
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(Q)
	R = h + Q
	s = int64(*(*uint8)(unsafe.Add(a, uint32(R)+48)))
	cE = *(*float64)(unsafe.Add(a, uint32(R)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	ar = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ar
	Fn10157(m, b+800, b+512, 513296, 4403400)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	Fn10157(m, b+784, b+496, 97528, 4403472)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ax
	Fn10157(m, b+752, b+480, 513416, 4403544)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aB
	Fn10157(m, b+720, b+464, 482192, 4403616)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	Fn9933(m, b+848, b+448, b+432, b+416, b+400, b+384)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(S)
	T = h + S
	t = int64(*(*uint8)(unsafe.Add(a, uint32(T)+48)))
	cF = *(*float64)(unsafe.Add(a, uint32(T)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	aM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	Fn10157(m, b+880, b+368, 128032, 4403688)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	Fn10157(m, b+880, b+352, 45288, 4403760)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = u
	aR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	Fn10157(m, b+880, b+336, 511240, 4403832)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = x
	aT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	Fn9876(m, b+704, b+320, b+304, b+288, b+272)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(y+-1) {
		goto p
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto g
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(U)
	V = h + U
	C = int64(*(*uint8)(unsafe.Add(a, uint32(V)+48)))
	cJ = *(*float64)(unsafe.Add(a, uint32(V)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	bj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	Fn10157(m, b+880, b+160, 513312, 4403904)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	Fn10157(m, b+880, b+144, 439728, 4403976)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = E
	bo = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	Fn9870(m, b+640, b+128, b+112, b+96)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	Fn9115(m, b+768, b+80)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = F
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cn != 1 {
		q = 0
		goto q
	}
r:
	o = l1 + 64
s:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = W
	co = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if co == W {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if bu == 38 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
v:
	p = o
w:
	bv = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bw
	cq = *(*int32)(unsafe.Add(a, _consts[7]))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cr == 1 {
		goto s
	}
	q = cq
q:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	Fn9150(m, b+736, b+64, b+48, q)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	cL = *(*float64)(unsafe.Add(a, uint32(b)+768))
	r = aa + base.I32_trunc_sat_f64_u(cL)
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ct) < 3 {
		goto x
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 2 < uint32(cu) {
		goto y
	}
x:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = G
b:
	I = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(I+-1) {
		goto z
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto h
	}
i:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = bT
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	bU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = bX
	f = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if f == 0 {
		goto d
	}
	cA = 0
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	if ad == cA {
		goto d
	}
	if uint32(f) < uint32(ad) {
		goto A
	}
	cB = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = int32(uint32(f) >> 5)
	af = cB + ae&134217472 + ae&224
	bY = *(*int64)(unsafe.Add(a, uint32(af)))
	bZ = *(*int64)(unsafe.Add(a, uint32(af)+16))
	if bY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(bZ^-1) == 0 {
		goto d
	}
A:
	cC = *(*int32)(unsafe.Add(a, _consts[10]))
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(f)>>9)))) = uint8(cD)
d:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
j:
	m.G0 = b + 896
	return
m:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ao
	if O == 1 {
		goto r
	}
	b4 = m.G0
	g = b4 - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(g))) = 33554836
	b5 = *(*int32)(unsafe.Add(a, _consts[11]))
	b6 = Fn9991(m, b5, 33554854, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	e = *(*int64)(unsafe.Add(a, uint32(l1+b3)+168))
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
		goto f
	}
	if e&4398046511104 == 0 {
		j = e
		goto o
	}
	P = b + 880
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	goto f
a:
	return
g:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if a1&4294967167 != 67 {
		goto B
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a3
C:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 0
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a6
	cG = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4676634170280116224
	Fn10143(m, b+832, 3, b+656)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+840))
	B = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if B&4294967167 != 67 {
		goto D
	}
	if A&4294967167 != 67 {
		goto e
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	Fn10122(m, b+816, b+192, b+176)
	a = m.M
k:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bi
	goto c
p:
	if y == 0 {
		goto c
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	cg = Fn10003(m, b+256)
	a = m.M
	if cg == 0 {
		goto c
	}
	goto g
B:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	Fn9072(m, b+880, b+240)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto C
e:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = be
	Fn9559(m, b+880, b+224, b+208)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bg
	goto k
D:
	if B != 1 {
		goto e
	}
	if A != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	cH = *(*float64)(unsafe.Add(a, uint32(b)+848))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_add(cH, cI)
	goto k
t:
	cp = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = cp
	goto v
u:
	cK = *(*float64)(unsafe.Add(a, uint32(o)))
	X = base.I32_trunc_sat_f64_u(cK)
	if X != 0 {
		goto E
	}
	Y = 2
F:
	*(*int32)(unsafe.Add(a, _consts[7])) = Y
	if X != 0 {
		goto G
	}
	Z = l1 + 48
H:
	p = Z
	goto w
E:
	Y = 1
	goto F
G:
	Z = o
	goto H
y:
	cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = *(*int64)(unsafe.Add(a, uint32(aa+cv)+16))
	if d == 0 {
		H = 0
		*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = H
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		ab = b + 624
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
h:
	if q != 2 {
		goto I
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	goto j
z:
	if I == 0 {
		goto i
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	cw = Fn10003(m, b+32)
	a = m.M
	if cw == 0 {
		goto i
	}
	goto h
I:
	ak = *(*float64)(unsafe.Add(a, uint32(b)+848))
	k = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if k&-129 != 67 {
		goto J
	}
	i = -32
K:
	cx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	if cx != base.I32_trunc_sat_f64_u(ak) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))) = 0
L:
	ac = i + 4
	if ac != 0 {
		i = ac
		goto K
	}
J:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = k
	if k&4294967167 != 67 {
		goto M
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bG
N:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bL&4294967167 != 67 {
		goto O
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bN
l:
	J = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = K
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = L
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	Fn10143(m, l0, 5, b+528)
	a = m.M
	goto j
M:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	Fn9072(m, b+608, b+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto N
O:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	Fn9072(m, b+880, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn1898(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aU, b, aV, aW, E, c, d, f, aX, g, v, aY, F, G, H, aZ int32
	var a0, I, h, a1, i, w, a2, J, K, L, a3, a4, N, j, a5, k int32
	var x, a6, O, P, Q, a7, a8, a9, ba, bb, bc, R, S, l, bd, n int32
	var y, be, T, U, V, bf, bg, bh, bi, bj, o, p, W, bk, bl, bm int32
	var bn, bo, X, q, bp, r, z, bq, Y, Z, aa, br, ab, bs, bt, bu int32
	var ac, s, bv, t, A, bw, ad, ae, af, bx, by, bz int32
	var e, ag, bA, bB, bC, B, C, ah, ai, bD, bE, aj, bF, bG, bH, ak int64
	var al, bI, bJ, am, bK, bL, bM, an, bN, ao, ap, bO, bP, bQ, bR, aq int64
	var ar, as, bS, at, bT, bU, au, bV, u, av, bW, bX, bY, aw, ax, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ay, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, az, aA, aB, cm, aC, cn, co, aD, cp int64
	var cq, cr, cs, D, aE, aF, ct, cu, cv, aG, cw, cx, cy, aH, cz, cA int64
	var cB, cC, cD, aI int64
	var aJ, cE, aK, cF, aL, cG, cH, aM, aN, cI, aO, aP, cJ, cK, aQ, aR float64
	var aS, cL, aT, cM float64
	aU = m.G0
	b = aU - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV-(b+896)) < 131073 {
		goto d
	}
	Fn8678(m, b+896)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
d:
	e = 0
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
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	aJ = *(*float64)(unsafe.Add(a, uint32(d)+24))
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aJ
	if ag == 7 {
		goto n
	}
	f = E
o:
	if f == 0 {
		g = E
		goto p
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aX
p:
	if g == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[14])))
	if int32(uint32(v)>>16) != g {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	F = c + aY
	G = v & 65535
	H = G << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bA
	cE = *(*float64)(unsafe.Add(a, uint32(F+H+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cE
q:
	B = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	ah = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ah
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	bD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	Fn9870(m, b+720, b+560, b+544, b+528)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aj
	aK = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aK
	I = 0
	if aj == 7 {
		goto r
	}
	h = I
s:
	if h == 0 {
		i = I
		goto t
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = a1
t:
	if i == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[15])))
	if int32(uint32(w)>>16) != i {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	J = c + a2
	K = w & 65535
	L = K << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bF
	cF = *(*float64)(unsafe.Add(a, uint32(J+L+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cF
u:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	Fn10157(m, b+848, b+496, 263416, 3143256)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bJ
	am = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = am
	aL = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aL
	N = 0
	if am == 7 {
		goto v
	}
	j = N
w:
	if j == 0 {
		k = N
		goto x
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a5
x:
	if k == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[16])))
	if int32(uint32(x)>>16) != k {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	O = c + a6
	P = x & 65535
	Q = P << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bK
	cG = *(*float64)(unsafe.Add(a, uint32(O+Q+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cG
y:
	an = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = an
	bN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bN
	if base.I32_wrap_i64(an) == 0 {
		goto z
	}
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ao
	ap = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	bO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	Fn9166(m, b+720, b+464, 263416, b+448, 3143400, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bR
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
b:
	cH = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cH
	aq = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ar
	as = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	bS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bS
	Fn9906(m, b+672, b+432, b+416)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(at+-1) {
		goto A
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) != 1 {
		goto c
	}
B:
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aG
	aT = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aT
	ac = 0
	if aG == 7 {
		goto C
	}
	s = ac
D:
	if s == 0 {
		t = ac
		goto E
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bv
E:
	if t == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[18])))
	if int32(uint32(A)>>16) != t {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ad = c + bw
	ae = A & 65535
	af = ae << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cw
	cM = *(*float64)(unsafe.Add(a, uint32(ad+af+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cM
F:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aH
	cz = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cz
	if base.I32_wrap_i64(aH) == 0 {
		goto G
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cD
	Fn9166(m, b+720, b+368, 263416, b+352, 3143832, 1)
	a = m.M
	by = m.ExcPending
	if by == 0 {
		aI = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
		*(*int64)(unsafe.Add(a, uint32(l0))) = aI
		m.G0 = b + 2944
		return
	}
a:
	return
n:
	f = base.I32_trunc_sat_f64_u(aJ)
	goto o
e:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	Fn9162(m, b+720, b+576, 268080, 3143112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto q
r:
	h = base.I32_trunc_sat_f64_u(aK)
	goto s
f:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bH
	Fn9162(m, b+720, b+512, 245536, 3143184)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto u
v:
	j = base.I32_trunc_sat_f64_u(aL)
	goto w
g:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bM
	Fn9162(m, b+720, b+480, 245536, 3143328)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto y
i:
	Fn10017(m, 42, 97192)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cI = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	bV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bV
	Fn10157(m, b+720, b+336, 135176, 3143472)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = u
	aO = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aO
	if u == 0 {
		goto i
	}
	R = base.I32_trunc_sat_f64_u(aO)
	if u != 7 {
		goto H
	}
	if R == 0 {
		goto i
	}
H:
	av = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = av
	aP = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aP
	S = 0
	if av == 7 {
		goto I
	}
	l = S
J:
	if l == 0 {
		n = S
		goto K
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bd
K:
	if n == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+3143544+n<<2&28)))
	if int32(uint32(y)>>16) != n {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	T = c + be
	U = y & 65535
	V = U << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bW
	cJ = *(*float64)(unsafe.Add(a, uint32(T+V+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cJ
L:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b0
	Fn9881(m, b+768, b+304, b+288)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if base.I32_wrap_i64(u) != 72 {
		goto M
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	if bh == 0 {
		goto N
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b2
	Fn10157(m, b+752, b+208, 111680, 3143616)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b8
	Fn9870(m, b+720, b+192, b+176, b+160)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
k:
	az = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	cK = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cK
	aA = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	cm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
	Fn9906(m, b+624, b+96, b+80)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(aC+-1) {
		goto O
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto b
	}
l:
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aD
	aS = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aS
	X = 0
	if aD == 7 {
		goto P
	}
	q = X
Q:
	if q == 0 {
		r = X
		goto R
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bp
R:
	if r == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+3143688+r<<2&28)))
	if int32(uint32(z)>>16) != r {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	Y = c + bq
	Z = z & 65535
	aa = Z << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	ab = Y + aa + z&65528 + 8
	D = cp
S:
	cL = *(*float64)(unsafe.Add(a, uint32(ab)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	aE = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	ct = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	cv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	Fn9870(m, b+720, b+32, b+16, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
A:
	if at == 0 {
		goto c
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bU
	bb = Fn10003(m, b+400)
	a = m.M
	if bb != 0 {
		goto B
	}
	goto c
I:
	l = base.I32_trunc_sat_f64_u(aP)
	goto J
j:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bY
	Fn9162(m, b+720, b+320, 277048, 3143544)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto L
M:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cf
	Fn10157(m, b+736, b+272, 111680, 6201096)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cl
	Fn9870(m, b+720, b+256, b+240, b+224)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto k
N:
	o = Fn10049(m, a9, 72)
	a = m.M
	p = c + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	W = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ca
	Fn10109(m, o, W, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(o)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	cb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cd
	Fn9301(m, b+720, b+128, b+112)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto k
O:
	if aC == 0 {
		goto l
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	bo = Fn10003(m, b+64)
	a = m.M
	if bo != 0 {
		goto b
	}
	goto l
P:
	q = base.I32_trunc_sat_f64_u(aS)
	goto Q
m:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	Fn9162(m, b+720, b+48, 268080, 3143688)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+728))
	ab = b + 720
	D = cs
	goto S
C:
	s = base.I32_trunc_sat_f64_u(aT)
	goto D
h:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cy
	Fn9162(m, b+720, b+384, 245536, 3143760)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto F
G:
	Fn10017(m, 42, 96824)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a2, b, a3, a4, a5, a6, O, c, d, a7, q, z, a8, P, Q, R int32
	var S, a9, ba, bb, r, A, bc, T, U, V, W, bd, be, bf, s, B int32
	var bg, X, Y, Z, aa, bh, bi, bj, t, C, bk, ab, ac, ad, ae, bl int32
	var bm, bn, u, D, bo, af, ag, ah, ai, bp, bq, br, v, E, bs, aj int32
	var ak, al, am, bt, an, n, bu, w, F, bv, ao, ap, aq, ar, bw, as int32
	var o, bx, x, G, by, at, au, av, aw, bz, ax, p, bA, y, H, bB int32
	var ay, az, aA, aB, bC, bD, bE int32
	var aC, aD, bF, bG, aE, aF, g, aG, e, aH, bH, bI, bJ, bK, aI, aJ int64
	var h, aK, I, bL, bM, bN, bO, bP, aL, aM, i, aN, J, bQ, bR, bS int64
	var bT, bU, aO, aP, j, aQ, K, bV, bW, bX, bY, bZ, aR, aS, k, aT int64
	var L, b0, b1, b2, b3, b4, aU, aV, l, aW, N, b5, b6, b7, b8, b9 int64
	var ca, aX, cb, cc, cd, ce, cf, aY, cg, ch, ci, cj, ck, aZ, cl, cm int64
	var cn, co, cp, cq int64
	var a0, a1, f, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC float64
	a2 = m.G0
	b = a2 - 2976
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a3-(b+896)) < 131073 {
		goto c
	}
	Fn8678(m, b+896)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
c:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aD+-1) {
		goto w
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 887624)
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
d:
	aE = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aE
	aF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aF
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	aG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	Fn9121(m, b+880, b+560, b+544, b+528)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if base.I32_wrap_i64(e) == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	O = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if e == 7 {
		goto y
	}
	d = O
z:
	if d == 0 {
		q = O
		goto A
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	q = a7
A:
	if q == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[19])))
	if int32(uint32(z)>>16) != q {
		goto f
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	a8 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	P = c + a8
	Q = z & 65535
	R = 3
	S = Q << (uint(R) % 32)
	cr = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(P+S+z&65528)+8)) = cr
	*(*uint8)(unsafe.Add(a, uint32(P+Q+S&524224))) = uint8(aH)
	if uint32(base.I32_wrap_i64(aH)) < uint32(R) {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	aI = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aI
	aJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aJ
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	aK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	Fn9121(m, b+2960, b+480, b+464, b+448)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = I
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	if d != 0 {
		goto B
	}
	r = 0
C:
	if r == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[20])))
	if int32(uint32(A)>>16) != r {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	T = c + bc
	U = A & 65535
	V = 3
	W = U << (uint(V) % 32)
	cs = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(T+W+A&65528)+8)) = cs
	*(*uint8)(unsafe.Add(a, uint32(T+U+W&524224))) = uint8(I)
	if uint32(base.I32_wrap_i64(I)) < uint32(V) {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	aL = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aL
	aM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aM
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	aN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	Fn9121(m, b+2960, b+400, b+384, b+368)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	if d != 0 {
		goto D
	}
	s = 0
E:
	if s == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[21])))
	if int32(uint32(B)>>16) != s {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	X = c + bg
	Y = B & 65535
	Z = 3
	aa = Y << (uint(Z) % 32)
	ct = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(X+aa+B&65528)+8)) = ct
	*(*uint8)(unsafe.Add(a, uint32(X+Y+aa&524224))) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < uint32(Z) {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	aO = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aO
	aP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aP
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	aQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	Fn9121(m, b+2960, b+320, b+304, b+288)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = K
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	if d != 0 {
		goto F
	}
	t = 0
G:
	if t == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[22])))
	if int32(uint32(C)>>16) != t {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ab = c + bk
	ac = C & 65535
	ad = 3
	ae = ac << (uint(ad) % 32)
	cu = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(ab+ae+C&65528)+8)) = cu
	*(*uint8)(unsafe.Add(a, uint32(ab+ac+ae&524224))) = uint8(K)
	if uint32(base.I32_wrap_i64(K)) < uint32(ad) {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	aR = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aR
	aS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aS
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	aT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	Fn9121(m, b+2960, b+240, b+224, b+208)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	if d != 0 {
		goto H
	}
	u = 0
I:
	if u == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[23])))
	if int32(uint32(D)>>16) != u {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	af = c + bo
	ag = D & 65535
	ah = 3
	ai = ag << (uint(ah) % 32)
	cv = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(af+ai+D&65528)+8)) = cv
	*(*uint8)(unsafe.Add(a, uint32(af+ag+ai&524224))) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < uint32(ah) {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	aU = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aU
	aV = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aV
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = l
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	Fn9121(m, b+2960, b+160, b+144, b+128)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f
	if d != 0 {
		goto J
	}
	v = 0
K:
	if v == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[24])))
	if int32(uint32(E)>>16) != v {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aj = c + bs
	ak = E & 65535
	al = 3
	am = ak << (uint(al) % 32)
	cw = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(aj+am+E&65528)+8)) = cw
	*(*uint8)(unsafe.Add(a, uint32(aj+ak+am&524224))) = uint8(N)
	if uint32(base.I32_wrap_i64(N)) < uint32(al) {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	an = 0
	cx = *(*float64)(unsafe.Add(a, uint32(l2)))
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ca == 7 {
		goto L
	}
	n = an
M:
	if n == 0 {
		w = an
		goto N
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	w = bu
N:
	if w == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[25])))
	if int32(uint32(F)>>16) != w {
		goto r
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ao = c + bv
	ap = F & 65535
	aq = 3
	ar = ap << (uint(aq) % 32)
	cy = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(ao+ar+F&65528)+8)) = cy
	*(*uint8)(unsafe.Add(a, uint32(ao+ap+ar&524224))) = uint8(aX)
	if uint32(base.I32_wrap_i64(aX)) < uint32(aq) {
		goto s
	}
	Fn10056(m, n)
	a = m.M
s:
	as = 0
	cz = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto O
	}
	o = as
P:
	if o == 0 {
		x = as
		goto Q
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	x = bx
Q:
	if x == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[26])))
	if int32(uint32(G)>>16) != x {
		goto t
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	at = c + by
	au = G & 65535
	av = 3
	aw = au << (uint(av) % 32)
	cA = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(at+aw+G&65528)+8)) = cA
	*(*uint8)(unsafe.Add(a, uint32(at+au+aw&524224))) = uint8(aY)
	if uint32(base.I32_wrap_i64(aY)) < uint32(av) {
		goto u
	}
	Fn10056(m, o)
	a = m.M
u:
	ax = 0
	cB = *(*float64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ck == 7 {
		goto R
	}
	p = ax
S:
	if p == 0 {
		y = ax
		goto T
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	y = bA
T:
	if y == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[27])))
	if int32(uint32(H)>>16) != y {
		goto v
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ay = c + bB
	az = H & 65535
	aA = 3
	aB = az << (uint(aA) % 32)
	cC = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(ay+aB+H&65528)+8)) = cC
	*(*uint8)(unsafe.Add(a, uint32(ay+az+aB&524224))) = uint8(aZ)
	if uint32(base.I32_wrap_i64(aZ)) < uint32(aA) {
		goto b
	}
	Fn10056(m, p)
	a = m.M
b:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
	m.G0 = b + 2976
	return
w:
	if aD == 0 {
		goto e
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bG
	a5 = Fn10003(m, b+576)
	a = m.M
	if a5 == 0 {
		goto e
	}
	goto d
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	d = base.I32_trunc_sat_f64_u(f)
	goto z
f:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bK
	Fn9166(m, b+2960, b+512, 887576, b+496, 6052200, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto g
B:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	r = bb
	goto C
h:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bP
	Fn9166(m, b+2960, b+432, 646016, b+416, 6052272, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto i
D:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	s = bf
	goto E
j:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bU
	Fn9166(m, b+2960, b+352, 653952, b+336, 6052344, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto k
F:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	t = bj
	goto G
l:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bZ
	Fn9166(m, b+2960, b+272, 887600, b+256, 6052416, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto m
H:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	u = bn
	goto I
n:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	Fn9166(m, b+2960, b+192, 659832, b+176, 6052488, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto o
J:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	v = br
	goto K
p:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b9
	Fn9166(m, b+2960, b+112, 655136, b+96, 6052560, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto q
L:
	n = base.I32_trunc_sat_f64_u(cx)
	goto M
r:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	Fn9166(m, b+2960, b+80, 660120, b+64, 6052632, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto s
O:
	o = base.I32_trunc_sat_f64_u(cz)
	goto P
t:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cj
	Fn9166(m, b+2960, b+48, 667232, b+32, 6052704, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto u
R:
	p = base.I32_trunc_sat_f64_u(cB)
	goto S
v:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	Fn9166(m, b+2960, b+16, 649584, b, 6052776, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, az, aA, aB, y, q, h, z, aC, aD, i, aE, A, r, j int64
	var aF, B, s, k, aG, C, t, u, Q, aH, aI, aJ, D, R, S, aK int64
	var aL, aM, aN, aO, aP, v, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var T, a0, a1, U, V, W, X, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, w, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, Y, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, Z, e, aa, ab, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, ac int64
	var bV, b, ad, bW, E, bX, ae, bY, bZ, x, b0, b1, l, b2, af, b3 int32
	var n, b4, ag, b5, o, b6, ah, b7, F, b8, ai, G, f, d, b9, aj int32
	var ca, cb, ak, cc, cd, ce, al, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, H, am, cs, an, ao, ap, ct, I, cu, cv, J, cw int32
	var aq, K, cx, cy, cz, ar, cA, cB, p, cC, as, cD, at, au, cE, cF int32
	var cG, L, cH, N, cI, O, cJ, P, cK, cL, av, aw, cM, cN, ax, ay float64
	_ = b1
	c = 0
	bV = m.G0
	b = bV - 768
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ad != 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= E {
		goto x
	}
	y = -2251799813685248
y:
	l = E
	L = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	q = int64(uint64(y)>>43) & 255
e:
	if l < 2 {
		z = -2251799813685248
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	h = *(*int64)(unsafe.Add(a, uint32(l1+b2)+176))
	if 18444492273895866367 < uint64(h) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
	n = l
g:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aD
	if n < 3 {
		A = -2251799813685248
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	i = *(*int64)(unsafe.Add(a, uint32(l1+b4)+184))
	if 18444492273895866367 < uint64(i) {
		goto A
	}
	o = n
	N = base.F64_reinterpret_i64(i)
	r = 1
i:
	if o < 4 {
		B = -2251799813685248
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	j = *(*int64)(unsafe.Add(a, uint32(l1+b6)+192))
	if 18444492273895866367 < uint64(j) {
		goto B
	}
	F = o
	O = base.F64_reinterpret_i64(j)
	s = 1
k:
	if F < 5 {
		C = -2251799813685248
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	k = *(*int64)(unsafe.Add(a, uint32(l1+b8)+200))
	if 18444492273895866367 < uint64(k) {
		goto C
	}
	P = base.F64_reinterpret_i64(k)
	t = 1
m:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn10114(m, bW, 4)
	a = m.M
	d = G + f
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = L
	if uint32(base.I32_wrap_i64(q)) <= 2 {
		goto D
	}
	Fn10056(m, f)
	a = m.M
D:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = N
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto E
	}
	Fn10056(m, f)
	a = m.M
E:
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = O
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto F
	}
	Fn10056(m, f)
	a = m.M
F:
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = P
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto G
	}
	Fn10056(m, f)
	a = m.M
G:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = G + b9
	cK = *(*float64)(unsafe.Add(a, uint32(aj)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cK
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	aH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aH
	Fn9881(m, b+720, b+480, b+464)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
	Fn10157(m, b+704, b+448, 276960, 4382448)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if D == 0 {
		goto H
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ak = base.I32_trunc_sat_f64_u(cL)
	if D != 7 {
		goto n
	}
	if ak != 0 {
		goto n
	}
H:
	Fn10017(m, 42, 97192)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	Fn9150(m, b+592, b+48, b+32, J)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bG
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	cN = *(*float64)(unsafe.Add(a, uint32(b)+656))
	K = aq + base.I32_trunc_sat_f64_u(cN)
	cx = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(cx) < 3 {
		goto I
	}
	cy = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if 2 < uint32(cy) {
		goto J
	}
I:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Z
b:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(ab+-1) {
		goto K
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto p
	}
q:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	bR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = bS
	p = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if p == 0 {
		goto c
	}
	cC = 0
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	if as == cC {
		goto c
	}
	if uint32(p) < uint32(as) {
		goto L
	}
	cD = *(*int32)(unsafe.Add(a, _consts[9]))
	at = int32(uint32(p) >> 5)
	au = cD + at&134217472 + at&224
	bT = *(*int64)(unsafe.Add(a, uint32(au)))
	bU = *(*int64)(unsafe.Add(a, uint32(au)+16))
	if bT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(bU^-1) == 0 {
		goto c
	}
L:
	cE = *(*int32)(unsafe.Add(a, _consts[10]))
	cF = 1
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(p)>>9)))) = uint8(cF)
c:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
r:
	m.G0 = b + 768
	return
s:
	H = l1 + 64
M:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = am
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if cs == am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	by = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if by == 38 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
P:
	I = H
Q:
	bz = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bA
	cu = *(*int32)(unsafe.Add(a, _consts[7]))
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cv == 1 {
		goto M
	}
	J = cu
	goto o
w:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aB
	if ad == 1 {
		goto s
	}
	bZ = m.G0
	x = bZ - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(x))) = 33554836
	b0 = *(*int32)(unsafe.Add(a, _consts[11]))
	b1 = Fn9991(m, b0, 33554854, x)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	g = *(*int64)(unsafe.Add(a, uint32(l1+bX)+168))
	if !(18444492273895866367 < uint64(g)) {
		l = E
		L = base.F64_reinterpret_i64(g)
		q = 1
		goto e
	}
	if g&4398046511104 == 0 {
		y = g
		goto y
	}
	ae = b + 592
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+592))
	l = bY
	L = cG
	q = az
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	n = l
	goto g
z:
	if h&4398046511104 == 0 {
		z = h
		goto f
	}
	af = b + 592
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	n = b3
	goto g
h:
	o = n
	N = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	r = int64(uint64(A)>>43) & 255
	goto i
A:
	if i&4398046511104 == 0 {
		A = i
		goto h
	}
	ag = b + 592
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+592))
	o = b5
	N = cH
	r = aE
	goto i
j:
	F = o
	O = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	s = int64(uint64(B)>>43) & 255
	goto k
B:
	if j&4398046511104 == 0 {
		B = j
		goto j
	}
	ah = b + 592
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+592))
	F = b7
	O = cI
	s = aF
	goto k
l:
	P = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	t = int64(uint64(C)>>43) & 255
	goto m
C:
	if k&4398046511104 == 0 {
		C = k
		goto l
	}
	ai = b + 592
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	P = cJ
	t = aG
	goto m
a:
	return
n:
	cd = *(*int32)(unsafe.Add(a, _consts[28]))
	ce = Fn10113(m, cd+4360, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ce)
	al = base.I32_wrap_i64(D)
	if al == 81 {
		goto R
	}
	if al != 72 {
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G+ak)+12))
	if cf == 0 {
		goto T
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	Fn10157(m, b+624, b+288, 97256, 4382520)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	Fn9870(m, b+656, b+272, b+256, b+240)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
U:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aX
t:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	Fn9870(m, b+512, b+112, b+96, b+80)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	Fn9115(m, b+592, b+64)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bx
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cr != 1 {
		J = 0
		goto o
	}
	goto s
u:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bn
	goto t
d:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	bg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	Fn9106(m, b+592, b+336, b+320, b+304)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bl
	goto u
S:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	Fn10157(m, b+608, b+176, 97256, 6247464)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	Fn9870(m, b+672, b+160, b+144, b+128)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto t
R:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	Fn8778(m, b+544, b+432)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(T+-1) {
		goto V
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto v
	}
	goto d
T:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn8733(m, b+592, b+224, b+208, b+192)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aV
	goto U
v:
	U = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	Fn10157(m, b+592, b+400, 97256, 4382592)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	Fn9870(m, b+592, b+384, b+368, b+352)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a7
	goto u
V:
	if T == 0 {
		goto d
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	cj = Fn10003(m, b+416)
	a = m.M
	if cj == 0 {
		goto d
	}
	goto v
N:
	ct = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = ct
	goto P
O:
	cM = *(*float64)(unsafe.Add(a, uint32(H)))
	an = base.I32_trunc_sat_f64_u(cM)
	if an != 0 {
		goto W
	}
	ao = 2
X:
	*(*int32)(unsafe.Add(a, _consts[7])) = ao
	if an != 0 {
		goto Y
	}
	ap = l1 + 48
Z:
	I = ap
	goto Q
W:
	ao = 1
	goto X
Y:
	ap = H
	goto Z
J:
	cz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e = *(*int64)(unsafe.Add(a, uint32(aq+cz)+16))
	if e == 0 {
		aa = 0
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = aa
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		ar = b + 496
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
p:
	if J != 2 {
		goto aa
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	goto r
K:
	if ab == 0 {
		goto q
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	cA = Fn10003(m, b+16)
	a = m.M
	if cA == 0 {
		goto q
	}
	goto p
aa:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	Fn2337(m, b+592, b)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	goto r
}
func Fn3169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aR, b, aS, aT, R, c, e, aU, f, y, aV, S, T, U, aW, aX int32
	var V, g, aY, h, z, aZ, W, X, Y, a0, a1, a2, Z, a3, a4, a5 int32
	var aa, a6, ab, i, a7, j, A, a8, ac, ad, ae, a9, ba, bb, af, bc int32
	var bd, be, ag, k, bf, l, B, bg, ah, ai, aj, bh, bi, ak, n, bj int32
	var o, C, bk, al, am, an, bl, bm, bn, ao, p, bo, q, D, bp, ap int32
	var aq, ar, bq, br, as, r, bs, s, E, bt, at, au, av, bu, bv int32
	var d, bw, bx, by, bz, F, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, aw, ax, ay, bL, bM, bN, bO, bP, bQ, bR, bS, bT, t, bU, bV int64
	var bW, bX, bY, bZ, az, aA, b0, b1, b2, b3, b4, b5, b6, b7, b8, G int64
	var b9, ca, cb, cc, cd, aB, aC, aD, u, aE, ce, cf, cg, ch, ci, cj int64
	var H, I, aF, v, aG, ck, cl, cm, cn, co, cp, J, K, aH, w, aI int64
	var cq, cr, cs, ct, cu, cv, L, N, aJ, x, aK, cw, cx, aL int64
	var cy, cz, cA, cB, cC, cD, O, cE, aM, aN, P, cF, cG, cH, Q, cI float64
	var aO, aP, aQ, cJ, cK, cL, cM, cN, cO, cP, cQ float64
	_ = a6
	aR = m.G0
	b = aR - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aS-(b+768)) < 131073 {
		goto f
	}
	Fn8678(m, b+768)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	d = 0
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
	R = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bw == 7 {
		goto u
	}
	e = R
v:
	if e == 0 {
		f = R
		goto w
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aU
w:
	if f == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[29])))
	if int32(uint32(y)>>16) != f {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	S = c + aV
	T = y & 65535
	U = T << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bx
	cz = *(*float64)(unsafe.Add(a, uint32(S+U+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cz
x:
	F = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	bA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bA
	if F == 0 {
		goto h
	}
	if F != 7 {
		goto y
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(cA) == 0 {
		goto h
	}
y:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bC
	Fn10157(m, b+720, b+480, 125312, 3036336)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bE
	V = 0
	cB = *(*float64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bF == 7 {
		goto z
	}
	g = V
A:
	if g == 0 {
		h = V
		goto B
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aY
B:
	if h == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[30])))
	if int32(uint32(z)>>16) != h {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	W = c + aZ
	X = z & 65535
	Y = X << 3
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bG
	cC = *(*float64)(unsafe.Add(a, uint32(W+Y+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cC
C:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bK
	aw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if aw != 1 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	cD = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_add(cD, float64(1))
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if a2 != 195 {
		goto b
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if bP != 1 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_ge(O, float64(0)) == 0 {
		goto b
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+752))
	Z = c + base.I32_trunc_sat_f64_u(cE)
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if base.F64_lt(O, base.F64_convert_i32_s(a3)) == 0 {
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+base.I32_trunc_sat_f64_u(O))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	aM = base.F64_convert_i32_u(a4)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aM
	P = aM
F:
	if base.F64_eq(P, float64(60)) != 0 {
		goto j
	}
	if base.F64_eq(P, float64(61)) != 0 {
		goto k
	}
l:
	as = 0
	cP = *(*float64)(unsafe.Add(a, uint32(l1)))
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cs == 7 {
		goto G
	}
	r = as
H:
	if r == 0 {
		s = as
		goto I
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bs
I:
	if s == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[31])))
	if int32(uint32(E)>>16) != s {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	at = c + bt
	au = E & 65535
	av = au << 3
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ct
	cQ = *(*float64)(unsafe.Add(a, uint32(at+av+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cQ
n:
	L = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = L
	aJ = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aJ
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	aK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	Fn9876(m, b+672, b+368, b+352, b+336, b+320)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
d:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	m.G0 = b + 2816
	return
a:
	return
u:
	e = base.I32_trunc_sat_f64_u(cy)
	goto v
g:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bz
	Fn9162(m, b+672, b+496, 245536, 3036264)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto x
e:
	ao = 0
	cN = *(*float64)(unsafe.Add(a, uint32(l1)))
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cm == 7 {
		goto J
	}
	p = ao
K:
	if p == 0 {
		q = ao
		goto L
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bo
L:
	if q == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[32])))
	if int32(uint32(D)>>16) != q {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ap = c + bp
	aq = D & 65535
	ar = aq << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cn
	cO = *(*float64)(unsafe.Add(a, uint32(ap+ar+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cO
M:
	J = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = J
	aH = 4632374429215621120
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aH
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	aI = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	Fn9876(m, b+672, b+128, b+112, b+96, b+80)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
h:
	Fn10017(m, 42, 96968)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	g = base.I32_trunc_sat_f64_u(cB)
	goto A
i:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bI
	Fn9162(m, b+672, b+464, 45304, 3036408)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto C
D:
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ay
	bL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	Fn9558(m, b+672, b+448, b+432)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bO
	goto E
k:
	ak = 0
	cL = *(*float64)(unsafe.Add(a, uint32(l1)))
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cg == 7 {
		goto N
	}
	n = ak
O:
	if n == 0 {
		o = ak
		goto P
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bj
P:
	if o == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[33])))
	if int32(uint32(C)>>16) != o {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	al = c + bk
	am = C & 65535
	an = am << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ch
	cM = *(*float64)(unsafe.Add(a, uint32(al+an+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cM
Q:
	H = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	aF = 4632092954238910464
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	aG = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	Fn9876(m, b+672, b+288, b+272, b+256, b+240)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto d
q:
	if base.I32_wrap_i64(t) != 1 {
		goto l
	}
	if aa != 61 {
		goto l
	}
	goto k
j:
	ab = 0
	cF = *(*float64)(unsafe.Add(a, uint32(l1)))
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bU == 7 {
		goto R
	}
	i = ab
S:
	if i == 0 {
		j = ab
		goto T
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a7
T:
	if j == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[34])))
	if int32(uint32(A)>>16) != j {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ac = c + a8
	ad = A & 65535
	ae = ad << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bV
	cG = *(*float64)(unsafe.Add(a, uint32(ac+ae+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cG
U:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bZ
	if aw != 1 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	cH = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_add(cH, float64(2))
W:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if bb != 195 {
		goto c
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if b4 != 1 {
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_ge(Q, float64(0)) == 0 {
		goto c
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+752))
	af = c + base.I32_trunc_sat_f64_u(cI)
	bc = *(*int32)(unsafe.Add(a, uint32(af)))
	if base.F64_lt(Q, base.F64_convert_i32_s(bc)) == 0 {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(af+base.I32_trunc_sat_f64_u(Q))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	aO = base.F64_convert_i32_u(bd)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aO
	aQ = aO
X:
	if base.F64_eq(aQ, float64(61)) != 0 {
		goto s
	}
	goto e
Y:
	aa = base.I32_trunc_sat_f64_u(aN)
	a6 = base.B2i32(base.I32_wrap_i64(t) != 1)
	if base.I32_wrap_i64(t) != 1 {
		goto q
	}
	if aa != 60 {
		goto q
	}
	goto j
b:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bT
	Fn9869(m, b+704, b+416, b+400)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+704))
	t = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if t != 1 {
		goto Y
	}
	P = aN
	goto F
R:
	i = base.I32_trunc_sat_f64_u(cF)
	goto S
r:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	Fn9162(m, b+672, b+224, 45304, 3036480)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto U
V:
	az = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = az
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aA
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	Fn9558(m, b+672, b+208, b+192)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b3
	goto W
s:
	ag = 0
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ca == 7 {
		goto Z
	}
	k = ag
aa:
	if k == 0 {
		l = ag
		goto ab
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bf
ab:
	if l == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[35])))
	if int32(uint32(B)>>16) != l {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ah = c + bg
	ai = B & 65535
	aj = ai << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cb
	cK = *(*float64)(unsafe.Add(a, uint32(ah+aj+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cK
ac:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aC
	aD = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	aE = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	Fn9876(m, b+672, b+48, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto d
ad:
	if base.I32_wrap_i64(G) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aP) != 61 {
		goto e
	}
	goto s
c:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b8
	Fn9869(m, b+672, b+176, b+160)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b9
	aP = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if G != 1 {
		goto ad
	}
	aQ = aP
	goto X
Z:
	k = base.I32_trunc_sat_f64_u(cJ)
	goto aa
t:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	Fn9162(m, b+672, b+64, 265416, 3036552)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto ac
N:
	n = base.I32_trunc_sat_f64_u(cL)
	goto O
p:
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cj
	Fn9162(m, b+672, b+304, 265416, 3036696)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto Q
J:
	p = base.I32_trunc_sat_f64_u(cN)
	goto K
o:
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cp
	Fn9162(m, b+672, b+144, 265416, 3036624)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto M
G:
	r = base.I32_trunc_sat_f64_u(cP)
	goto H
m:
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cv
	Fn9162(m, b+672, b+384, 265416, 3036768)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn3623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aJ, b, aK, aL, L, v, d, aM, N, aN, aO, e, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY int32
	var h, O, P, w, Q, R, q, aZ, a0, x, y, a1, S, a2, a3, a4 int64
	var a5, a6, T, a7, U, a8, a9, r, V, W, X, Y, ba, z, f, Z int64
	var aa, ab, bb, A, ac, ad, ae, bc, B, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, s, af, ag, ah, ai, bm, C, aj, ak, al, bn, D, am, an int64
	var ao, bo, E, bp, bq, br, bs, bt, bu, bv, bw, bx, t, ap, aq, ar int64
	var as, by, F, at, au, av, bz, G, aw, ax, ay, bA, H, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, u, az, aA, aB, aC, bK, I, aD, aE, aF int64
	var bL, J, aG, aH, aI, bM, K, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY int64
	var bZ, g, i, j, b0, b1, b2, b3, b4, k, c, b5, l, n, b6, o float64
	var b7, p float64
	aJ = m.G0
	b = aJ - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aK-(b+720)) < 131073 {
		goto n
	}
	Fn8678(m, b+720)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(O) != 0 {
		w = O
		goto A
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	w = P
A:
	Q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(Q) == 0 {
		goto B
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	q = Q
	g = bZ
C:
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	L = 5
	Fn9120(m, b+672, L)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = v + base.I32_trunc_sat_f64_u(b0)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(q)
	aM = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(y)
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681596266256269312
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = b1
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = i
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[36])))
	if N != 0 {
		goto D
	}
	aN = Fn10115(m, 184200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aN)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	Fn9394(m, b+624, b+320, 2170680, b+304)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
E:
	e = v + l1
	b2 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b2
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a6
	T = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	Fn10157(m, b+624, b+288, 99824, 2787360)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b3
	U = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a8
	b4 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b4
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	Fn10157(m, b+624, b+272, 111736, 2787432)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	V = *(*int64)(unsafe.Add(a, uint32(b)+632))
	W = V + -1
	if 3 < uint64(W) {
		goto b
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto F
	}
	X = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(X) {
		goto G
	}
	Y = X
H:
	z = Y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	c = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Z = f + -1
	if 3 < uint64(Z) {
		goto c
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto I
	}
	aa = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aa) {
		goto J
	}
	ab = aa
K:
	A = ab
p:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	ac = y + -1
	if 3 < uint64(ac) {
		goto d
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto L
	}
	ad = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ad) {
		goto M
	}
	ae = ad
N:
	B = ae
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	Fn9895(m, b+624, b+256, b+240, b+224, 5, b+552)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bj
	b5 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b5
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn10157(m, b+624, b+208, 127936, 2787504)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	l = *(*float64)(unsafe.Add(a, uint32(b)+624))
	af = *(*int64)(unsafe.Add(a, uint32(b)+632))
	ag = af + -1
	if 3 < uint64(ag) {
		goto e
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto O
	}
	ah = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ah) {
		goto P
	}
	ai = ah
Q:
	C = ai
r:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	aj = f + -1
	if 3 < uint64(aj) {
		goto f
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto R
	}
	ak = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ak) {
		goto S
	}
	al = ak
T:
	D = al
s:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	am = w + -1
	if 3 < uint64(am) {
		goto g
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto g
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
t:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	Fn9895(m, b+624, b+192, b+176, b+160, 5, b+480)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b6
	bw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	Fn10157(m, b+624, b+144, 123848, 2787576)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto h
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto X
	}
	ar = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ar) {
		goto Y
	}
	as = ar
Z:
	F = as
u:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	at = f + -1
	if 3 < uint64(at) {
		goto i
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aa
	}
	au = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(au) {
		goto ab
	}
	av = au
ac:
	G = av
v:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674230840
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	aw = q + -1
	if 3 < uint64(aw) {
		goto j
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ad
	}
	ax = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ax) {
		goto ae
	}
	ay = ax
af:
	H = ay
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	Fn9895(m, b+624, b+128, b+112, b+96, 5, b+408)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	b7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b7
	bI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	Fn10157(m, b+624, b+80, 127048, 2787648)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	p = *(*float64)(unsafe.Add(a, uint32(b)+624))
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aA = az + -1
	if 3 < uint64(aA) {
		goto k
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ag
	}
	aB = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aB) {
		goto ah
	}
	aC = aB
ai:
	I = aC
x:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	aD = f + -1
	if 3 < uint64(aD) {
		goto l
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aj
	}
	aE = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aE) {
		goto ak
	}
	aF = aE
al:
	J = aF
y:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	aG = x + -1
	if 3 < uint64(aG) {
		goto m
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto am
	}
	aH = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aH) {
		goto an
	}
	aI = aH
ao:
	K = aI
z:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	Fn9895(m, b+624, b+64, b+48, b+32, 5, b+336)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto ap
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn10004(m, l0, b+16, b)
	a = m.M
aq:
	m.G0 = b + 2768
	return
a:
	return
B:
	R = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	q = R
	g = float64(0)
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	goto E
b:
	z = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
F:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
ar:
	ba = Fn9997(m, k)
	a = m.M
	z = ba
	goto o
G:
	Y = 9221120237041090560
	goto H
c:
	A = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
I:
	if base.F64_ge(c, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
as:
	bb = Fn9997(m, c)
	a = m.M
	A = bb
	goto p
J:
	ab = 9221120237041090560
	goto K
d:
	B = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
L:
	if base.F64_ge(j, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
at:
	bc = Fn9997(m, j)
	a = m.M
	B = bc
	goto q
M:
	ae = 9221120237041090560
	goto N
e:
	C = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
O:
	if base.F64_ge(l, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
au:
	bm = Fn9997(m, l)
	a = m.M
	C = bm
	goto r
P:
	ai = 9221120237041090560
	goto Q
f:
	D = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
R:
	if base.F64_ge(c, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
av:
	bn = Fn9997(m, c)
	a = m.M
	D = bn
	goto s
S:
	al = 9221120237041090560
	goto T
g:
	E = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
U:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
aw:
	bo = Fn9997(m, n)
	a = m.M
	E = bo
	goto t
V:
	ao = 9221120237041090560
	goto W
h:
	F = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
X:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
ax:
	by = Fn9997(m, o)
	a = m.M
	F = by
	goto u
Y:
	as = 9221120237041090560
	goto Z
i:
	G = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
aa:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ay:
	bz = Fn9997(m, c)
	a = m.M
	G = bz
	goto v
ab:
	av = 9221120237041090560
	goto ac
j:
	H = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
ad:
	if base.F64_ge(g, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
az:
	bA = Fn9997(m, g)
	a = m.M
	H = bA
	goto w
ae:
	ay = 9221120237041090560
	goto af
k:
	I = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ag:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aA:
	bK = Fn9997(m, p)
	a = m.M
	I = bK
	goto x
ah:
	aC = 9221120237041090560
	goto ai
l:
	J = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
aj:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aB:
	bL = Fn9997(m, c)
	a = m.M
	J = bL
	goto y
ak:
	aF = 9221120237041090560
	goto al
m:
	K = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto z
am:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
aC:
	bM = Fn9997(m, i)
	a = m.M
	K = bM
	goto z
an:
	aI = 9221120237041090560
	goto ao
ap:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto aq
}
func Fn3727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aw, b, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, E, F, aI int32
	var aJ, aK, aL, aM, e, G, l, H, p, aN, aO, aP, aQ, aR, aS, q int32
	var aT, aU, aV, aW, aX, aY, aZ, I, t, r, u, a0, J, v, w, x int32
	var f, j, y, z, a1, a2, a3, K, a4, a5, a6, a7, a8, a9, ba, L int32
	var A, bb, bc, bd, be, k, bf, d, N, O, bg, B, bh, P, Q, R int32
	var g, bi, bj, bk, S, bl, bm, bn, bo, bp, bq, br, T, bs int32
	var c, bt, bu, bv, bw, bx, by, U, bz, bA, bB, bC, V, W, bD, bE int64
	var X, bF, bG, bH, bI, bJ, bK, bL, bM, Y, bN, bO, bP, bQ, bR, s int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, C, Z int64
	var aa, b6, b7, b8, b9, ca, cb, h, ab, ac, cc, cd, ce, cf, cg, ch int64
	var ad, ci, cj, ae, ck, cl, D, cm, af, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, n, ag, cx, cy, cz, i, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, ah, ai, cQ, aj, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, ak int64
	var al, am, an, ao, ap, aq, c6, c7, c8, c9, da, ar, as, o, at, au float64
	var db, av, dc float64
	_, _ = aP, aW
	aw = m.G0
	b = aw - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ax-(b+896)) < 131073 {
		goto q
	}
	Fn8678(m, b+896)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
q:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bu
	Fn10157(m, b+880, b+624, 111328, 3690600)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = by
	Fn9881(m, b+736, b+608, b+592)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(U+-1) {
		goto u
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+736))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto h
	}
i:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	m.G0 = b + 2944
	return
a:
	return
v:
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bC
	Fn10157(m, b+720, b+560, 97880, 3690672)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = V
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bE
	Fn9881(m, b+704, b+544, b+528)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(X+-1) {
		goto w
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l1)
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = E + l1
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(F)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bP
	c6 = *(*float64)(unsafe.Add(a, uint32(F)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c6
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	Fn10157(m, b+800, b+432, 214592, 3690816)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	bS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	Fn9870(m, b+720, b+416, b+400, b+384)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bX
	e = E
x:
	C = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	Z = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = C
	G = 0
	aa = C & 4294967295
	if aa != 7 {
		q = G
		goto l
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	l = base.I32_trunc_sat_f64_u(c7)
	H = e + l
	p = int32(*(*uint16)(unsafe.Add(a, uint32(H)+6)))
	if p == 0 {
		q = l
		goto l
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b7
	aN = Fn9094(m, b+320)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		q = l
		goto l
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = *(*int32)(unsafe.Add(a, _consts[37]))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+p*24)+22)))
	if aS == 0 {
		goto y
	}
	q = l
l:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b9
	Fn8826(m, b+720, b+304)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cb
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aU = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(c8))))
	I = G
	t = q
	r = 65536
	u = aU
z:
	a0 = *(*int32)(unsafe.Add(a, _consts[38]))
	if u == 0 {
		goto i
	}
	J = e + t
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	v = base.I32_trunc_sat_f64_u(c9)
	w = e + v
	x = *(*int32)(unsafe.Add(a, uint32(b)+872))
	f = 0
	j = I + e + 9
	y = e
A:
	if r != 65536 {
		goto B
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+848))
	z = e + base.I32_trunc_sat_f64_u(da)
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(a1) <= uint32(f) {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(a2) <= uint32(f) {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = *(*int64)(unsafe.Add(a, uint32(y+a3)))
	if h == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(h) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
n:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cd
D:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	if r == a6 {
		goto d
	}
	if aa != 7 {
		goto E
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[38]))
	if a7 == a0 {
		goto d
	}
E:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ch
	Fn9434(m, b+656, b+288, b+272)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(ad+-1) {
		goto F
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+656))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto d
	}
b:
	T = f + 1
	if u != T {
		f = T
		j = j + 12
		y = y + 8
		goto A
	}
	goto i
u:
	if U == 0 {
		goto h
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bA
	aB = Fn10003(m, b+576)
	a = m.M
	if aB != 0 {
		goto i
	}
	goto h
o:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	Fn10157(m, b+832, b+368, 217480, 3690888)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b3
	Fn9881(m, b+720, b+352, b+336)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b5
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	e = aM
	goto x
j:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bI
	Fn10157(m, b+848, b+496, 103888, 3690744)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bM
	Fn9881(m, b+688, b+480, b+464)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(Y+-1) {
		goto G
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto k
	}
	goto o
w:
	if X == 0 {
		goto j
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	aE = Fn10003(m, b+512)
	a = m.M
	if aE != 0 {
		goto k
	}
	goto j
G:
	if Y == 0 {
		goto o
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bO
	aH = Fn10003(m, b+448)
	a = m.M
	if aH == 0 {
		goto o
	}
	goto k
y:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*int32)(unsafe.Add(a, _consts[37]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+aY+p*24)+8))
	I = aZ + 8
	t = l
	r = p
	u = aV
	goto z
m:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ac
	goto n
B:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if a4&4 == 0 {
		goto b
	}
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ab == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ab
	a5 = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(a5)
	goto D
C:
	if h&4398046511104 != 0 {
		K = b + 720
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto n
d:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+840))
	o = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cl
	Fn10157(m, b+720, b+240, 430136, 3690960)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	cm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cm
	at = *(*float64)(unsafe.Add(a, uint32(b)+832))
	au = *(*float64)(unsafe.Add(a, uint32(b)+800))
	af = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if af != 1 {
		goto H
	}
	if D != 1 {
		goto b
	}
	if base.F64_eq(at, au) != 0 {
		goto e
	}
	goto b
F:
	if ad == 0 {
		goto b
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	a9 = Fn10003(m, b+256)
	a = m.M
	if a9 == 0 {
		goto b
	}
	goto d
e:
	if x == 72 {
		goto I
	}
	if x != 7 {
		goto J
	}
	if t != v {
		goto c
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	if r != bd {
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if be&1 != 0 {
		goto c
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	k = b + 784
	bf = m.G0
	d = bf - 48
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	db = *(*float64)(unsafe.Add(a, uint32(b+112)))
	O = N + base.I32_trunc_sat_f64_u(db)
	bg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	B = N + bg
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if bh != 0 {
		goto K
	}
	P = B + f*20
	av = *(*float64)(unsafe.Add(a, uint32(P)+8))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if n != 58 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = n
	ag = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(d))) = ag
	Fn10127(m, d+32, d)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k))) = cy
r:
	m.G0 = d + 48
M:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cZ
	Fn10157(m, b+720, b+32, 430152, 3691032)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if bq == 0 {
		goto v
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c5
	Fn9166(m, b+720, b+16, 368, b, 3691104, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
H:
	L = base.I32_wrap_i64(D)
	A = base.I32_wrap_i64(af)
	if A&-129 != 67 {
		goto N
	}
	if L&-129 == 67 {
		goto O
	}
N:
	if A != L {
		goto b
	}
	if A != 4 {
		goto P
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	bb = Fn10146(m, b+224, b+208)
	a = m.M
	if bb == 0 {
		goto e
	}
	goto b
O:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cu
	bc = Fn10130(m, b+192, b+176)
	a = m.M
	if bc == 0 {
		goto b
	}
	goto e
P:
	if base.I32_trunc_sat_f64_u(at) == base.I32_trunc_sat_f64_u(au) {
		goto e
	}
	goto b
f:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cV
	goto M
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ai
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cQ
	if base.I32_wrap_i64(ai) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(v)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	cR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cR
	Fn9424(m, b+752, b+128, g)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
Q:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cT
	goto f
p:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ah
	goto g
c:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	Fn9878(m, b+720, b+96, b+80)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cP
	goto f
J:
	if x&-129 != 67 {
		goto c
	}
	if ae != 1 {
		goto c
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cH
	Fn9060(m, b+720, b+64, b+48)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cJ
	goto f
I:
	if ae != 1 {
		goto c
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto s
	}
	g = base.I32_trunc_sat_f64_u(o)
R:
	if 2147483646 < uint32(g) {
		goto t
	}
	if base.F64_ne(o, base.F64_convert_i32_u(g)) != 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bi) <= uint32(g) {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bj) <= uint32(g) {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+bk+g<<3)))
	if i == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(i) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	goto g
K:
	Q = f << 3
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(B+f+Q&-64))))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cz
	dc = *(*float64)(unsafe.Add(a, uint32(B+Q+f&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(k))) = dc
	goto r
L:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(k))) = av
	goto r
s:
	if base.F64_gt(o, float64(0)) != 0 {
		goto T
	}
	R = 0
U:
	g = R
	goto R
T:
	R = -1
	goto U
t:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cD
	Fn9878(m, b+768, b+160, b+144)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto f
S:
	if i&4398046511104 != 0 {
		S = b + 720
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
}
func Fn3912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aJ, b, aK, aL, L, v, d, aM, N, aN, aO, e, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY int32
	var h, O, P, w, Q, R, q, aZ, a0, x, y, a1, S, a2, a3, a4 int64
	var a5, a6, T, a7, U, a8, a9, r, V, W, X, Y, ba, z, f, Z int64
	var aa, ab, bb, A, ac, ad, ae, bc, B, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, s, af, ag, ah, ai, bm, C, aj, ak, al, bn, D, am, an int64
	var ao, bo, E, bp, bq, br, bs, bt, bu, bv, bw, bx, t, ap, aq, ar int64
	var as, by, F, at, au, av, bz, G, aw, ax, ay, bA, H, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, u, az, aA, aB, aC, bK, I, aD, aE, aF int64
	var bL, J, aG, aH, aI, bM, K, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY int64
	var bZ, g, i, j, b0, b1, b2, b3, b4, k, c, b5, l, n, b6, o float64
	var b7, p float64
	aJ = m.G0
	b = aJ - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aK-(b+720)) < 131073 {
		goto n
	}
	Fn8678(m, b+720)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(O) != 0 {
		w = O
		goto A
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	w = P
A:
	Q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(Q) == 0 {
		goto B
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	q = Q
	g = bZ
C:
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	L = 5
	Fn9120(m, b+672, L)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = v + base.I32_trunc_sat_f64_u(b0)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(q)
	aM = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(y)
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681604512593477632
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = b1
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = i
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	if N != 0 {
		goto D
	}
	aN = Fn10115(m, 191760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aN)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	Fn9394(m, b+624, b+320, 2178096, b+304)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
E:
	e = v + l1
	b2 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b2
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a6
	T = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	Fn10157(m, b+624, b+288, 99944, 2817384)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b3
	U = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a8
	b4 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b4
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	Fn10157(m, b+624, b+272, 111736, 2817456)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	V = *(*int64)(unsafe.Add(a, uint32(b)+632))
	W = V + -1
	if 3 < uint64(W) {
		goto b
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto F
	}
	X = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(X) {
		goto G
	}
	Y = X
H:
	z = Y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	c = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Z = f + -1
	if 3 < uint64(Z) {
		goto c
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto I
	}
	aa = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aa) {
		goto J
	}
	ab = aa
K:
	A = ab
p:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	ac = y + -1
	if 3 < uint64(ac) {
		goto d
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto L
	}
	ad = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ad) {
		goto M
	}
	ae = ad
N:
	B = ae
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	Fn9895(m, b+624, b+256, b+240, b+224, 5, b+552)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bj
	b5 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b5
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn10157(m, b+624, b+208, 127936, 2817528)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	l = *(*float64)(unsafe.Add(a, uint32(b)+624))
	af = *(*int64)(unsafe.Add(a, uint32(b)+632))
	ag = af + -1
	if 3 < uint64(ag) {
		goto e
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto O
	}
	ah = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ah) {
		goto P
	}
	ai = ah
Q:
	C = ai
r:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	aj = f + -1
	if 3 < uint64(aj) {
		goto f
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto R
	}
	ak = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ak) {
		goto S
	}
	al = ak
T:
	D = al
s:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	am = w + -1
	if 3 < uint64(am) {
		goto g
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto g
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
t:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	Fn9895(m, b+624, b+192, b+176, b+160, 5, b+480)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b6
	bw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	Fn10157(m, b+624, b+144, 123848, 2817600)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto h
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto X
	}
	ar = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ar) {
		goto Y
	}
	as = ar
Z:
	F = as
u:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	at = f + -1
	if 3 < uint64(at) {
		goto i
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aa
	}
	au = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(au) {
		goto ab
	}
	av = au
ac:
	G = av
v:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674230840
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	aw = q + -1
	if 3 < uint64(aw) {
		goto j
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ad
	}
	ax = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ax) {
		goto ae
	}
	ay = ax
af:
	H = ay
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	Fn9895(m, b+624, b+128, b+112, b+96, 5, b+408)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	b7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b7
	bI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	Fn10157(m, b+624, b+80, 127048, 2817672)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	p = *(*float64)(unsafe.Add(a, uint32(b)+624))
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aA = az + -1
	if 3 < uint64(aA) {
		goto k
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ag
	}
	aB = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aB) {
		goto ah
	}
	aC = aB
ai:
	I = aC
x:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	aD = f + -1
	if 3 < uint64(aD) {
		goto l
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aj
	}
	aE = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aE) {
		goto ak
	}
	aF = aE
al:
	J = aF
y:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	aG = x + -1
	if 3 < uint64(aG) {
		goto m
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto am
	}
	aH = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aH) {
		goto an
	}
	aI = aH
ao:
	K = aI
z:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	Fn9895(m, b+624, b+64, b+48, b+32, 5, b+336)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto ap
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn10004(m, l0, b+16, b)
	a = m.M
aq:
	m.G0 = b + 2768
	return
a:
	return
B:
	R = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	q = R
	g = float64(0)
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	goto E
b:
	z = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
F:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
ar:
	ba = Fn9997(m, k)
	a = m.M
	z = ba
	goto o
G:
	Y = 9221120237041090560
	goto H
c:
	A = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
I:
	if base.F64_ge(c, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
as:
	bb = Fn9997(m, c)
	a = m.M
	A = bb
	goto p
J:
	ab = 9221120237041090560
	goto K
d:
	B = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
L:
	if base.F64_ge(j, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
at:
	bc = Fn9997(m, j)
	a = m.M
	B = bc
	goto q
M:
	ae = 9221120237041090560
	goto N
e:
	C = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
O:
	if base.F64_ge(l, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
au:
	bm = Fn9997(m, l)
	a = m.M
	C = bm
	goto r
P:
	ai = 9221120237041090560
	goto Q
f:
	D = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
R:
	if base.F64_ge(c, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
av:
	bn = Fn9997(m, c)
	a = m.M
	D = bn
	goto s
S:
	al = 9221120237041090560
	goto T
g:
	E = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
U:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
aw:
	bo = Fn9997(m, n)
	a = m.M
	E = bo
	goto t
V:
	ao = 9221120237041090560
	goto W
h:
	F = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
X:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
ax:
	by = Fn9997(m, o)
	a = m.M
	F = by
	goto u
Y:
	as = 9221120237041090560
	goto Z
i:
	G = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
aa:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ay:
	bz = Fn9997(m, c)
	a = m.M
	G = bz
	goto v
ab:
	av = 9221120237041090560
	goto ac
j:
	H = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
ad:
	if base.F64_ge(g, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
az:
	bA = Fn9997(m, g)
	a = m.M
	H = bA
	goto w
ae:
	ay = 9221120237041090560
	goto af
k:
	I = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ag:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aA:
	bK = Fn9997(m, p)
	a = m.M
	I = bK
	goto x
ah:
	aC = 9221120237041090560
	goto ai
l:
	J = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
aj:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aB:
	bL = Fn9997(m, c)
	a = m.M
	J = bL
	goto y
ak:
	aF = 9221120237041090560
	goto al
m:
	K = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto z
am:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
aC:
	bM = Fn9997(m, i)
	a = m.M
	K = bM
	goto z
an:
	aI = 9221120237041090560
	goto ao
ap:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto aq
}
func Fn4911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aJ, b, aK, aL, L, v, d, aM, N, aN, aO, e, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY int32
	var h, O, P, w, Q, R, q, aZ, a0, x, y, a1, S, a2, a3, a4 int64
	var a5, a6, T, a7, U, a8, a9, r, V, W, X, Y, ba, z, f, Z int64
	var aa, ab, bb, A, ac, ad, ae, bc, B, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, s, af, ag, ah, ai, bm, C, aj, ak, al, bn, D, am, an int64
	var ao, bo, E, bp, bq, br, bs, bt, bu, bv, bw, bx, t, ap, aq, ar int64
	var as, by, F, at, au, av, bz, G, aw, ax, ay, bA, H, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, u, az, aA, aB, aC, bK, I, aD, aE, aF int64
	var bL, J, aG, aH, aI, bM, K, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY int64
	var bZ, g, i, j, b0, b1, b2, b3, b4, k, c, b5, l, n, b6, o float64
	var b7, p float64
	aJ = m.G0
	b = aJ - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aK-(b+720)) < 131073 {
		goto n
	}
	Fn8678(m, b+720)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(O) != 0 {
		w = O
		goto A
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	w = P
A:
	Q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(Q) == 0 {
		goto B
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	q = Q
	g = bZ
C:
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	L = 5
	Fn9120(m, b+672, L)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = v + base.I32_trunc_sat_f64_u(b0)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(q)
	aM = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(y)
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681589669186502656
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = b1
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = i
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[40])))
	if N != 0 {
		goto D
	}
	aN = Fn10115(m, 180944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aN)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	Fn9394(m, b+624, b+320, 2167008, b+304)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
E:
	e = v + l1
	b2 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b2
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a6
	T = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	Fn10157(m, b+624, b+288, 99728, 2773464)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b3
	U = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a8
	b4 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b4
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	Fn10157(m, b+624, b+272, 111736, 2773536)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	V = *(*int64)(unsafe.Add(a, uint32(b)+632))
	W = V + -1
	if 3 < uint64(W) {
		goto b
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto F
	}
	X = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(X) {
		goto G
	}
	Y = X
H:
	z = Y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	c = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Z = f + -1
	if 3 < uint64(Z) {
		goto c
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto I
	}
	aa = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aa) {
		goto J
	}
	ab = aa
K:
	A = ab
p:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	ac = y + -1
	if 3 < uint64(ac) {
		goto d
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto L
	}
	ad = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ad) {
		goto M
	}
	ae = ad
N:
	B = ae
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	Fn9895(m, b+624, b+256, b+240, b+224, 5, b+552)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bj
	b5 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b5
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn10157(m, b+624, b+208, 127936, 2773608)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	l = *(*float64)(unsafe.Add(a, uint32(b)+624))
	af = *(*int64)(unsafe.Add(a, uint32(b)+632))
	ag = af + -1
	if 3 < uint64(ag) {
		goto e
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto O
	}
	ah = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ah) {
		goto P
	}
	ai = ah
Q:
	C = ai
r:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	aj = f + -1
	if 3 < uint64(aj) {
		goto f
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto R
	}
	ak = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ak) {
		goto S
	}
	al = ak
T:
	D = al
s:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	am = w + -1
	if 3 < uint64(am) {
		goto g
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto g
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
t:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	Fn9895(m, b+624, b+192, b+176, b+160, 5, b+480)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b6
	bw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	Fn10157(m, b+624, b+144, 123848, 2773680)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto h
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto X
	}
	ar = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ar) {
		goto Y
	}
	as = ar
Z:
	F = as
u:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	at = f + -1
	if 3 < uint64(at) {
		goto i
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aa
	}
	au = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(au) {
		goto ab
	}
	av = au
ac:
	G = av
v:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674230840
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	aw = q + -1
	if 3 < uint64(aw) {
		goto j
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ad
	}
	ax = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ax) {
		goto ae
	}
	ay = ax
af:
	H = ay
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	Fn9895(m, b+624, b+128, b+112, b+96, 5, b+408)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	b7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b7
	bI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	Fn10157(m, b+624, b+80, 127048, 2773752)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	p = *(*float64)(unsafe.Add(a, uint32(b)+624))
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aA = az + -1
	if 3 < uint64(aA) {
		goto k
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ag
	}
	aB = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aB) {
		goto ah
	}
	aC = aB
ai:
	I = aC
x:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	aD = f + -1
	if 3 < uint64(aD) {
		goto l
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aj
	}
	aE = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aE) {
		goto ak
	}
	aF = aE
al:
	J = aF
y:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	aG = x + -1
	if 3 < uint64(aG) {
		goto m
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto am
	}
	aH = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aH) {
		goto an
	}
	aI = aH
ao:
	K = aI
z:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	Fn9895(m, b+624, b+64, b+48, b+32, 5, b+336)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto ap
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn10004(m, l0, b+16, b)
	a = m.M
aq:
	m.G0 = b + 2768
	return
a:
	return
B:
	R = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	q = R
	g = float64(0)
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	goto E
b:
	z = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
F:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
ar:
	ba = Fn9997(m, k)
	a = m.M
	z = ba
	goto o
G:
	Y = 9221120237041090560
	goto H
c:
	A = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
I:
	if base.F64_ge(c, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
as:
	bb = Fn9997(m, c)
	a = m.M
	A = bb
	goto p
J:
	ab = 9221120237041090560
	goto K
d:
	B = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
L:
	if base.F64_ge(j, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
at:
	bc = Fn9997(m, j)
	a = m.M
	B = bc
	goto q
M:
	ae = 9221120237041090560
	goto N
e:
	C = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
O:
	if base.F64_ge(l, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
au:
	bm = Fn9997(m, l)
	a = m.M
	C = bm
	goto r
P:
	ai = 9221120237041090560
	goto Q
f:
	D = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
R:
	if base.F64_ge(c, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
av:
	bn = Fn9997(m, c)
	a = m.M
	D = bn
	goto s
S:
	al = 9221120237041090560
	goto T
g:
	E = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
U:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
aw:
	bo = Fn9997(m, n)
	a = m.M
	E = bo
	goto t
V:
	ao = 9221120237041090560
	goto W
h:
	F = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
X:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
ax:
	by = Fn9997(m, o)
	a = m.M
	F = by
	goto u
Y:
	as = 9221120237041090560
	goto Z
i:
	G = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
aa:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ay:
	bz = Fn9997(m, c)
	a = m.M
	G = bz
	goto v
ab:
	av = 9221120237041090560
	goto ac
j:
	H = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
ad:
	if base.F64_ge(g, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
az:
	bA = Fn9997(m, g)
	a = m.M
	H = bA
	goto w
ae:
	ay = 9221120237041090560
	goto af
k:
	I = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ag:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aA:
	bK = Fn9997(m, p)
	a = m.M
	I = bK
	goto x
ah:
	aC = 9221120237041090560
	goto ai
l:
	J = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
aj:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aB:
	bL = Fn9997(m, c)
	a = m.M
	J = bL
	goto y
ak:
	aF = 9221120237041090560
	goto al
m:
	K = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto z
am:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
aC:
	bM = Fn9997(m, i)
	a = m.M
	K = bM
	goto z
an:
	aI = 9221120237041090560
	goto ao
ap:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto aq
}
func Fn5432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aB, b, aC, aD, aE, d, aF, aG, aH, aI, F, aJ, G, aK, aL, aM int32
	var aN, u, aO, H, I, aP, aQ, v, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, w, a5, x, a6, a7, p, g, a8, y, a9 int32
	var J, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var c, bj, bk, z, bl, bm, bn, bo, K, L, q, N, bp, bq, br, bs int64
	var bt, bu, r, O, bv, bw, bx, P, Q, A, by, bz, bA, R, bB, bC int64
	var S, T, bD, bE, bF, bG, U, bH, bI, V, W, bJ, bK, j, X, bL int64
	var bM, bN, bO, bP, bQ, e, bR, bS, bT, bU, B, bV, bW, bX, bY, bZ int64
	var k, b0, b1, b2, b3, b4, b5, l, f, b6, b7, b8, b9, Y, ca, cb int64
	var Z, cc, cd, s, ce, cf, cg, ch, ci, cj, ck, cl, cm, aa, cn, co int64
	var cp, cq, cr, ab int64
	var ac, ad, cs, ae, af, ag, ah, ct, ai, aj, C, ak, al, am, an, ao float64
	var ap, aq, D, t, ar, n, as, at, cu, au, av, cv, h, aw, ax, o float64
	var i, ay, az, aA, E float64
	aB = m.G0
	b = aB - 2832
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+768)) < 131073 {
		goto k
	}
	Fn8678(m, b+768)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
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
	aE = 0
	d = Fn10114(m, aE, 3)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bk
	Fn10157(m, b+736, b+544, 316032, 4478712)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	bl = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bl
	if 1 < uint64(z+-1) {
		goto y
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+736))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) != 1 {
		goto b
	}
l:
	K = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	Fn10157(m, b+2816, b+512, 540408, 4478784)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	if 1 < uint64(q+-1) {
		goto z
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+736))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto c
	}
m:
	br = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bu
	Fn10157(m, b+2816, b+480, 316048, 4478856)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	O = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = r
	if 1 < uint64(r+-1) {
		goto A
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+736))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto d
	}
n:
	P = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	Fn10157(m, b+2816, b+448, 540416, 4478928)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = A
	by = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = by
	if 1 < uint64(A+-1) {
		goto B
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aj = float64(0)
	u = base.F64_gt(ai, aj) | base.F64_lt(ai, aj)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	C = base.F64_convert_i32_s(u)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = C
	ak = float64(0)
	if base.F64_gt(C, ak)|base.F64_lt(C, ak) != 0 {
		goto C
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	bB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bC
	S = 4692889487624110080
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	Fn9889(m, b+720, b+416, b+400)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
C:
	T = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(T+-1) {
		goto D
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+720))
	am = float64(0)
	H = base.F64_gt(al, am) | base.F64_lt(al, am)
	if H == 0 {
		goto e
	}
	if H != 0 {
		goto E
	}
	an = float64(1)
F:
	E = an
p:
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	x = a5 + d
	a6 = 2
	*(*uint8)(unsafe.Add(a, uint32(x)+32)) = uint8(a6)
	*(*float64)(unsafe.Add(a, uint32(x)+24)) = E
	g = x
q:
	a8 = 0
	y = *(*int32)(unsafe.Add(a, _consts[28]))
	a9 = Fn10113(m, y+4866, d)
	a = m.M
	J = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(a9)
	Fn10056(m, d)
	a = m.M
	ba = Fn10113(m, y+4868, a8)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_convert_i32_u(ba)
	Fn10056(m, d)
	a = m.M
	bb = Fn10113(m, y+4869, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(bb)
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cd
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	ce = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	Fn9881(m, b+2816, b+96, b+80)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cg
	bd = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if bd == 0 {
		goto G
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	Fn9166(m, b+2816, b+64, 96504, b+48, 4479432, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	Fn10157(m, b+2816, b+32, 96504, 4479504)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aa
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cn
	if base.I32_wrap_i64(aa) == 0 {
		goto H
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	Fn9166(m, b+2816, b+16, 314680, b, 4479576, 1)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
		m.G0 = b + 2832
		return
	}
a:
	return
b:
	Fn9120(m, b+2816, 2)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bo
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cs
	goto l
y:
	if z == 0 {
		goto b
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bn
	aG = Fn10003(m, b+528)
	a = m.M
	if aG != 0 {
		goto l
	}
	goto b
c:
	F = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	G = Fn10106(m, F, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ+G))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(G)
	goto m
z:
	if q == 0 {
		goto c
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bq
	aI = Fn10003(m, b+496)
	a = m.M
	if aI != 0 {
		goto m
	}
	goto c
d:
	Fn9120(m, b+2816, 2)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bx
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ct
	goto n
A:
	if r == 0 {
		goto d
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bw
	aL = Fn10003(m, b+464)
	a = m.M
	if aL != 0 {
		goto n
	}
	goto d
B:
	if base.B2i32(A == 0) != 0 {
		u = 0
		goto o
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bA
	aN = Fn10003(m, b+432)
	a = m.M
	u = aN
	goto o
r:
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	p = a7 + d
	*(*uint8)(unsafe.Add(a, uint32(p)+32)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = i
	if uint32(base.I32_wrap_i64(f)) < 3 {
		g = p
		goto q
	}
	Fn10056(m, d)
	a = m.M
	g = p
	goto q
e:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bG
	Fn10157(m, b+672, b+368, 316056, 4479000)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(U+-1) {
		goto I
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aq = float64(0)
	v = base.F64_gt(ap, aq) | base.F64_lt(ap, aq)
J:
	if v == 0 {
		goto s
	}
	X = 2
	t = base.F64_convert_i32_s(v)
K:
	ar = float64(0)
	if base.F64_gt(t, ar)|base.F64_lt(t, ar) != 1 {
		goto f
	}
	e = X
	n = t
t:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	if 1 < uint64(e+-1) {
		goto L
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+656))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		goto g
	}
	f = e
	i = n
u:
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = f
	if 1 < uint64(f+-1) {
		goto M
	}
	ay = float64(0)
	if base.F64_gt(i, ay)|base.F64_lt(i, ay) != 1 {
		goto h
	}
	goto r
D:
	if T == 0 {
		goto e
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	I = Fn10003(m, b+384)
	a = m.M
	if I == 0 {
		goto e
	}
	if I != 0 {
		goto N
	}
	ao = float64(1)
O:
	E = ao
	goto p
E:
	an = float64(0)
	goto F
N:
	ao = float64(0)
	goto O
f:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bO
	Fn10157(m, b+656, b+288, 540464, 4479072)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bQ
	aU = Fn10129(m, b+272, 540480, 5)
	a = m.M
	e = 2
	n = base.F64_convert_i32_s(aU)
	goto t
P:
	if j == 0 {
		goto f
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bM
	aS = Fn10003(m, b+304)
	a = m.M
	if aS != 0 {
		e = j
		n = D
		goto t
	}
	goto f
s:
	V = 4692889625063063552
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = W
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	Fn9889(m, b+2816, b+336, b+320)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = D
	if 1 < uint64(j+-1) {
		goto P
	}
	X = j
	t = D
	goto K
I:
	if U == 0 {
		goto s
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bI
	aQ = Fn10003(m, b+352)
	a = m.M
	v = aQ
	goto J
g:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bU
	Fn10157(m, b+2816, b+240, 540496, 4479144)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cu
	if 1 < uint64(B+-1) {
		goto Q
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+640))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto i
	}
v:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bZ
	Fn10157(m, b+2816, b+208, 540512, 4479216)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = h
	if 1 < uint64(k+-1) {
		goto R
	}
	aw = float64(0)
	if base.F64_gt(h, aw)|base.F64_lt(h, aw) == 1 {
		goto w
	}
	l = k
	o = h
j:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = o
	f = l
	i = o
	goto u
L:
	if e == 0 {
		goto g
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	aV = Fn10003(m, b+256)
	a = m.M
	if aV != 0 {
		f = e
		i = n
		goto u
	}
	goto g
i:
	Fn9120(m, b+2816, 2)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bX
	cv = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cv
	goto v
Q:
	if B == 0 {
		goto i
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bW
	aX = Fn10003(m, b+224)
	a = m.M
	if aX != 0 {
		goto v
	}
	goto i
w:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	Fn10157(m, b+624, b+176, 540528, 4479288)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b5
	a1 = Fn10129(m, b+160, 540536, 4)
	a = m.M
	if a1 != 0 {
		goto S
	}
	ax = float64(1)
T:
	l = 2
	o = ax
	goto j
R:
	if k == 0 {
		l = 0
		o = h
		goto j
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b1
	aZ = Fn10003(m, b+192)
	a = m.M
	if aZ == 0 {
		l = k
		o = h
		goto j
	}
	goto w
S:
	ax = float64(0)
	goto T
h:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b9
	Fn10157(m, b+640, b+128, 540544, 4479360)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(Y+-1) {
		goto U
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aA = float64(0)
	w = base.F64_gt(az, aA) | base.F64_lt(az, aA)
x:
	E = base.F64_convert_i32_s(w)
	goto p
M:
	if f == 0 {
		goto h
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b7
	a2 = Fn10003(m, b+144)
	a = m.M
	if a2 != 0 {
		goto r
	}
	goto h
U:
	if base.B2i32(Y == 0) != 0 {
		w = 0
		goto x
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cb
	a4 = Fn10003(m, b+112)
	a = m.M
	w = a4
	goto x
H:
	Fn10017(m, 42, 96824)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, as, at, r, au, av, h, s, A, B, k, C, aw, ax, ay int64
	var az, aA, D, aB, aC, aD, aE, aF, aG, aH, E, e, F, G, aI, aJ int64
	var aK, aL, H, aM, aN, aO, aP, aQ, aR, aS, aT, I, J, aU, aV, l int64
	var aW, K, L, aX, aY, aZ, a0, a1, a2, n, a3, a4, a5, a6, a7, a8 int64
	var N, a9, ba, O, P, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, o, bp, bq, br, bs, bt, Q, f, R, S, bu, bv, bw int64
	var bx, by, T, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, U int64
	var bK, b, V, p, t, bL, W, bM, bN, bO, q, bP, bQ, u, bR, X int32
	var bS, bT, Y, bU, bV, bW, Z, v, aa, bX, ab, ac, ad, bY, w, bZ int32
	var b0, x, y, b1, i, z, b2, b3, b4, ae, b5, b6, b7, b8, b9, ca int32
	var cb, af, cc, cd, ce, ag, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, ah, d, ai, cq, cr, j, cs, aj, ct, ak, al, cu, cv int32
	var cw, cx, cy, am, an, ao, ap, cz, aq, ar, cA, cB, cC, cD, cE float64
	_ = bQ
	c = 0
	bK = m.G0
	b = bK - 976
	m.G0 = b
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
	V = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if V != 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= t {
		goto p
	}
	r = -2251799813685248
q:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	u = t
h:
	au = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = av
	if u < 2 {
		s = -2251799813685248
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	h = *(*int64)(unsafe.Add(a, uint32(l1+bR)+176))
	if 18444492273895866367 < uint64(h) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
j:
	A = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = bT + p
	cw = *(*float64)(unsafe.Add(a, uint32(Y)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	C = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	aw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	Fn9876(m, b+768, b+608, b+592, b+576, b+560)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	Fn9115(m, b+896, b+544)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = D
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bW != 1 {
		x = bS
		y = p
		goto s
	}
	Z = p
t:
	v = l1 + 64
u:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aa
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bX == aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if aB == 38 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
x:
	w = v
y:
	aC = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aD
	bZ = *(*int32)(unsafe.Add(a, _consts[7]))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if b0 == 1 {
		goto u
	}
	x = bZ
	y = Z
s:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	Fn9150(m, b+864, b+528, b+512, x)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+896))
	z = i + base.I32_trunc_sat_f64_u(cy)
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(b2) < 3 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 2 < uint32(b3) {
		goto A
	}
z:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E
b:
	G = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(G+-1) {
		goto B
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+736))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto k
	}
l:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = bF
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	bG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = bH
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = y
	j = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if j == 0 {
		goto d
	}
	cs = 0
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	if aj == cs {
		goto d
	}
	if uint32(j) < uint32(aj) {
		goto C
	}
	ct = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = int32(uint32(j) >> 5)
	al = ct + ak&134217472 + ak&224
	bI = *(*int64)(unsafe.Add(a, uint32(al)))
	bJ = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if bI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(bJ^-1) == 0 {
		goto d
	}
C:
	cu = *(*int32)(unsafe.Add(a, _consts[10]))
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(j)>>9)))) = uint8(cv)
d:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
e:
	m.G0 = b + 976
	return
o:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = at
	if V != 1 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	Z = bN
	goto t
p:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	g = *(*int64)(unsafe.Add(a, uint32(l1+bL)+168))
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = g
		u = t
		goto h
	}
	if g&4398046511104 == 0 {
		r = g
		goto q
	}
	W = b + 784
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	u = bM
	goto h
D:
	bO = m.G0
	q = bO - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(q))) = 33554836
	bP = *(*int32)(unsafe.Add(a, _consts[11]))
	bQ = Fn9991(m, bP, 33554854, q)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto j
r:
	if h&4398046511104 == 0 {
		s = h
		goto i
	}
	X = b + 784
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	goto j
a:
	return
v:
	bY = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = bY
	goto x
w:
	cx = *(*float64)(unsafe.Add(a, uint32(v)))
	ab = base.I32_trunc_sat_f64_u(cx)
	if ab != 0 {
		goto E
	}
	ac = 2
F:
	*(*int32)(unsafe.Add(a, _consts[7])) = ac
	if ab != 0 {
		goto G
	}
	ad = l1 + 48
H:
	w = ad
	goto y
E:
	ac = 1
	goto F
G:
	ad = v
	goto H
A:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+b4)+16))
	if e == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(b)+744)) = F
		*(*int64)(unsafe.Add(a, uint32(b)+736)) = F
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		ae = b + 736
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
k:
	if x != 2 {
		goto I
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto e
B:
	if G == 0 {
		goto l
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aJ
	b5 = Fn10003(m, b+496)
	a = m.M
	if b5 == 0 {
		goto l
	}
	goto k
I:
	H = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(H+-1) {
		goto J
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto f
	}
K:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aP
	Fn10157(m, b+928, b+464, 262352, 4405416)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aR
	Fn6248(m, b+912, b+448)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aT
	Fn10157(m, b+784, b+432, 503448, 4405488)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	Fn6248(m, b+880, b+416)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	Fn10157(m, b+784, b+400, 149184, 4405560)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = l
	aW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aW
	if l == 0 {
		goto L
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+864))
	af = base.I32_trunc_sat_f64_u(cz)
	if l != 7 {
		goto m
	}
	if af != 0 {
		goto m
	}
L:
	Fn10017(m, 42, 97192)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
J:
	if H == 0 {
		goto f
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	b6 = Fn10003(m, b+480)
	a = m.M
	if b6 != 0 {
		goto K
	}
	goto f
m:
	cd = *(*int32)(unsafe.Add(a, _consts[28]))
	ce = Fn10113(m, cd+4468, y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ce)
	ag = base.I32_wrap_i64(l)
	if ag == 81 {
		goto M
	}
	if ag != 72 {
		goto N
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i+af)+12))
	if cf == 0 {
		goto O
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn10157(m, b+816, b+240, 97256, 4405848)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a2
	Fn9870(m, b+784, b+224, b+208, b+192)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
c:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+792))
	cA = *(*float64)(unsafe.Add(a, uint32(b)+784))
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	S = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn8869(m, b+832, b+64, b+48, b+32)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ah = 4
	Fn9120(m, b+784, ah)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bv
	cB = *(*float64)(unsafe.Add(a, uint32(b)+816))
	d = i + base.I32_trunc_sat_f64_u(cB)
	cC = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cC
	bw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bw)
	cD = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = cD
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cA
	bx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bx)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bt)
	cE = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cE
	by = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(by)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	if ai != 0 {
		goto P
	}
	cq = Fn10115(m, 513856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(cq)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	bz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	Fn9394(m, b+784, b+16, 2311368, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
Q:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	goto e
g:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o
	bp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	Fn9106(m, b+784, b+288, b+272, b+256)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto c
N:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	Fn10157(m, b+800, b+128, 97256, 6249120)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn9870(m, b+784, b+112, b+96, b+80)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto c
M:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a8
	Fn8778(m, b+704, b+384)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(N+-1) {
		goto R
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto n
	}
	goto g
O:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = n
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	Fn8733(m, b+784, b+176, b+160, b+144)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto c
n:
	O = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O
	Fn10157(m, b+816, b+352, 97256, 4405920)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	Fn9870(m, b+784, b+336, b+320, b+304)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto c
R:
	if N == 0 {
		goto g
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ba
	cj = Fn10003(m, b+368)
	a = m.M
	if cj == 0 {
		goto g
	}
	goto n
P:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ai)
	goto Q
}
func Fn7673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aj, a, ak, al, d, j, k, am, an, q, r, ao, ap, aq, ar, as int32
	var at, s, t, au, av, aw, l, ax, ay, n, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var f, g, u, aV, aW, aX int32
	var c, v, w, aY, aZ, a0, a1, a2, o, x, y, a3, a4, a5, a6, a7 int64
	var a8, z, a9, ba, A, B, e, C, D, E, bb, bc, bd, be, bf, bg int64
	var bh, bi, F, bj, bk, G, bl, bm, bn, bo, bp, bq, br, bs, bt, H int64
	var bu, bv, p, I, J, bw, bx, by, bz, bA, bB, h, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, K, bK, bL, L, N, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, i, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, O, cc, cd, ce, cf, cg, P, ch, ci, Q, R, S int64
	var T, U, cj, ck, cl, cm, cn, co, V, cp, cq, cr, cs, ct, W, X int64
	var cu, cv, cw, cx, cy, cz int64
	var cA, cB, Y, Z, aa, ab, ac, ad, ae, af, ag, cC, ah, ai, cD, cE float64
	aj = m.G0
	a = aj - 3248
	m.G0 = a
	if 33030144 <= uint32(a+1184) {
		goto i
	}
	ak = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ak-(a+1184)) < 131073 {
		goto i
	}
	Fn8678(m, a+1184)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
i:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	j = Fn10114(m, l1, 1)
	b = m.M
	k = d + j
	cA = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(k)+8)) = cA
	v = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto r
	}
	Fn10056(m, j)
	b = m.M
r:
	w = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if w == 0 {
		goto j
	}
	if w != 7 {
		goto s
	}
	cB = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cB) == 0 {
		goto j
	}
s:
	aY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aZ
	Fn10157(m, a+1168, a+880, 3152, 4384176)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = a1
	Fn10157(m, a+1136, a+864, 149184, 4384248)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = a2
	o = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = o
	Y = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	if o != 0 {
		y = o
		aa = Y
		goto t
	}
	if base.I32_trunc_sat_f64_u(Y) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 37
	q = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(q)
	r = d + q
	x = int64(*(*uint8)(unsafe.Add(b, uint32(r)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = x
	Z = *(*float64)(unsafe.Add(b, uint32(r)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = Z
	y = x
	aa = Z
t:
	if base.I32_wrap_i64(y) != 2 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		goto c
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a4
k:
	m.G0 = a + 3248
	return
a:
	return
b:
	cy = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cz
	goto k
d:
	aL = *(*int32)(unsafe.Add(b, uint32(a)+1144))
	if aL != 72 {
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = 1
	cD = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	aM = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(cD))))
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = base.F64_convert_i32_u(aM)
v:
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = 0
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = O
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if cc != O {
		goto w
	}
	cE = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	if base.F64_gt(cE, float64(0)) != 0 {
		goto l
	}
x:
	if n != 72 {
		goto y
	}
	aR = *(*int32)(unsafe.Add(b, uint32(d+l)+12))
	if aR == 0 {
		goto z
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = R
	Fn10157(m, a+1072, a+128, 111680, 4385904)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = T
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cm
	Fn9870(m, a+3232, a+112, a+96, a+80)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
m:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = b7
	goto d
e:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = i
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = i
	Fn9052(m, a+1120, a+464, a+448, a+432)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto m
n:
	Fn10017(m, 42, 97192)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96968)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = a8
	Fn9900(m, a+1104, a+848, a+832)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if 1 < uint64(z+-1) {
		goto A
	}
	ab = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto f
	}
o:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bi
	Fn9900(m, a+1088, a+704, a+688)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	if 1 < uint64(F+-1) {
		goto B
	}
	ad = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto g
	}
p:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bt
	Fn9889(m, a+976, a+608, a+592)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if 1 < uint64(H+-1) {
		goto C
	}
	af = *(*float64)(unsafe.Add(b, uint32(a)+976))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) != 1 {
		goto h
	}
	goto b
f:
	A = 4680779329116831744
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = B
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = e
	C = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = e
	Fn9127(m, a+3232, a+800, a+784, a+768)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = E
	bb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = D
	Fn9901(m, a+3232, a+752, a+736, a+720)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto o
A:
	if z == 0 {
		goto f
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ba
	ap = Fn10003(m, a+816)
	b = m.M
	if ap != 0 {
		goto o
	}
	goto f
g:
	s = 0
	t = Fn10106(m, s, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+t))) = s
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = base.F64_convert_i32_u(t)
	G = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = G
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bp
	Fn9901(m, a+3232, a+656, a+640, a+624)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto p
B:
	if F == 0 {
		goto g
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bk
	at = Fn10003(m, a+672)
	b = m.M
	if at != 0 {
		goto p
	}
	goto g
h:
	p = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	if p == 0 {
		goto n
	}
	cC = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	l = base.I32_trunc_sat_f64_u(cC)
	if p != 7 {
		goto D
	}
	if l == 0 {
		goto n
	}
D:
	ax = *(*int32)(unsafe.Add(b, _consts[28]))
	ay = Fn10113(m, ax+4356, j)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = base.F64_convert_i32_u(ay)
	n = base.I32_wrap_i64(p)
	if n == 81 {
		goto E
	}
	if n != 72 {
		goto F
	}
	az = *(*int32)(unsafe.Add(b, uint32(d+l)+12))
	if az == 0 {
		goto G
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = I
	Fn10157(m, a+1056, a+416, 129848, 4385760)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bB
	Fn9870(m, a+1120, a+400, a+384, a+368)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
H:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bH
	goto d
C:
	if H == 0 {
		goto h
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bv
	aw = Fn10003(m, a+576)
	b = m.M
	if aw != 0 {
		goto b
	}
	goto h
F:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bT
	Fn10157(m, a+1040, a+304, 129848, 6247608)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bZ
	Fn9870(m, a+3232, a+288, a+272, a+256)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = b1
	goto d
E:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bJ
	Fn8778(m, a+944, a+560)
	b = m.M
	K = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if 1 < uint64(K+-1) {
		goto I
	}
	ah = *(*float64)(unsafe.Add(b, uint32(a)+944))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto q
	}
	goto e
G:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = h
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = h
	Fn8724(m, a+1120, a+352, a+336, a+320)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto H
q:
	L = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = L
	Fn10157(m, a+1056, a+528, 129848, 4385832)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bR
	Fn9870(m, a+1120, a+512, a+496, a+480)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto m
I:
	if K == 0 {
		goto e
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bL
	aD = Fn10003(m, a+544)
	b = m.M
	if aD == 0 {
		goto e
	}
	goto q
u:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = b9
	Fn9872(m, a+3232, a+240)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cb
	goto v
l:
	P = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = P
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ci
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = Q
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = P
	Fn9878(m, l0, a+16, a)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto k
w:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cg
	aO = Fn10149(m, a+224, a+208)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 1 {
		goto x
	}
	goto l
y:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ct
	Fn10157(m, a+3232, a+192, 111680, 6247680)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = W
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cx
	Fn9870(m, a+3232, a+176, a+160, a+144)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
z:
	aU = int32(*(*uint8)(unsafe.Add(b, _consts[17])))
	f = Fn10049(m, aU, 72)
	b = m.M
	g = d + f
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = f + 16
	u = 0
	*(*int32)(unsafe.Add(b, uint32(g))) = u
	cn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = co
	Fn10109(m, f, u, a+64)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(g))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = base.F64_convert_i32_u(f)
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cr
	Fn9301(m, a+3232, a+48, a+32)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aJ, b, aK, aL, L, v, d, aM, N, aN, aO, e, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY int32
	var h, O, P, w, Q, R, q, aZ, a0, x, y, a1, S, a2, a3, a4 int64
	var a5, a6, T, a7, U, a8, a9, r, V, W, X, Y, ba, z, f, Z int64
	var aa, ab, bb, A, ac, ad, ae, bc, B, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, s, af, ag, ah, ai, bm, C, aj, ak, al, bn, D, am, an int64
	var ao, bo, E, bp, bq, br, bs, bt, bu, bv, bw, bx, t, ap, aq, ar int64
	var as, by, F, at, au, av, bz, G, aw, ax, ay, bA, H, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, u, az, aA, aB, aC, bK, I, aD, aE, aF int64
	var bL, J, aG, aH, aI, bM, K, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY int64
	var bZ, g, i, j, b0, b1, b2, b3, b4, k, c, b5, l, n, b6, o float64
	var b7, p float64
	aJ = m.G0
	b = aJ - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aK-(b+720)) < 131073 {
		goto n
	}
	Fn8678(m, b+720)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(O) != 0 {
		w = O
		goto A
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	w = P
A:
	Q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(Q) == 0 {
		goto B
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	q = Q
	g = bZ
C:
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	L = 5
	Fn9120(m, b+672, L)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = v + base.I32_trunc_sat_f64_u(b0)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(q)
	aM = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(y)
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681625403314405376
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = b1
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = i
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	if N != 0 {
		goto D
	}
	aN = Fn10115(m, 187408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aN)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	Fn9394(m, b+624, b+320, 2173848, b+304)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
E:
	e = v + l1
	b2 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b2
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a6
	T = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	Fn10157(m, b+624, b+288, 100248, 2800248)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b3
	U = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a8
	b4 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b4
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	Fn10157(m, b+624, b+272, 111736, 2800320)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	V = *(*int64)(unsafe.Add(a, uint32(b)+632))
	W = V + -1
	if 3 < uint64(W) {
		goto b
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto F
	}
	X = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(X) {
		goto G
	}
	Y = X
H:
	z = Y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	c = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Z = f + -1
	if 3 < uint64(Z) {
		goto c
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto I
	}
	aa = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aa) {
		goto J
	}
	ab = aa
K:
	A = ab
p:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	ac = y + -1
	if 3 < uint64(ac) {
		goto d
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto L
	}
	ad = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ad) {
		goto M
	}
	ae = ad
N:
	B = ae
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	Fn9895(m, b+624, b+256, b+240, b+224, 5, b+552)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bj
	b5 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b5
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn10157(m, b+624, b+208, 127936, 2800392)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	l = *(*float64)(unsafe.Add(a, uint32(b)+624))
	af = *(*int64)(unsafe.Add(a, uint32(b)+632))
	ag = af + -1
	if 3 < uint64(ag) {
		goto e
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto O
	}
	ah = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ah) {
		goto P
	}
	ai = ah
Q:
	C = ai
r:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	aj = f + -1
	if 3 < uint64(aj) {
		goto f
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto R
	}
	ak = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ak) {
		goto S
	}
	al = ak
T:
	D = al
s:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	am = w + -1
	if 3 < uint64(am) {
		goto g
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto g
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
t:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	Fn9895(m, b+624, b+192, b+176, b+160, 5, b+480)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b6
	bw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	Fn10157(m, b+624, b+144, 157488, 2800464)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto h
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto X
	}
	ar = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ar) {
		goto Y
	}
	as = ar
Z:
	F = as
u:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	at = f + -1
	if 3 < uint64(at) {
		goto i
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aa
	}
	au = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(au) {
		goto ab
	}
	av = au
ac:
	G = av
v:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674197200
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	aw = q + -1
	if 3 < uint64(aw) {
		goto j
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ad
	}
	ax = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ax) {
		goto ae
	}
	ay = ax
af:
	H = ay
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	Fn9895(m, b+624, b+128, b+112, b+96, 5, b+408)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	b7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b7
	bI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	Fn10157(m, b+624, b+80, 157584, 2800536)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	p = *(*float64)(unsafe.Add(a, uint32(b)+624))
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aA = az + -1
	if 3 < uint64(aA) {
		goto k
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ag
	}
	aB = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aB) {
		goto ah
	}
	aC = aB
ai:
	I = aC
x:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	aD = f + -1
	if 3 < uint64(aD) {
		goto l
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aj
	}
	aE = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aE) {
		goto ak
	}
	aF = aE
al:
	J = aF
y:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -536561674197104
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	aG = x + -1
	if 3 < uint64(aG) {
		goto m
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto am
	}
	aH = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aH) {
		goto an
	}
	aI = aH
ao:
	K = aI
z:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	Fn9895(m, b+624, b+64, b+48, b+32, 5, b+336)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto ap
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn10004(m, l0, b+16, b)
	a = m.M
aq:
	m.G0 = b + 2768
	return
a:
	return
B:
	R = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	q = R
	g = float64(0)
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	goto E
b:
	z = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
F:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
ar:
	ba = Fn9997(m, k)
	a = m.M
	z = ba
	goto o
G:
	Y = 9221120237041090560
	goto H
c:
	A = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
I:
	if base.F64_ge(c, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
as:
	bb = Fn9997(m, c)
	a = m.M
	A = bb
	goto p
J:
	ab = 9221120237041090560
	goto K
d:
	B = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
L:
	if base.F64_ge(j, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
at:
	bc = Fn9997(m, j)
	a = m.M
	B = bc
	goto q
M:
	ae = 9221120237041090560
	goto N
e:
	C = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
O:
	if base.F64_ge(l, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
au:
	bm = Fn9997(m, l)
	a = m.M
	C = bm
	goto r
P:
	ai = 9221120237041090560
	goto Q
f:
	D = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
R:
	if base.F64_ge(c, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
av:
	bn = Fn9997(m, c)
	a = m.M
	D = bn
	goto s
S:
	al = 9221120237041090560
	goto T
g:
	E = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
U:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
aw:
	bo = Fn9997(m, n)
	a = m.M
	E = bo
	goto t
V:
	ao = 9221120237041090560
	goto W
h:
	F = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
X:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
ax:
	by = Fn9997(m, o)
	a = m.M
	F = by
	goto u
Y:
	as = 9221120237041090560
	goto Z
i:
	G = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
aa:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ay:
	bz = Fn9997(m, c)
	a = m.M
	G = bz
	goto v
ab:
	av = 9221120237041090560
	goto ac
j:
	H = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
ad:
	if base.F64_ge(g, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
az:
	bA = Fn9997(m, g)
	a = m.M
	H = bA
	goto w
ae:
	ay = 9221120237041090560
	goto af
k:
	I = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ag:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aA:
	bK = Fn9997(m, p)
	a = m.M
	I = bK
	goto x
ah:
	aC = 9221120237041090560
	goto ai
l:
	J = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
aj:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aB:
	bL = Fn9997(m, c)
	a = m.M
	J = bL
	goto y
ak:
	aF = 9221120237041090560
	goto al
m:
	K = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto z
am:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
aC:
	bM = Fn9997(m, i)
	a = m.M
	K = bM
	goto z
an:
	aI = 9221120237041090560
	goto ao
ap:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto aq
}
func Fn7867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aJ, b, aK, aL, K, w, d, aM, L, aN, aO, e, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY int32
	var h, N, O, q, P, Q, r, aZ, a0, x, a1, R, a2, a3, a4, a5 int64
	var a6, S, a7, T, a8, a9, s, U, V, W, X, ba, y, f, Y, Z int64
	var aa, bb, z, ab, ac, ad, bc, A, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, t, ae, af, ag, ah, bm, B, ai, aj, ak, bn, C, al, am, an int64
	var ao, bo, D, bp, bq, br, bs, bt, bu, bv, bw, bx, u, ap, aq, ar int64
	var as, by, E, at, au, av, bz, F, aw, ax, ay, bA, G, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, v, az, aA, aB, aC, bK, H, aD, aE, aF int64
	var bL, I, aG, aH, aI, bM, J, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY int64
	var bZ, g, i, j, b0, b1, b2, b3, b4, k, c, b5, l, n, b6, o float64
	var b7, p float64
	aJ = m.G0
	b = aJ - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aK-(b+720)) < 131073 {
		goto n
	}
	Fn8678(m, b+720)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(N) != 0 {
		q = N
		goto A
	}
	O = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	q = O
A:
	P = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(P) == 0 {
		goto B
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	r = P
	g = bZ
C:
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	K = 5
	Fn9120(m, b+672, K)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = w + base.I32_trunc_sat_f64_u(b0)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(r)
	aM = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681838158814380032
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = b1
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = i
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[45])))
	if L != 0 {
		goto D
	}
	aN = Fn10115(m, 183344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aN)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	Fn9394(m, b+624, b+320, 2169672, b+304)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
E:
	e = w + l1
	b2 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b2
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a6
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	Fn10157(m, b+624, b+288, 103344, 2783688)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b3
	T = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a8
	b4 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b4
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	Fn10157(m, b+624, b+272, 127936, 2783760)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	U = *(*int64)(unsafe.Add(a, uint32(b)+632))
	V = U + -1
	if 3 < uint64(V) {
		goto b
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	y = X
o:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	c = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Y = f + -1
	if 3 < uint64(Y) {
		goto c
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto I
	}
	Z = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Z) {
		goto J
	}
	aa = Z
K:
	z = aa
p:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = z
	ab = q + -1
	if 3 < uint64(ab) {
		goto d
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto L
	}
	ac = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ac) {
		goto M
	}
	ad = ac
N:
	A = ad
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	Fn9895(m, b+624, b+256, b+240, b+224, 5, b+552)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bj
	b5 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b5
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn10157(m, b+624, b+208, 135176, 2783832)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	l = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+632))
	af = ae + -1
	if 3 < uint64(af) {
		goto e
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto O
	}
	ag = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ag) {
		goto P
	}
	ah = ag
Q:
	B = ah
r:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	ai = f + -1
	if 3 < uint64(ai) {
		goto f
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto R
	}
	aj = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aj) {
		goto S
	}
	ak = aj
T:
	C = ak
s:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674219512
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	am = al + -1
	if 3 < uint64(am) {
		goto g
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto U
	}
	an = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(an) {
		goto V
	}
	ao = an
W:
	D = ao
t:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	Fn9895(m, b+624, b+192, b+176, b+160, 5, b+480)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b6
	bw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	Fn10157(m, b+624, b+144, 158320, 2783904)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto h
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto X
	}
	ar = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ar) {
		goto Y
	}
	as = ar
Z:
	E = as
u:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	at = f + -1
	if 3 < uint64(at) {
		goto i
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aa
	}
	au = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(au) {
		goto ab
	}
	av = au
ac:
	F = av
v:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674196368
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	aw = r + -1
	if 3 < uint64(aw) {
		goto j
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ad
	}
	ax = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ax) {
		goto ae
	}
	ay = ax
af:
	G = ay
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	Fn9895(m, b+624, b+128, b+112, b+96, 5, b+408)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	b7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b7
	bI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	Fn10157(m, b+624, b+80, 127960, 2783976)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	p = *(*float64)(unsafe.Add(a, uint32(b)+624))
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aA = az + -1
	if 3 < uint64(aA) {
		goto k
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ag
	}
	aB = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aB) {
		goto ah
	}
	aC = aB
ai:
	H = aC
x:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	aD = f + -1
	if 3 < uint64(aD) {
		goto l
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aj
	}
	aE = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aE) {
		goto ak
	}
	aF = aE
al:
	I = aF
y:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -536561674226728
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	aG = x + -1
	if 3 < uint64(aG) {
		goto m
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto am
	}
	aH = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aH) {
		goto an
	}
	aI = aH
ao:
	J = aI
z:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	Fn9895(m, b+624, b+64, b+48, b+32, 5, b+336)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto ap
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn10004(m, l0, b+16, b)
	a = m.M
aq:
	m.G0 = b + 2768
	return
a:
	return
B:
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	r = Q
	g = float64(0)
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(L)
	goto E
b:
	y = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
F:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
ar:
	ba = Fn9997(m, k)
	a = m.M
	y = ba
	goto o
G:
	X = 9221120237041090560
	goto H
c:
	z = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
I:
	if base.F64_ge(c, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
as:
	bb = Fn9997(m, c)
	a = m.M
	z = bb
	goto p
J:
	aa = 9221120237041090560
	goto K
d:
	A = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
L:
	if base.F64_ge(j, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
at:
	bc = Fn9997(m, j)
	a = m.M
	A = bc
	goto q
M:
	ad = 9221120237041090560
	goto N
e:
	B = ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
O:
	if base.F64_ge(l, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
au:
	bm = Fn9997(m, l)
	a = m.M
	B = bm
	goto r
P:
	ah = 9221120237041090560
	goto Q
f:
	C = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
R:
	if base.F64_ge(c, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
av:
	bn = Fn9997(m, c)
	a = m.M
	C = bn
	goto s
S:
	ak = 9221120237041090560
	goto T
g:
	D = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
U:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
aw:
	bo = Fn9997(m, n)
	a = m.M
	D = bo
	goto t
V:
	ao = 9221120237041090560
	goto W
h:
	E = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
X:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
ax:
	by = Fn9997(m, o)
	a = m.M
	E = by
	goto u
Y:
	as = 9221120237041090560
	goto Z
i:
	F = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
aa:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ay:
	bz = Fn9997(m, c)
	a = m.M
	F = bz
	goto v
ab:
	av = 9221120237041090560
	goto ac
j:
	G = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
ad:
	if base.F64_ge(g, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
az:
	bA = Fn9997(m, g)
	a = m.M
	G = bA
	goto w
ae:
	ay = 9221120237041090560
	goto af
k:
	H = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ag:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aA:
	bK = Fn9997(m, p)
	a = m.M
	H = bK
	goto x
ah:
	aC = 9221120237041090560
	goto ai
l:
	I = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
aj:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aB:
	bL = Fn9997(m, c)
	a = m.M
	I = bL
	goto y
ak:
	aF = 9221120237041090560
	goto al
m:
	J = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto z
am:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
aC:
	bM = Fn9997(m, i)
	a = m.M
	J = bM
	goto z
an:
	aI = 9221120237041090560
	goto ao
ap:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto aq
}
func Fn7880(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var ag, a, ah, ai, aj, k, r, e, ak, l, s, p, al, am, an, t int32
	var ao, ap, aq, ar, n, as, u, f, at, au, av, v, aw, ax, ay, az int32
	var aA, w, g, aB, aC, aD, x, aE, aF, aG, aH, aI, aJ, aK, aL, y int32
	var aM, aN, q, aO, aP, aQ int32
	var c, aR, aS, h, z, aT, aU, A, B, C, aV, aW, aX, aY, D, E int64
	var aZ, F, a0, a1, a2, a3, a4, i, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, G, H, bn, I, bo, bp int64
	var bq, J, br, bs, j, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, K, L, bJ, N, bK, bL, bM, bN, bO, O, bP int64
	var bQ, P, bR, bS, Q, bT, bU, R, S, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, T, U, b3, b4, b5, b6, b7, b8, b9, V, W, ca, cb, cc, cd int64
	var ce, cf, X, Y, cg, ch, ci, cj, o, ck, cl, cm, cn int64
	var co, Z, aa, d, cp, ab, ac, ad, ae, cq, cr, cs, af, ct, cu float64
	_ = as
	ag = m.G0
	a = ag - 3008
	m.G0 = a
	if 33030144 <= uint32(a+960) {
		goto m
	}
	ah = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ah-(a+960)) < 131073 {
		goto m
	}
	Fn8678(m, a+960)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	aR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	aj = 0
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	co = *(*float64)(unsafe.Add(b, uint32(a)+944))
	r = base.I32_trunc_sat_f64_u(co)
	e = k + r
	ak = *(*int32)(unsafe.Add(b, uint32(e)))
	Z = base.F64_add(base.F64_convert_i32_u(ak), float64(-1))
	if base.F64_ge(Z, float64(0)) == aj {
		goto n
	}
	aa = base.F64_convert_i32_u(r)
	d = Z
x:
	l = *(*int32)(unsafe.Add(b, uint32(a)+936))
	if l != 72 {
		goto y
	}
	cp = *(*float64)(unsafe.Add(b, uint32(a)+928))
	s = base.I32_trunc_sat_f64_u(cp)
	p = k + s
	al = *(*int32)(unsafe.Add(b, uint32(p)))
	if al == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if am == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(b, uint32(p)+4))
	h = *(*int64)(unsafe.Add(b, uint32(k+an)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = h
d:
	E = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = E
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aZ
	if base.I32_wrap_i64(E) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(s)
	F = 72
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = F
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a0
	Fn9424(m, a+896, a+528, 0)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
A:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = a2
o:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a4
	ar = Fn10129(m, a+512, 127592, 1)
	b = m.M
	if ar != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = d
	n = *(*int32)(unsafe.Add(b, uint32(a)+952))
	as = base.B2i32(n != 72)
	if n != 72 {
		goto B
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	f = base.I32_trunc_sat_f64_u(d)
C:
	if 2147483646 < uint32(f) {
		goto q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(at) <= uint32(f) {
		goto e
	}
	au = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if uint32(au) <= uint32(f) {
		goto e
	}
	av = *(*int32)(unsafe.Add(b, uint32(e)+4))
	i = *(*int64)(unsafe.Add(b, uint32(k+av+f<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = i
f:
	H = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = H
	bn = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bn
	if base.I32_wrap_i64(H) != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = aa
	I = 72
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = I
	bo = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bo
	Fn9424(m, a+880, a+400, f)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
E:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bq
g:
	J = *(*int64)(unsafe.Add(b, uint32(a)+904))
	if 1 < uint64(J+-1) {
		goto F
	}
	ab = *(*float64)(unsafe.Add(b, uint32(a)+896))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto r
	}
b:
	af = base.F64_add(d, float64(-1))
	if base.F64_ge(af, float64(0)) != 0 {
		d = af
		goto x
	}
n:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_convert_i32_u(l1)
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = T
	U = 1
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = U
	y = k + l1
	b3 = int64(*(*uint8)(unsafe.Add(b, uint32(y)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = b3
	ct = *(*float64)(unsafe.Add(b, uint32(y)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = ct
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = U
	Fn9878(m, a+672, a+144, a+128)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b7
	aN = Fn10129(m, a+112, 127592, 1)
	b = m.M
	if aN == 0 {
		goto G
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = b9
H:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = o
	ck = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	cm = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a))) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cn
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		m.G0 = a + 3008
		return
	}
a:
	return
c:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = D
	goto d
y:
	if l&-129 != 67 {
		goto I
	}
	z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = z
	aT = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aU
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = z
	Fn9060(m, a+912, a+560, a+544)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto o
z:
	if h&4398046511104 != 0 {
		t = a + 800
		*(*int64)(unsafe.Add(b, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
I:
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = B
	C = 1
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = C
	aV = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = C
	Fn9878(m, a+800, a+592, a+576)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aY
	goto o
e:
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = G
	goto f
B:
	if n&-129 != 67 {
		goto J
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = be
	Fn9060(m, a+800, a+464, a+448)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bg
	goto g
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto K
	}
	u = 0
L:
	f = u
	goto C
K:
	u = -1
	goto L
q:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a8
	Fn9878(m, a+800, a+432, a+416)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ba
	goto g
D:
	if i&4398046511104 != 0 {
		v = a + 800
		*(*int64)(unsafe.Add(b, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
J:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bk
	Fn9878(m, a+800, a+496, a+480)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bm
	goto g
r:
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = d
	if n != 72 {
		goto M
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto s
	}
	g = base.I32_trunc_sat_f64_u(d)
N:
	if 2147483646 < uint32(g) {
		goto t
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(aB) <= uint32(g) {
		goto h
	}
	aC = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if uint32(aC) <= uint32(g) {
		goto h
	}
	aD = *(*int32)(unsafe.Add(b, uint32(e)+4))
	j = *(*int64)(unsafe.Add(b, uint32(k+aD+g<<3)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = j
i:
	L = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = L
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bJ
	if base.I32_wrap_i64(L) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = aa
	N = 72
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = N
	bK = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bK
	Fn9424(m, a+848, a+272, g)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
P:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bM
j:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bO
	O = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if 1 < uint64(O+-1) {
		goto Q
	}
	ad = *(*float64)(unsafe.Add(b, uint32(a)+928))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto u
	}
v:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = 0
w:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b2
	Fn9558(m, a+928, a+176, a+160)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
F:
	if J == 0 {
		goto b
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bs
	aA = Fn10003(m, a+384)
	b = m.M
	if aA == 0 {
		goto b
	}
	goto r
h:
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = K
	goto i
M:
	if n&-129 != 67 {
		goto R
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bA
	Fn9060(m, a+800, a+336, a+320)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bC
	goto j
s:
	if base.F64_gt(d, float64(0)) != 0 {
		goto S
	}
	w = 0
T:
	g = w
	goto N
S:
	w = -1
	goto T
t:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bw
	Fn9878(m, a+864, a+304, a+288)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto j
O:
	if j&4398046511104 != 0 {
		x = a + 800
		*(*int64)(unsafe.Add(b, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
R:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bG
	Fn9878(m, a+800, a+368, a+352)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bI
	goto j
u:
	if l < 6 {
		goto k
	}
	cq = *(*float64)(unsafe.Add(b, uint32(a)+928))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cq) == 0) != 0 {
		goto k
	}
	if l|128 == 195 {
		goto k
	}
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = P
	bR = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bS
	Q = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = P
	Fn9293(m, a+816, a+240, a+224)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
U:
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = R
	S = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = R
	bV = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bW
	Fn9233(m, a+832, a+208, a+192)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if bX != 1 {
		goto w
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if bY != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 1
	cr = *(*float64)(unsafe.Add(b, uint32(a)+848))
	cs = *(*float64)(unsafe.Add(b, uint32(a)+832))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = base.F64_add(cr, cs)
	goto b
Q:
	if O == 0 {
		goto v
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bQ
	aI = Fn10003(m, a+256)
	b = m.M
	if aI == 0 {
		goto v
	}
	goto u
k:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bU
	goto U
G:
	q = *(*int32)(unsafe.Add(b, uint32(a)+936))
	if q < 6 {
		goto l
	}
	cu = *(*float64)(unsafe.Add(b, uint32(a)+928))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cu) == 0) != 0 {
		goto l
	}
	if q|128 == 195 {
		goto l
	}
	V = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = W
	ca = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = W
	Fn9293(m, a+800, a+96, a+80)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cd
V:
	X = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Y
	cg = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ch
	Fn9233(m, a+800, a+64, a+48)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cj
	goto H
l:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cf
	goto V
}
func Fn8419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ac, a, ad, ae, v, d, f, af, g, q, ag, w, x, y, ah, z int32
	var h, ai, i, r, aj, A, B, C, ak, al, am, an, ao, s, ap, aq int32
	var ar, j, as, at, au, av, aw, ax, ay, e, az, aA, aB, aC, t, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, u, aP, aQ, aR, aS int32
	var aT int32
	var c, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, D, a4, a5, a6, E int64
	var F, a7, a8, G, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, H, I int64
	var bj, J, k, bk, bl, bm, l, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, K, L, n, bG, bH, bI int64
	var bJ, bK, N, O, P, Q, bL, bM, bN, bO, bP, R, S, bQ, bR, bS int64
	var bT, o, T, bU, bV, bW, p, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, U, cb, cc, V, cd, ce, W, X, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, cu, cv, cw, Y, cx, cy, Z, aa, ab, cz, cA float64
	var cB float64
	ac = m.G0
	a = ac - 3280
	m.G0 = a
	if 33030144 <= uint32(a+1232) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ad-(a+1232)) < 131073 {
		goto c
	}
	Fn8678(m, a+1232)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	v = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	cp = *(*float64)(unsafe.Add(b, uint32(l2)))
	aU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if aU == 7 {
		goto i
	}
	f = v
j:
	if f == 0 {
		g = v
		goto k
	}
	af = int32(*(*uint16)(unsafe.Add(b, uint32(d+f)+6)))
	g = af
k:
	if g == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(d+g<<2&28)+uint32(_consts[46])))
	if int32(uint32(q)>>16) != g {
		goto d
	}
	ag = *(*int32)(unsafe.Add(b, uint32(d+f)+12))
	w = d + ag
	x = q & 65535
	y = x << 3
	aV = int64(*(*uint8)(unsafe.Add(b, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aV
	cq = *(*float64)(unsafe.Add(b, uint32(w+y+q&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = cq
l:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aZ
	z = 0
	cr = *(*float64)(unsafe.Add(b, uint32(l2)))
	a0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if a0 == 7 {
		goto m
	}
	h = z
n:
	if h == 0 {
		i = z
		goto o
	}
	ai = int32(*(*uint16)(unsafe.Add(b, uint32(d+h)+6)))
	i = ai
o:
	if i == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(d+i<<2&28)+uint32(_consts[47])))
	if int32(uint32(r)>>16) != i {
		goto e
	}
	aj = *(*int32)(unsafe.Add(b, uint32(d+h)+12))
	A = d + aj
	B = r & 65535
	C = B << 3
	a1 = int64(*(*uint8)(unsafe.Add(b, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = a1
	cs = *(*float64)(unsafe.Add(b, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = cs
p:
	D = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = D
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = a4
	if base.I32_wrap_i64(D) != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = 1
	ct = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	al = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(ct))))
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = base.F64_convert_i32_u(al)
	s = a + 1168
f:
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 1
	cu = *(*float64)(unsafe.Add(b, uint32(s)))
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_add(cu, float64(-1))
r:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = be
	Fn9878(m, a+1216, a+720, a+704)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bg
	Fn10157(m, a+1200, a+688, 97528, 4246872)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bi
	ar = Fn10129(m, a+672, 102696, 19)
	b = m.M
	if ar == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = 37
	H = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = I
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = base.F64_convert_i32_u(l1)
	j = d + l1
	bj = int64(*(*uint8)(unsafe.Add(b, uint32(j)+208)))
	cv = *(*float64)(unsafe.Add(b, uint32(j)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bj
	Fn10157(m, a+1136, a+656, 133880, 4246944)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = int64(*(*uint8)(unsafe.Add(b, uint32(j)+80)))
	cw = *(*float64)(unsafe.Add(b, uint32(j)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = cw
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = k
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bm
	Fn9870(m, a+1072, a+640, a+624, a+608)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = l
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bs
	Fn9876(m, a+1056, a+592, a+576, a+560, a+544)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(b, uint32(a)+1192))
	if av == 0 {
		goto t
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bw
	Fn9166(m, a+992, a+528, 133880, a+512, 4247016, 1)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	cn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = co
	m.G0 = a + 3280
	return
a:
	return
i:
	f = base.I32_trunc_sat_f64_u(cp)
	goto j
d:
	aW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aX
	Fn9162(m, a+992, a+816, 469752, 4246728)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto l
m:
	h = base.I32_trunc_sat_f64_u(cr)
	goto n
e:
	a2 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = a3
	Fn9162(m, a+992, a+800, 469752, 4246800)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto p
q:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = a6
	Fn9872(m, a+1168, a+784)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if base.I32_wrap_i64(E) != 4 {
		goto u
	}
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = F
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = a8
	G = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = F
	Fn9070(m, a+1152, 1, a+752, a+736)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto r
u:
	if E == 1 {
		s = a + 1168
		goto f
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ba
	Fn9067(m, a+992, a+768)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = a + 992
	goto f
v:
	Fn10017(m, 42, 96824)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = by
	Fn10157(m, a+1184, a+496, 97528, 4247088)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bA
	ay = Fn10129(m, a+480, 99680, 19)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = 37
	Y = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = Y
	e = d + l1
	bB = int64(*(*uint8)(unsafe.Add(b, uint32(e)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bB
	cx = *(*float64)(unsafe.Add(b, uint32(e)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = cx
	if ay == 0 {
		goto w
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bD
	Fn10157(m, a+1136, a+464, 143416, 4247160)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(a)+1144))
	if aA != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 1
	cy = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	aB = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(cy))))
	Z = base.F64_convert_i32_u(aB)
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = Z
	ab = Z
y:
	t = base.F64_eq(ab, float64(1))
h:
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = base.F64_convert_i32_u(t)
	L = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = L
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = n
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = L
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bI
	Fn9870(m, a+992, a+432, a+416, a+400)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bK
	Fn10157(m, a+992, a+384, 143416, 4247232)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = O
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = P
	Q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = N
	Fn9878(m, a+992, a+368, a+352)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = Y
	bN = int64(*(*uint8)(unsafe.Add(b, uint32(e)+208)))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bN
	cz = *(*float64)(unsafe.Add(b, uint32(e)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = cz
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bP
	Fn10157(m, a+1104, a+336, 143416, 4247304)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = R
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = R
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bR
	Fn9878(m, a+1088, a+320, a+304)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bT
	Fn10157(m, a+1072, a+288, 127168, 4247376)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cA = *(*float64)(unsafe.Add(b, uint32(e)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = cA
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = o
	T = int64(*(*uint8)(unsafe.Add(b, uint32(e)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = o
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bW
	Fn9870(m, a+1024, a+272, a+256, a+240)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = p
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = b2
	Fn9876(m, a+1008, a+224, a+208, a+192, a+176)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(b, uint32(a)+1160))
	if aL == 0 {
		goto v
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = b6
	Fn9166(m, a+992, a+160, 127168, a+144, 4247448, 1)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
w:
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = b8
	Fn10157(m, a+1136, a+128, 469960, 4247520)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ca
	Fn10157(m, a+1104, a+112, 97528, 4247592)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(a)+1112))
	if u < 6 {
		goto b
	}
	cB = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if base.B2i32(u == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cB) == 0) != 0 {
		goto b
	}
	if u|128 == 195 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = U
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cc
	V = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = U
	Fn9293(m, a+1088, a+96, a+80)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
z:
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = W
	X = 4691818013542842368
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = W
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cg
	Fn9233(m, a+1072, a+64, a+48)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a))) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cm
	Fn9870(m, a+992, a+32, a+16, a)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto g
A:
	if base.I32_wrap_i64(K) != 1 {
		t = 0
		goto h
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(aa) == 1)
	goto h
x:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bF
	Fn9872(m, a+1120, a+448)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	K = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if K != 1 {
		goto A
	}
	ab = aa
	goto y
b:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ce
	goto z
}
func Fn9139(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, G, g, aI, aJ, aK, aL, aM, W, aN, aO, aP, aQ, X, i, Y int64
	var H, I, aR, aS, Z, aT, aU, aa, ab, aV, aW, aX, aY, aZ, a0, j int64
	var a1, a2, a3, a4, ac, u, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, ad, bi, bj, bk, bl, ae, J, bm, bn, af, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var k, ag, ah, ai, l, aj, ak, al, bH, bI, bJ, bK, bL, bM int64
	var bN, b, K, L, bO, v, bP, bQ, am, f, w, x, N, O, h, r int32
	var an, d, y, P, bR, bS, bT, ao, bU, bV, bW, bX, bY, bZ, ap, o int32
	var b0, b1, b2, aq, b3, ar, z, as, b4, A, B, Q, at, au, av, aw int32
	var R, b5, b6, b7, b8, S, b9, ax, C, ca, ay, az, D, aA, cb, n int32
	var aB, cc, cd, ce, cf, T, U, p, E, cg, ch, ci, aC, cj, ck, cl int32
	var aD, cm, aE int32
	var cn, co, cp, cq, cr, cs, aF, aG, s, t, aH, F, e, V, ct, q float64
	_ = b9
	c = 0
	bN = m.G0
	b = bN - 704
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
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K&-129 == 67 {
		goto e
	}
	if K < 6 {
		goto e
	}
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(K == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cn) == 0) != 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto q
	}
	if G != 7 {
		goto E
	}
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(co) == 0 {
		goto q
	}
E:
	L = base.I32_wrap_i64(G)
	if uint32(L+-1) < 2 {
		goto r
	}
	if L == 195 {
		goto r
	}
	if L != 67 {
		goto F
	}
r:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	Fn8968(m, b+496, b+448, b+432, b+416)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
G:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aM
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	v = base.I32_wrap_i64(W)
	if v&-129 == 67 {
		goto f
	}
	if v < 6 {
		goto f
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cp) == 0) != 0 {
		goto f
	}
	if v != 33 {
		goto H
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	Fn8828(m, b+688, b+384)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
I:
	am = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	cq = *(*float64)(unsafe.Add(a, uint32(b)+688))
	w = f + base.I32_trunc_sat_f64_u(cq)
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	N = Fn10106(m, am, x)
	a = m.M
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(N)
	O = Fn10106(m, am, x)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(O)
	if x < 1 {
		goto g
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+656))
	h = f + base.I32_trunc_sat_f64_u(cr)
	r = *(*int32)(unsafe.Add(a, uint32(b)+664))
	an = 0
	d = an
	y = an
	P = f
J:
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bR) <= uint32(y) {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bS) <= uint32(y) {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int64)(unsafe.Add(a, uint32(P+bT)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
i:
	H = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	aR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	Fn9305(m, b+576, b+368, b+352)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if bV != 0 {
		goto L
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(cs) == 0 {
		n = d
		goto b
	}
L:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Z
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aa = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	Fn9303(m, b+592, b+336, b+320, -2091850227)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(ab+-1) {
		goto M
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto s
	}
	n = d
b:
	aB = y + 1
	if x == aB {
		goto N
	}
	d = n
	y = aB
	P = P + 8
	goto J
g:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	m.G0 = b + 704
	return
N:
	if n < 1 {
		goto g
	}
	T = f + O
	U = f + N
	p = 0
	E = f
O:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bG
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(cg) <= uint32(p) {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(ch) <= uint32(p) {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(U)+4))
	k = *(*int64)(unsafe.Add(a, uint32(E+ci)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
k:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ah
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(cj) <= uint32(p) {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(ck) <= uint32(p) {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(T)+4))
	l = *(*int64)(unsafe.Add(a, uint32(E+cl)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
m:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = al
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9304(m, b+688, b+32, b+16, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aE = p + 1
	if n != aE {
		p = aE
		E = E + 8
		goto O
	}
	goto g
e:
	Fn10017(m, 42, 4784)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 4816)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aL
	goto G
a:
	return
f:
	Fn10017(m, 42, 5040)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	Fn9310(m, b+688, b+400, 3)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto I
R:
	Fn10017(m, 42, 5072)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Y
	goto i
K:
	if i&4398046511104 != 0 {
		ao = b + 688
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
n:
	goto R
s:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if bY != 1 {
		goto S
	}
	if 80 < r {
		goto T
	}
	if r == 67 {
		goto t
	}
	if base.B2i32(r == 72) == 0 {
		goto u
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto v
	}
	o = base.I32_trunc_sat_f64_u(s)
U:
	if 2147483646 < uint32(o) {
		goto w
	}
	if base.F64_ne(s, base.F64_convert_i32_u(o)) != 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(b0) <= uint32(o) {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(b1) <= uint32(o) {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+b2+o<<3)))
	if j == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(j) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
p:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bj
W:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
c:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ae
	J = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	S = base.I32_wrap_i64(J)
	if S&-129 == 67 {
		goto n
	}
	if S < 6 {
		goto n
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.B2i32(S == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ct) == 0) != 0 {
		goto n
	}
	q = base.F64_convert_i32_s(d)
	b9 = base.B2i32(-1 < d)
	if -1 < d {
		C = d
		goto X
	}
	if base.F64_gt(q, float64(0)) != 0 {
		goto Y
	}
	ax = 0
Z:
	C = ax
X:
	if 2147483646 < uint32(C) {
		goto x
	}
	if base.F64_ne(q, base.F64_convert_i32_u(C)) != 0 {
		goto x
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	Fn10112(m, N, C, b+112)
	a = m.M
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = q
	ay = d + 1
	if -1 < d {
		D = d
		goto ab
	}
	if base.F64_gt(q, float64(0)) != 0 {
		goto ac
	}
	az = 0
ad:
	D = az
ab:
	if ay < d {
		goto ae
	}
	aA = ay
af:
	if 2147483646 < uint32(D) {
		goto y
	}
	if base.F64_ne(q, base.F64_convert_i32_u(D)) != 0 {
		goto y
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	Fn10112(m, O, D, b+48)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bw
ag:
	n = aA
	goto b
M:
	if ab == 0 {
		n = d
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	bX = Fn10003(m, b+304)
	a = m.M
	if bX == 0 {
		n = d
		goto b
	}
	goto s
o:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ad
	goto p
S:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	Fn9290(m, b+688, b+288, b+272)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bh
	goto c
u:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	Fn9290(m, b+688, b+192, b+176)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bb
	goto c
ah:
	t = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto z
	}
	z = base.I32_trunc_sat_f64_u(t)
ai:
	ac = 0
	aH = float64(0)
	if base.F64_ne(t, base.F64_convert_i32_u(z)) != 0 {
		u = ac
		V = aH
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if as != -1 {
		R = as
		goto B
	}
	F = float64(0)
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f+(b4-A)+-4)))
	if B < 0 {
		e = F
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < Q {
		goto aj
	}
	if B < A {
		e = F
		goto d
	}
	at = B - A
	if 0 <= at {
		au = at
		goto C
	}
	e = F
d:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto D
	}
	R = base.I32_trunc_sat_f64_s(e)
B:
	if uint32(R) <= uint32(z) {
		u = ac
		V = aH
		goto A
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+b5+z)+4)))
	u = 1
	V = base.F64_convert_i32_u(b6)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a5
	goto c
v:
	if base.F64_gt(s, float64(0)) != 0 {
		goto ak
	}
	ap = 0
al:
	o = ap
	goto U
t:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	Fn9060(m, b+544, b+256, b+240)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto c
T:
	if r == 81 {
		goto ah
	}
	if base.B2i32(r == 195) == 0 {
		goto u
	}
	goto t
ak:
	ap = -1
	goto al
w:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	Fn9290(m, b+528, b+224, b+208)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto W
V:
	if j&4398046511104 != 0 {
		aq = b + 688
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto p
z:
	if base.F64_gt(t, float64(0)) != 0 {
		goto am
	}
	ar = 0
an:
	z = ar
	goto ai
am:
	ar = -1
	goto an
C:
	e = base.F64_convert_i32_u(au)
	goto d
aj:
	if B < Q+A {
		e = F
		goto d
	}
	au = Q
	goto C
D:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ao
	}
	av = 2147483647
ap:
	if base.F64_ne(e, e) != 0 {
		goto aq
	}
	aw = av
ar:
	R = aw
	goto B
ao:
	av = -2147483648
	goto ap
aq:
	aw = 0
	goto ar
Y:
	ax = -1
	goto Z
x:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = q
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = af
	bo = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	bq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	Fn9292(m, b+688, b+160, b+144, b+128)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto aa
ac:
	az = -1
	goto ad
ae:
	aA = 2147483647
	goto af
y:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	Fn9292(m, b+688, b+96, b+80, b+64)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bE
	goto ag
j:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ag
	goto k
P:
	if k&4398046511104 != 0 {
		aC = b + 688
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
l:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aj
	goto m
Q:
	if l&4398046511104 != 0 {
		aD = b + 688
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
}
func Fn9430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cA, b, cB, cC, D, Z, aL, j, E, aa, aM, aN, aO, aP, r, ab int32
	var aQ, ac, aR, aS, aT, aU, F, ad, s, aV, aW, aX, ae, af, aY, aZ int32
	var a0, a1, a2, ag, a3, G, a4, cD, a5, ah, H, cE, a6, ai, a7, a8 int32
	var t, a9, ba, f, d, c, e, I, cF, aj, u, bb, bc, bd, be, J int32
	var bf, cG, cH, bg, bh, v, ak, cI, bi, cJ, bj, bk, cK, bl, K, cL int32
	var al, am, L, bm, bn, cM, N, an, O, cN, bo, w, bp, bq, cO, br int32
	var bs, cP, bt, ao, cQ, cR, bu, ap, bv, bw, x, bx, cS, cT, aq, ar int32
	var as, cU, by, cV, k, cW, bz, cX, cY, cZ, P, at, c0, c1, bA, bB int32
	var bC, bD, bE, l, c2, au, av, c3, bF, n, aw, bG, bH, Q, R, ax int32
	var c4, bI, S, ay, o, c5, c6, c7, c8, c9, y, bJ, T, az, da, bK int32
	var bL, bM, bN, db, aA, bO, bP, bQ, bR, bS, bT, bU, dc, bV, bW, bX int32
	var aB, dd, U, bY, de, bZ, b0, df, b1, b2, aC, dg, dh, di, dj, V int32
	var z, b3, dk, dl, dm, dn, do, b4, b5, aD, dp, dq, A, W, h, aE int32
	var b6, dr, ds, dt, du, dv, dw, b7, dx, aF, b8, aG, X, Y, dy, b9 int32
	var dz, ca, dA, dB, cb, dC, cc, cd, dD, ce, cf, dE, dF, dG, cg, dH int32
	var dI, dJ, dK, dL, B, p, ch, ci, dM, cj, ck, cl, dN, cm, cn, dO int32
	var co, cp, dP, dQ, dR, cq, dS, dT, aH, dU, dV, dW, aI, dX, dY, cr int32
	var dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, i, cs, ct, d8, d9, ea, eb, cu, cv, ec, ed, cw int64
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, cx, aJ int64
	var es, et, cy int64
	var g, aK, eu, C, q, ev, ew, cz float64
	_, _ = ds, dI
	cA = m.G0
	b = cA - 240
	m.G0 = b
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cB == 7 {
		goto v
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d5
	Fn9295(m, b+224, b+176)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l1))) = d7
v:
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = base.I32_wrap_i64(i)
	if D == 5 {
		f = 0
		goto i
	}
	Z = base.I32_trunc_sat_f64_u(g)
	aL = 2147483647
	if uint32(Z) < uint32(aL) {
		goto w
	}
	j = aL
x:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*int32)(unsafe.Add(a, uint32(E+Z)))
	if D != 67 {
		goto y
	}
	aM = 1
	aN = aa << (uint(aM) % 32)
	if aM <= aN {
		goto z
	}
	t = 374761393
g:
	a9 = (int32(uint32(t)>>15) ^ t) * -2048144777
	ba = (int32(uint32(a9)>>13) ^ a9) * -1028477379
	f = int32(uint32(ba)>>16) ^ ba
i:
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(aK)
	if d == 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + d
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if I != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aK
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = cF * 20
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bb = aj + u
	if D != 5 {
		goto B
	}
	if aj < 1 {
		goto a
	}
	bc = base.I32_trunc_sat_f64_u(g)
	bd = 2147483647
	if uint32(bc) < uint32(bd) {
		goto C
	}
	be = bd
D:
	J = u
E:
	bf = c + J
	cG = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	if cG != be {
		goto F
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bf+18))))
	if cH&255 == 5 {
		k = J
		goto d
	}
F:
	bg = J + 20
	if bg < bb {
		J = bg
		goto E
	}
a:
	eg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eh
	Fn9344(m, b+224, b+32)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(ev, float64(0)) != 0 {
		goto G
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = el
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	di = Fn9137(m, b+16, b, f, 10)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto c
	}
	B = dh
	p = di
j:
	ch = B + d
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cz = *(*float64)(unsafe.Add(a, uint32(l3)))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(ch)+6)))
	if dM != 0 {
		goto H
	}
	cj = B + ci + p*20
	*(*uint8)(unsafe.Add(a, uint32(cj)+17)) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(cj)+8)) = cz
I:
	if uint32(base.I32_wrap_i64(aJ)) < 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	dN = 0
	cm = *(*int32)(unsafe.Add(a, _consts[8]))
	if cm == dN {
		goto b
	}
	cn = int32(uint32(d) >> 4)
	if uint32(d) < uint32(cm) {
		goto J
	}
	dO = *(*int32)(unsafe.Add(a, _consts[9]))
	co = int32(uint32(d) >> 5)
	cp = dO + co&134217472 + co&224
	es = *(*int64)(unsafe.Add(a, uint32(cp)))
	et = *(*int64)(unsafe.Add(a, uint32(cp)+16))
	if es&(int64(1)<<(uint(base.I64_extend_i32_u(cn))%64))&(et^-1) == 0 {
		goto K
	}
J:
	dP = *(*int32)(unsafe.Add(a, _consts[10]))
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(d)>>9)))) = uint8(dQ)
K:
	dR = *(*int32)(unsafe.Add(a, _consts[48]))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(dR+cn))))
	if cq == 7 {
		goto b
	}
	if cq == 246 {
		goto b
	}
	dS = 7
	dT = *(*int32)(unsafe.Add(a, _consts[49]))
	aH = int32(uint32(d) >> 13)
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT+aH))))
	switch dU + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
b:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	m.G0 = b + 240
	return
c:
	return
w:
	j = Z
	goto x
y:
	ag = aa + j
	if aa < 4 {
		ah = 374761393
		H = j
		goto N
	}
	a3 = 374761393
	G = j
O:
	a4 = G + 4
	cD = *(*int32)(unsafe.Add(a, uint32(E+4+G)))
	a5 = base.I32_rotl(cD*-1028477379+a3, int32(17)) * 668265263
	if G+8 <= ag {
		a3 = a5
		G = a4
		goto O
	}
	ah = a5
	H = a4
N:
	if ag == H {
		ai = ah
		goto P
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E+H)+4))
	a6 = -1
	ai = base.I32_rotl(cE&int32(int64(a6<<(uint((ag-H)<<3)%32))^int64(a6))*-1028477379+ah, int32(17)) * 668265263
P:
	a7 = (int32(uint32(ai)>>15) ^ ai) * -2048144777
	a8 = (int32(uint32(a7)>>13) ^ a7) * -1028477379
	f = int32(uint32(a8)>>16) ^ a8
	goto i
z:
	aO = aN + j
	aP = 0
	r = j + 2
	ab = aP
	aQ = aP
	ac = 374761393
Q:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(E+r+2))))
	aS = int32(int64(aR&255<<(uint(ab)%32)) | int64(aQ))
	aT = ab + 8
	if aT != 32 {
		F = aT
		ad = aS
		s = ac
		goto R
	}
	aU = 0
	F = aU
	ad = aU
	s = base.I32_rotl(aS*-1028477379+ac, int32(17)) * 668265263
R:
	aV = int32(uint32(aR) >> 8)
	if aV == 0 {
		ae = F
		af = ad
		goto S
	}
	aW = int32(int64(aV<<(uint(F)%32)) | int64(ad))
	aX = F + 8
	if aX == 32 {
		goto T
	}
	ae = aX
	af = aW
S:
	if aO <= r {
		goto U
	}
	a0 = ae
	a1 = af
	a2 = s
V:
	r = r + 2
	ab = a0
	aQ = a1
	ac = a2
	goto Q
U:
	if ae == 0 {
		t = s
		goto g
	}
	t = base.I32_rotl(af*-1028477379+s, int32(17)) * 668265263
	goto g
T:
	aY = base.I32_rotl(aW*-1028477379+s, int32(17)) * 668265263
	aZ = 0
	if r < aO {
		a0 = aZ
		a1 = aZ
		a2 = aY
		goto V
	}
	t = aY
	goto g
k:
	Fn10017(m, 42, 50464)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 50408)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	z = V + -1
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if b3 != 0 {
		goto W
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c+dk+z*20+16))))
	if dl&2 != 0 {
		goto l
	}
	goto k
X:
	V = at + 1
	goto f
m:
	if aC != 0 {
		V = aC
		goto f
	}
	goto a
n:
	if base.F64_lt(q, float64(0)) != 0 {
		goto Y
	}
	b1 = 2147483647
Z:
	if base.F64_ne(q, q) != 0 {
		goto aa
	}
	b2 = b1
ab:
	aC = b2
	goto m
A:
	if D != 5 {
		goto ac
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bz == 0 {
		goto a
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[37]))
	cZ = *(*int32)(unsafe.Add(a, uint32(c+cY+I*24)+8))
	P = cZ + c + 17
	at = cX
ad:
	c0 = *(*int32)(unsafe.Add(a, uint32(P+-5)))
	if c0 != base.I32_trunc_sat_f64_u(g) {
		goto ae
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if c1&255 == 5 {
		goto X
	}
ae:
	bA = at + 1
	if bz != bA {
		P = P + 12
		at = bA
		goto ad
	}
	goto a
d:
	if k == 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-cW), float64(20)), float64(1))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aC = base.I32_trunc_sat_f64_s(q)
	goto m
B:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bh&8 != 0 {
		goto af
	}
	if aj < 1 {
		goto a
	}
	v = u
ag:
	ak = c + v
	cI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cI != f {
		goto ah
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if bi == base.I32_trunc_sat_f64_u(g) {
		k = v
		goto d
	}
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(ak+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(bi)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ct
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d9
	cJ = Fn10130(m, b+80, b+64)
	a = m.M
	if cJ != 0 {
		k = v
		goto d
	}
ah:
	bj = v + 20
	if bj < bb {
		v = bj
		goto ag
	}
	goto a
C:
	be = bc
	goto D
af:
	if bh&32 == 0 {
		goto ai
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eb
	bk = b + 224
	cK = 0
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	eu = *(*float64)(unsafe.Add(a, uint32(b+128)))
	K = bl + base.I32_trunc_sat_f64_u(eu)
	cL = *(*int32)(unsafe.Add(a, uint32(K)+12))
	al = bl + cL
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+19)))
	L = am & 31
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	bn = int32(1) << (uint(am) % 32)
	if bn < 16 {
		N = cK
		goto o
	}
	if 15 < uint32(L) {
		goto aj
	}
	C = base.F64_convert_i32_u(int32(5) << (uint(L) % 32))
ak:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto p
	}
	N = base.I32_trunc_sat_f64_s(C)
o:
	an = int32(int64(al) + int64(int32(20)<<(uint(am)%32)))
	if N == 0 {
		goto al
	}
	base.MemoryFill(m, an, int32(0), N)
al:
	if bm < 1 {
		goto am
	}
	O = 0
an:
	cN = *(*int32)(unsafe.Add(a, uint32(al+O*20)))
	bo = cN
ao:
	w = bo & int32(int64(int32(2)<<(uint(L)%32))+int64(int32(-1)))
	if bn < 32769 {
		goto ap
	}
	bp = 2
	bq = an + int32(uint32(w)>>(uint(bp)%32))*20 + w<<(uint(bp)%32)&12
	cO = *(*int32)(unsafe.Add(a, uint32(bq)))
	if cO != 0 {
		goto q
	}
	br = O + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	ao = br
aq:
	if ao != bm {
		O = ao
		goto an
	}
am:
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(bk))) = cu
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = cu
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	cR = cQ & 223
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(cR)
ai:
	bu = c + u
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+19)))
	bv = int32(int64(bu) + int64(int32(20)<<(uint(ap)%32)))
	bw = f
ar:
	x = bw & int32(int64(int32(2)<<(uint(ap)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ap)%32) < 32769 {
		goto as
	}
	bx = 2
	cS = *(*int32)(unsafe.Add(a, uint32(bv+int32(uint32(x)>>(uint(bx)%32))*20+x<<(uint(bx)%32)&12)))
	aq = cS
at:
	if aq == 0 {
		goto a
	}
	ar = u + -20 + aq*20
	as = c + ar
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if cU != f {
		goto au
	}
	by = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if by == base.I32_trunc_sat_f64_u(g) {
		k = ar
		goto d
	}
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(as)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(by)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cv
	ec = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ed
	cV = Fn10130(m, b+112, b+96)
	a = m.M
	if cV != 0 {
		k = ar
		goto d
	}
au:
	bw = x + 1
	goto ar
p:
	cM = Fn10005(m, C)
	a = m.M
	N = cM
	goto o
aj:
	C = base.F64_convert_i32_s(int32(10) << (uint(L) % 32))
	goto ak
av:
	bt = O + 1
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(bt)
	ao = bt
	goto aq
q:
	bo = w + 1
	goto ao
ap:
	bs = an + w>>3*20 + w<<1&14
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if cP == 0 {
		goto av
	}
	goto q
as:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(bv+x>>3*20+x<<1&14))))
	aq = cT
	goto at
ac:
	if I == 1 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[37]))
	bC = I * 24
	bD = bB + bC
	bE = c + bD
	l = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+6)))
	if 11 < uint32(l) {
		goto aw
	}
	if l == 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	au = c + c2 + 8
	av = 0
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if c3 == f {
		goto ay
	}
	bF = av + 1
	if l != bF {
		au = au + 12
		av = bF
		goto ax
	}
	goto a
r:
	de = *(*int32)(unsafe.Add(a, uint32(c+bY+bC)+8))
	bZ = c + de + U*12
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if b0 == base.I32_trunc_sat_f64_u(g) {
		V = U
		goto f
	}
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(bZ+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(b0)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cw
	ee = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ef
	df = Fn10130(m, b+160, b+144)
	a = m.M
	if df == 0 {
		goto a
	}
	V = U
	goto f
ay:
	U = av + 1
	bY = bB
	goto r
aw:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = n + bD
	bG = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	Q = 32
az:
	R = Q << 1
	if Q < l<<1 {
		Q = R
		goto az
	}
	ax = Q + -1
	if bG != 0 {
		bO = bG
		goto aA
	}
	if uint32(R) < 8193 {
		goto aB
	}
	c4 = Fn10019(m, R, 0)
	a = m.M
	y = c4
h:
	bJ = 2147483647
	if uint32(y) < uint32(bJ) {
		goto aC
	}
	T = bJ
aD:
	if l < 1 {
		goto aE
	}
	az = 0
aF:
	da = *(*int32)(unsafe.Add(a, uint32(n+bH+8+az*12)))
	bK = da
aG:
	bL = bK & ax
	bM = 1
	bN = n + T + bL<<(uint(bM)%32)
	db = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	if db != 0 {
		bK = bL + bM
		goto aG
	}
	aA = az + 1
	*(*uint16)(unsafe.Add(a, uint32(bN))) = uint16(aA)
	if aA < l {
		az = aA
		goto aF
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = T
	bO = T
aA:
	bP = n + bO
	bQ = f & ax
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(bP+bQ<<1))))
	if bR == 0 {
		goto s
	}
	bS = bR
	bT = bQ
aH:
	bU = bS & 65535
	dc = *(*int32)(unsafe.Add(a, uint32(n+bH+-4+bU*12)))
	if dc == f {
		goto aI
	}
	bV = 1
	bW = (bT + bV) & ax
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bP+bW<<(uint(bV)%32)))))
	if bX == 0 {
		goto s
	}
	bS = bX
	bT = bW
	goto aH
t:
	if aB == 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, _consts[37]))
	U = aB
	bY = dd
	goto r
aB:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R)>>3))+uint32(_consts[50]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<1)+uint32(_consts[51]))))
	ay = bI * 12
	o = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[52])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[53])))
	if uint32(c5) <= uint32(o) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[52]))) = o + S
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[48]))
	c8 = 254
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(o)>>4)))) = uint8(c8)
	if S == c6 {
		y = o
		goto h
	}
	base.MemoryFill(m, n+o, int32(0), S)
	y = o
	goto h
aJ:
	c9 = Fn10019(m, S, 0)
	a = m.M
	y = c9
	goto h
aC:
	T = y
	goto aD
s:
	aB = 0
	goto t
aI:
	aB = bU
	goto t
Y:
	b1 = -2147483648
	goto Z
aa:
	b2 = 0
	goto ab
l:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dH&16 == 0 {
		goto aK
	}
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = dJ + 1
aK:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dL = 10
	*(*uint8)(unsafe.Add(a, uint32(c+dK+z*20)+16)) = uint8(dL)
	B = c
	p = z
	goto j
W:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[37]))
	do = *(*int32)(unsafe.Add(a, uint32(c+dn+b3*24)+8))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+do+z*12+16))))
	if b4&2 == dm {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aK
	if b4 == 10 {
		B = c
		p = z
		goto j
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = en
	b5 = b + 224
	aD = b + 48
	dp = 0
	dq = m.G0
	A = dq - 16
	m.G0 = A
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	ew = *(*float64)(unsafe.Add(a, uint32(aD)))
	h = base.I32_trunc_sat_f64_u(ew)
	aE = W + h
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+6)))
	if b6 == dp {
		goto e
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if dr&16 == 0 {
		goto aL
	}
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = dt + 1
aL:
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[37]))
	dw = *(*int32)(unsafe.Add(a, uint32(W+dv+b6*24)+8))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	eo = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(A))) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ep
	dx = Fn9161(m, A)
	a = m.M
	if b7 == du {
		goto aM
	}
	aF = dw
	b8 = b7
	aG = dx
aN:
	X = W + aG
	Y = W + aF
	dy = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	*(*int32)(unsafe.Add(a, uint32(X))) = dy
	b9 = 12
	dz = *(*int32)(unsafe.Add(a, uint32(Y+b9)))
	*(*int32)(unsafe.Add(a, uint32(X+4))) = dz
	ca = 16
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(Y+ca))))
	*(*uint8)(unsafe.Add(a, uint32(X+ca))) = uint8(dA)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(Y+17))))
	*(*uint8)(unsafe.Add(a, uint32(X+18))) = uint8(dB)
	cb = b8 + -1
	if cb != 0 {
		aF = aF + b9
		b8 = cb
		aG = aG + 20
		goto aN
	}
aM:
	if h == 0 {
		goto e
	}
	dC = 0
	cc = *(*int32)(unsafe.Add(a, _consts[8]))
	if cc == dC {
		goto e
	}
	cd = int32(uint32(h) >> 4)
	if uint32(h) < uint32(cc) {
		goto aO
	}
	dD = *(*int32)(unsafe.Add(a, _consts[9]))
	ce = int32(uint32(h) >> 5)
	cf = dD + ce&134217472 + ce&224
	eq = *(*int64)(unsafe.Add(a, uint32(cf)))
	er = *(*int64)(unsafe.Add(a, uint32(cf)+16))
	if eq&(int64(1)<<(uint(base.I64_extend_i32_u(cd))%64))&(er^-1) == 0 {
		goto aP
	}
aO:
	dE = *(*int32)(unsafe.Add(a, _consts[10]))
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(h)>>9)))) = uint8(dF)
aP:
	dG = *(*int32)(unsafe.Add(a, _consts[48]))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(dG+cd))))
	if cg == 7 {
		goto e
	}
	if cg == 246 {
		goto e
	}
	Fn10053(m, h, 7)
	a = m.M
e:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = cx
	*(*int64)(unsafe.Add(a, uint32(b5))) = cx
	m.G0 = A + 16
	goto l
H:
	ck = B + ci
	cl = p << 3
	*(*float64)(unsafe.Add(a, uint32(ck+cl+p&-8+8))) = cz
	*(*uint8)(unsafe.Add(a, uint32(ck+p+cl&-64))) = uint8(aJ)
	goto I
u:
	d1 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(d)>>4)))) = uint8(dS)
	goto b
M:
	if d&8191 != 0 {
		goto b
	}
	goto u
L:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[55]))
	aI = dW + aH*12
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	if dX&8 == dV {
		cr = aH
		goto aQ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	cr = dY
aQ:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	d0 = base.I32_rem_u_s(d-cr<<13, dZ)
	if d0 == 0 {
		goto u
	}
	goto b
	goto b
}

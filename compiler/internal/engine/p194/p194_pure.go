package p194

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p193"
	"unsafe"
)

func Fn72(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a5, b, a6, a7, V, c, e, a8, f, y, a9, W, X, Y, ba, bb int32
	var Z, g, bc, h, z, bd, aa, ab, ac, be, bf, bg, ad, bh, bi, bj int32
	var ae, bk, af, i, bl, j, A, bm, ag, ah, ai, bn, bo, bp, aj, bq int32
	var br, bs, ak, k, bt, l, B, bu, al, am, an, bv, bw, bx, ao, n int32
	var by, o, C, bz, ap, aq, ar, bA, bB, bC, as, bD, bE, bF, at, p int32
	var bG, q, D, bH, au, av, aw, bI, bJ, bK, ax, r, bL, s, E, bM int32
	var ay, az, aA, bN, bO, aB, t, bP, u, F, bQ, aC, aD, aE, bR, bS int32
	var d, bT, bU, bV, bW, G, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, H, aF, aG, b8, b9, ca, cb, cc, cd, ce, cf, cg, v, ch, ci int64
	var cj, ck, cl, cm, aH, aI, cn, co, cp, cq, cr, cs, ct, cu, cv, I int64
	var cw, cx, cy, cz, cA, J, K, aJ, w, aK, cB, cC, aL, cD, cE, cF int64
	var cG, cH, cI, cJ, aM, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var L, cV, cW, cX, cY, cZ, c0, c1, aN, c2, c3, aO, aP, aQ, c4, c5 int64
	var c6, c7, c8, c9, da, db, dc, dd, N, O, aR, aS, de, df, dg, dh int64
	var di, dj, dk, dl, P, Q, aT, x, aU, dm, dn, aV int64
	var do, dp, dq, dr, ds, dt, R, du, aW, aX, S, dv, dw, dx, T, dy float64
	var aY, aZ, a0, dz, dA, a1, dB, dC, dD, dE, U, dF, a2, a3, a4, dG float64
	var dH, dI, dJ, dK, dL, dM float64
	_ = bk
	a5 = m.G0
	b = a5 - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a6-(b+912)) < 131073 {
		goto g
	}
	Fn8678(m, b+912)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
g:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	V = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	do = *(*float64)(unsafe.Add(a, uint32(l1)))
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bT == 7 {
		goto A
	}
	e = V
B:
	if e == 0 {
		f = V
		goto C
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a8
C:
	if f == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(y)>>16) != f {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	W = c + a9
	X = y & 65535
	Y = X << 3
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bU
	dp = *(*float64)(unsafe.Add(a, uint32(W+Y+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dp
D:
	G = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = G
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bX
	if G == 0 {
		goto i
	}
	if G != 7 {
		goto E
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(dq) == 0 {
		goto i
	}
E:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bZ
	Fn10157(m, b+864, b+592, 125312, 3036912)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b1
	Z = 0
	dr = *(*float64)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b2 == 7 {
		goto F
	}
	g = Z
G:
	if g == 0 {
		h = Z
		goto H
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bc
H:
	if h == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(z)>>16) != h {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aa = c + bd
	ab = z & 65535
	ac = ab << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b3
	ds = *(*float64)(unsafe.Add(a, uint32(aa+ac+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ds
I:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b7
	H = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if H != 1 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	dt = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_add(dt, float64(1))
K:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if bg != 195 {
		goto b
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if cc != 1 {
		goto b
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_ge(R, float64(0)) == 0 {
		goto b
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ad = c + base.I32_trunc_sat_f64_u(du)
	bh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if base.F64_lt(R, base.F64_convert_i32_s(bh)) == 0 {
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(R))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	aW = base.F64_convert_i32_u(bi)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aW
	S = aW
L:
	if base.F64_eq(S, float64(62)) != 0 {
		goto k
	}
	if base.F64_eq(S, float64(61)) != 0 {
		goto l
	}
m:
	aB = 0
	dL = *(*float64)(unsafe.Add(a, uint32(l1)))
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if di == 7 {
		goto M
	}
	t = aB
N:
	if t == 0 {
		u = aB
		goto O
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bP
O:
	if u == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[4])))
	if int32(uint32(F)>>16) != u {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aC = c + bQ
	aD = F & 65535
	aE = aD << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dj
	dM = *(*float64)(unsafe.Add(a, uint32(aC+aE+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dM
o:
	P = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = P
	aT = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aT
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Q
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	Fn9876(m, b+768, b+480, b+464, b+448, b+432)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
e:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	m.G0 = b + 2960
	return
a:
	return
A:
	e = base.I32_trunc_sat_f64_u(do)
	goto B
h:
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bW
	Fn9162(m, b+768, b+608, 245536, 3036840)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto D
p:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = a1
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aL
	cD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cD
	ao = 0
	dB = *(*float64)(unsafe.Add(a, uint32(l1)))
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cE == 7 {
		goto P
	}
	n = ao
Q:
	if n == 0 {
		o = ao
		goto R
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = by
R:
	if o == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[5])))
	if int32(uint32(C)>>16) != o {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ap = c + bz
	aq = C & 65535
	ar = aq << 3
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	dC = *(*float64)(unsafe.Add(a, uint32(ap+ar+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dC
S:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cJ
	aM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if H != 1 {
		goto r
	}
	if aM != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	dD = *(*float64)(unsafe.Add(a, uint32(b)+880))
	dE = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_add(dD, dE)
T:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if bC != 195 {
		goto c
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if cQ != 1 {
		goto c
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_ge(U, float64(0)) == 0 {
		goto c
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+896))
	as = c + base.I32_trunc_sat_f64_u(dF)
	bD = *(*int32)(unsafe.Add(a, uint32(as)))
	if base.F64_lt(U, base.F64_convert_i32_s(bD)) == 0 {
		goto c
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(as+base.I32_trunc_sat_f64_u(U))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	a2 = base.F64_convert_i32_u(bE)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a2
	a4 = a2
U:
	if base.F64_eq(a4, float64(61)) != 0 {
		goto s
	}
t:
	ax = 0
	dJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if da == 7 {
		goto V
	}
	r = ax
W:
	if r == 0 {
		s = ax
		goto X
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bL
X:
	if s == 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[6])))
	if int32(uint32(E)>>16) != s {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ay = c + bM
	az = E & 65535
	aA = az << 3
	db = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = db
	dK = *(*float64)(unsafe.Add(a, uint32(ay+aA+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dK
Y:
	N = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	aR = 4632515166703976448
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	dg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dh
	Fn9876(m, b+768, b+160, b+144, b+128, b+112)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto e
v:
	a1 = float64(3)
	goto p
i:
	Fn10017(m, 42, 96968)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	g = base.I32_trunc_sat_f64_u(dr)
	goto G
j:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b5
	Fn9162(m, b+768, b+576, 45304, 3036984)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto I
J:
	aF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aF
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aG
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aG
	Fn9558(m, b+768, b+560, b+544)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cb
	goto K
l:
	ak = 0
	dz = *(*float64)(unsafe.Add(a, uint32(l1)))
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cx == 7 {
		goto Z
	}
	k = ak
aa:
	if k == 0 {
		l = ak
		goto ab
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bt
ab:
	if l == 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[7])))
	if int32(uint32(B)>>16) != l {
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	al = c + bu
	am = B & 65535
	an = am << 3
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cy
	dA = *(*float64)(unsafe.Add(a, uint32(al+an+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dA
ac:
	J = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = J
	aJ = 4632092954238910464
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aJ
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = w
	aK = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	Fn9876(m, b+768, b+400, b+384, b+368, b+352)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto e
x:
	if base.I32_wrap_i64(v) != 1 {
		goto m
	}
	if ae != 61 {
		goto m
	}
	goto l
k:
	af = 0
	dv = *(*float64)(unsafe.Add(a, uint32(l1)))
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ch == 7 {
		goto ad
	}
	i = af
ae:
	if i == 0 {
		j = af
		goto af
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bl
af:
	if j == 0 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[8])))
	if int32(uint32(A)>>16) != j {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ag = c + bm
	ah = A & 65535
	ai = ah << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ci
	dw = *(*float64)(unsafe.Add(a, uint32(ag+ai+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dw
ag:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cm
	if H != 1 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	dx = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_add(dx, float64(2))
ai:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if bp != 195 {
		goto d
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if cr != 1 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_ge(T, float64(0)) == 0 {
		goto d
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aj = c + base.I32_trunc_sat_f64_u(dy)
	bq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if base.F64_lt(T, base.F64_convert_i32_s(bq)) == 0 {
		goto d
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aj+base.I32_trunc_sat_f64_u(T))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	aY = base.F64_convert_i32_u(br)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aY
	a0 = aY
aj:
	if base.F64_ne(a0, float64(62)) != 0 {
		goto f
	}
	goto v
ak:
	ae = base.I32_trunc_sat_f64_u(aX)
	bk = base.B2i32(base.I32_wrap_i64(v) != 1)
	if base.I32_wrap_i64(v) != 1 {
		goto x
	}
	if ae != 62 {
		goto x
	}
	goto k
b:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cg
	Fn9869(m, b+848, b+528, b+512)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+848))
	v = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if v != 1 {
		goto ak
	}
	S = aX
	goto L
ad:
	i = base.I32_trunc_sat_f64_u(dv)
	goto ae
y:
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ck
	Fn9162(m, b+768, b+336, 45304, 3037056)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto ag
ah:
	aH = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aI
	cn = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	Fn9558(m, b+768, b+320, b+304)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cq
	goto ai
f:
	a1 = float64(2)
	goto p
al:
	if base.I32_wrap_i64(I) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aZ) == 62 {
		goto v
	}
	goto f
d:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cv
	Fn9869(m, b+768, b+288, b+272)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = I
	cw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cw
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if I != 1 {
		goto al
	}
	a0 = aZ
	goto aj
Z:
	k = base.I32_trunc_sat_f64_u(dz)
	goto aa
w:
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cA
	Fn9162(m, b+768, b+416, 265416, 3037344)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto ac
P:
	n = base.I32_trunc_sat_f64_u(dB)
	goto Q
q:
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cH
	Fn9162(m, b+768, b+256, 45304, 3037128)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto S
r:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cN
	Fn9558(m, b+768, b+240, b+224)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cP
	goto T
s:
	at = 0
	dG = *(*float64)(unsafe.Add(a, uint32(l1)))
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cW == 7 {
		goto am
	}
	p = at
an:
	if p == 0 {
		q = at
		goto ao
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bG
ao:
	if q == 0 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[9])))
	if int32(uint32(D)>>16) != q {
		goto z
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	au = c + bH
	av = D & 65535
	aw = av << 3
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cX
	dH = *(*float64)(unsafe.Add(a, uint32(au+aw+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dH
ap:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c1
	if aM != 1 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	dI = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(dI, float64(1))
ar:
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aP
	aQ = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aQ
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c6
	Fn9876(m, b+768, b+48, b+32, b+16, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto e
as:
	if base.I32_wrap_i64(L) != 1 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(a3) != 61 {
		goto t
	}
	goto s
c:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cU
	Fn9869(m, b+768, b+208, b+192)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = L
	cV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cV
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if L != 1 {
		goto as
	}
	a4 = a3
	goto U
am:
	p = base.I32_trunc_sat_f64_u(dG)
	goto an
z:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cZ
	Fn9162(m, b+768, b+96, 265416, 3037200)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto ap
aq:
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aN
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	aO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	Fn9558(m, b+784, b+80, b+64)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto ar
V:
	r = base.I32_trunc_sat_f64_u(dJ)
	goto W
u:
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dd
	Fn9162(m, b+768, b+176, 265416, 3037272)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto Y
M:
	t = base.I32_trunc_sat_f64_u(dL)
	goto N
n:
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dl
	Fn9162(m, b+768, b+496, 265416, 3037416)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var au, a, av, aw, B, d, k, ax, l, q, ay, C, D, E, az, aA int32
	var aB, aC, F, n, aD, o, r, aE, G, H, I, aF, aG, aH, aI, J int32
	var s, aJ, aK, aL, aM, K, j, aN, aO, L, f, N, t, aP, aQ, aR int32
	var O, aS, aT, aU, aV, aW, aX, P, u, aY, aZ, Q, g, R, v, a0 int32
	var a1, a2, S, a3, a4, a5, a6, a7, a8, T, w, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh int32
	var c, bi, bj, bk, bl, x, bm, bn, bo, U, bp, p, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, y, z, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, V, W, bK, bL, bM, bN, bO, bP, bQ, bR, X, Y, Z, bS int64
	var bT, bU, bV, bW, bX, h, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, aa, ab, cg, ac, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, ad, ae, cq, cr, cs, ct, cu, cv, cw, cx, i int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var af, ag, cO, ah, cP, cQ, cR, cS, cT, cU, cV, cW, cX, ai, aj, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, ak, al, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, am int64
	var di, dj, dk, dl, dm, dn, do, an, ao, dp, dq, A, e, dr, ap, aq float64
	var ds, ar, as, dt, at float64
	_, _ = aN, aO
	au = m.G0
	a = au - 3088
	m.G0 = a
	if 33030144 <= uint32(a+1040) {
		goto m
	}
	av = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(av-(a+1040)) < 131073 {
		goto m
	}
	Fn8678(m, a+1040)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
m:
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
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	B = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	di = *(*float64)(unsafe.Add(b, uint32(l1)))
	bi = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if bi == 7 {
		goto u
	}
	k = B
v:
	if k == 0 {
		l = B
		goto w
	}
	ax = int32(*(*uint16)(unsafe.Add(b, uint32(d+k)+6)))
	l = ax
w:
	if l == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(b, uint32(d+l<<2&28)+uint32(_consts[10])))
	if int32(uint32(q)>>16) != l {
		goto n
	}
	ay = *(*int32)(unsafe.Add(b, uint32(d+k)+12))
	C = d + ay
	D = q & 65535
	E = D << 3
	bj = int64(*(*uint8)(unsafe.Add(b, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bj
	dj = *(*float64)(unsafe.Add(b, uint32(C+E+q&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = dj
x:
	x = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = x
	bm = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bm
	if x == 0 {
		goto o
	}
	if x != 7 {
		goto y
	}
	dk = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	if base.I32_trunc_sat_f64_u(dk) == 0 {
		goto o
	}
y:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bo
	Fn10157(m, a+992, a+752, 262976, 3096960)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = U
	bp = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bp
	p = U & 4294967295
	if p != 72 {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	dl = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	aB = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(dl))))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(aB)
A:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bv
	F = 0
	dm = *(*float64)(unsafe.Add(b, uint32(l1)))
	bw = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if bw == 7 {
		goto B
	}
	n = F
C:
	if n == 0 {
		o = F
		goto D
	}
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(d+n)+6)))
	o = aD
D:
	if o == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(b, uint32(d+o<<2&28)+uint32(_consts[11])))
	if int32(uint32(r)>>16) != o {
		goto p
	}
	aE = *(*int32)(unsafe.Add(b, uint32(d+n)+12))
	G = d + aE
	H = r & 65535
	I = H << 3
	bx = int64(*(*uint8)(unsafe.Add(b, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bx
	dn = *(*float64)(unsafe.Add(b, uint32(G+I+r&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = dn
E:
	y = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = z
	bA = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bF
	Fn9876(m, a+960, a+704, a+688, a+672, a+656)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if p != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	do = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	aH = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(do))))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(aH)
G:
	an = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	V = *(*int64)(unsafe.Add(b, uint32(a)+984))
	ao = *(*float64)(unsafe.Add(b, uint32(a)+976))
	W = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if W != 1 {
		goto H
	}
	if V != 1 {
		goto d
	}
	if base.F64_ne(an, ao) != 0 {
		goto d
	}
c:
	am = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(b, uint32(l0))) = am
	m.G0 = a + 3088
	return
a:
	return
u:
	k = base.I32_trunc_sat_f64_u(di)
	goto v
n:
	bk = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bl
	Fn9162(m, a+832, a+768, 245536, 3096888)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto x
o:
	Fn10017(m, 42, 96968)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = br
	Fn9872(m, a+1024, a+736)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto A
B:
	n = base.I32_trunc_sat_f64_u(dm)
	goto C
p:
	by = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bz
	Fn9162(m, a+832, a+720, 245448, 3097032)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto E
F:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bH
	Fn9872(m, a+832, a+640)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bJ
	goto G
d:
	X = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if base.I32_wrap_i64(X) != 4 {
		goto I
	}
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = Y
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = Z
	bS = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = Z
	Fn9070(m, a+832, 1, a+544, a+528)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bV
	dp = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	A = dp
J:
	if base.F64_ge(A, float64(0)) == 0 {
		goto c
	}
	j = base.I32_wrap_i64(p)
	aN = base.B2i32(j != 72)
	aO = base.B2i32(j&-129 != 67)
	e = A
K:
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = e
	if j != 72 {
		goto L
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto q
	}
	f = base.I32_trunc_sat_f64_u(e)
M:
	if 2147483646 < uint32(f) {
		goto r
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto r
	}
	dr = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	N = base.I32_trunc_sat_f64_u(dr)
	t = d + N
	aP = *(*int32)(unsafe.Add(b, uint32(t)))
	if uint32(aP) <= uint32(f) {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(t)+8))
	if uint32(aQ) <= uint32(f) {
		goto g
	}
	aR = *(*int32)(unsafe.Add(b, uint32(t)+4))
	h = *(*int64)(unsafe.Add(b, uint32(d+aR+f<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto N
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = h
h:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ab
	cg = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cg
	if base.I32_wrap_i64(ab) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(N)
	ac = 72
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ac
	ch = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ch
	Fn9424(m, a+944, a+416, f)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
O:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cj
i:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cl
	Fn10157(m, a+832, a+400, 125312, 3097104)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cp
	Fn10157(m, a+928, a+384, 125312, 3097176)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(b, uint32(a)+944))
	ad = *(*int64)(unsafe.Add(b, uint32(a)+936))
	aq = *(*float64)(unsafe.Add(b, uint32(a)+928))
	ae = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if ae != 1 {
		goto P
	}
	if ad != 1 {
		goto b
	}
	if base.F64_eq(ap, aq) != 0 {
		goto e
	}
b:
	at = base.F64_add(e, float64(-1))
	if base.F64_ge(at, float64(0)) != 0 {
		e = at
		goto K
	}
	goto c
H:
	J = base.I32_wrap_i64(V)
	s = base.I32_wrap_i64(W)
	if s&-129 != 67 {
		goto Q
	}
	if J&-129 == 67 {
		goto R
	}
Q:
	if s != J {
		goto d
	}
	if s != 4 {
		goto S
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bN
	aJ = Fn10146(m, a+624, a+608)
	b = m.M
	if aJ != 0 {
		goto d
	}
	goto c
R:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bR
	aK = Fn10130(m, a+592, a+576)
	b = m.M
	if aK != 0 {
		goto c
	}
	goto d
S:
	if base.I32_trunc_sat_f64_u(an) != base.I32_trunc_sat_f64_u(ao) {
		goto d
	}
	goto c
I:
	if X == 1 {
		K = a + 976
		goto T
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bX
	Fn9067(m, a+832, a+560)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	K = a + 832
T:
	dq = *(*float64)(unsafe.Add(b, uint32(K)))
	A = base.F64_add(dq, float64(-1))
	goto J
g:
	aa = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aa
	goto h
L:
	if j&-129 != 67 {
		goto U
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = b7
	Fn9060(m, a+832, a+480, a+464)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b9
	goto i
q:
	if base.F64_gt(e, float64(0)) != 0 {
		goto V
	}
	L = 0
W:
	f = L
	goto M
V:
	L = -1
	goto W
r:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = b1
	Fn9878(m, a+832, a+448, a+432)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b3
	goto i
N:
	if h&4398046511104 != 0 {
		O = a + 832
		*(*int64)(unsafe.Add(b, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
U:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cd
	Fn9878(m, a+832, a+512, a+496)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cf
	goto i
e:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = e
	if j != 72 {
		goto X
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto s
	}
	g = base.I32_trunc_sat_f64_u(e)
Y:
	if 2147483646 < uint32(g) {
		goto t
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto t
	}
	ds = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	R = base.I32_trunc_sat_f64_u(ds)
	v = d + R
	a0 = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(a0) <= uint32(g) {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(a1) <= uint32(g) {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(v)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+a2+g<<3)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto Z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = i
k:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ag
	cO = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cO
	if base.I32_wrap_i64(ag) != 0 {
		goto aa
	}
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(R)
	ah = 72
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ah
	cP = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cP
	Fn9424(m, a+880, a+208, g)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
aa:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cR
l:
	cS = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cT
	Fn10157(m, a+832, a+192, 242760, 3097248)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cX
	Fn10157(m, a+864, a+176, 242760, 3097320)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(b, uint32(a)+880))
	ai = *(*int64)(unsafe.Add(b, uint32(a)+872))
	as = *(*float64)(unsafe.Add(b, uint32(a)+864))
	aj = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if aj != 1 {
		goto ab
	}
	if ai != 1 {
		goto b
	}
	if base.F64_eq(ar, as) != 0 {
		goto f
	}
	goto b
P:
	P = base.I32_wrap_i64(ad)
	u = base.I32_wrap_i64(ae)
	if u&-129 != 67 {
		goto ac
	}
	if P&-129 == 67 {
		goto ad
	}
ac:
	if u != P {
		goto b
	}
	if u != 4 {
		goto ae
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ct
	aY = Fn10146(m, a+368, a+352)
	b = m.M
	if aY == 0 {
		goto e
	}
	goto b
ae:
	if base.I32_trunc_sat_f64_u(ap) != base.I32_trunc_sat_f64_u(aq) {
		goto b
	}
	goto e
ad:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cx
	aZ = Fn10130(m, a+336, a+320)
	b = m.M
	if aZ == 0 {
		goto b
	}
	goto e
j:
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = af
	goto k
X:
	if j&-129 != 67 {
		goto af
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cF
	Fn9060(m, a+832, a+272, a+256)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cH
	goto l
s:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ag
	}
	Q = 0
ah:
	g = Q
	goto Y
ag:
	Q = -1
	goto ah
t:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cB
	Fn9878(m, a+896, a+240, a+224)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto l
Z:
	if i&4398046511104 != 0 {
		S = a + 832
		*(*int64)(unsafe.Add(b, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
af:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cL
	Fn9878(m, a+832, a+304, a+288)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cN
	goto l
f:
	if p != 72 {
		goto ai
	}
	dt = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	bb = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(dt))+12))
	if bb == 0 {
		goto aj
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c7
	Fn10157(m, a+832, a+48, 212544, 3097392)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ak
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c9
	Fn9881(m, a+832, a+32, a+16)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
ab:
	T = base.I32_wrap_i64(ai)
	w = base.I32_wrap_i64(aj)
	if w&-129 != 67 {
		goto ak
	}
	if T&-129 == 67 {
		goto al
	}
ak:
	if w != T {
		goto b
	}
	if w != 4 {
		goto am
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c1
	a9 = Fn10146(m, a+160, a+144)
	b = m.M
	if a9 == 0 {
		goto f
	}
	goto b
al:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c5
	ba = Fn10130(m, a+128, a+112)
	b = m.M
	if ba == 0 {
		goto b
	}
	goto f
am:
	if base.I32_trunc_sat_f64_u(ar) == base.I32_trunc_sat_f64_u(as) {
		goto f
	}
	goto b
ai:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dd
	Fn10157(m, a+848, a+96, 212544, 6200304)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dh
	Fn9881(m, a+912, a+80, a+64)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
aj:
	da = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a))) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = db
	Fn8734(m, a+832, a)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a0, b, a1, a2, O, c, e, a3, f, A, a4, P, Q, R, a5, a6 int32
	var S, g, a7, h, B, a8, T, U, V, a9, ba, i, W, C, X, Y int32
	var bb, bc, bd, be, Z, j, bf, k, D, bg, aa, ab, ac, bh, bi, bj int32
	var ad, l, bk, n, E, bl, ae, af, ag, bm, bn, o, p, ah, bo, ai int32
	var q, bp, r, F, bq, aj, ak, al, br, bs, bt, bu, am, s, bv, t int32
	var G, bw, an, ao, ap, bx, by, bz, aq, u, bA, v, H, bB, ar, as int32
	var at, bC, bD, w, x, au, av, bE, bF, bG, bH, aw, y, bI, z, I int32
	var bJ, ax, ay, az, bK, bL, bM int32
	var d, bN, bO, bP, bQ, aA, aB, bR, bS, bT, bU, bV, bW, bX, bY, J int64
	var K, bZ, b0, b1, b2, b3, b4, aC, b5, b6, aD, b7, b8, b9, ca, aE int64
	var aF, cb, cc, cd, ce, aG, aH, cf, cg, ch, ci, cj, ck, cl, cm, cn int64
	var co, cp, cq, aI, aJ, cr, cs, ct, cu, cv, cw, aK, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, aL, aM, cG, cH, cI, cJ, aN, aO, cK, cL, cM int64
	var cN, cO, cP, cQ, cR, aP, aQ, cS, cT, cU, cV, aR, aS, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, aT, aU, c8, c9, da, db, dc int64
	var dd, de, df, aV, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, du, dv, dw, dx, dy, dz, dA, L, N, aW, aX, dB, dC, dD int64
	var dE int64
	var dF, dG, dH, dI, aY, aZ, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS float64
	var dT, dU, dV, dW float64
	a0 = m.G0
	b = a0 - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a1-(b+1040)) < 131073 {
		goto c
	}
	Fn8678(m, b+1040)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
c:
	d = 0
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
	O = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = *(*float64)(unsafe.Add(a, uint32(l1)))
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bN == 7 {
		goto n
	}
	e = O
o:
	if e == 0 {
		f = O
		goto p
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a3
p:
	if f == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[12])))
	if int32(uint32(A)>>16) != f {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	P = c + a4
	Q = A & 65535
	R = Q << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bO
	dG = *(*float64)(unsafe.Add(a, uint32(P+R+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dG
q:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aA
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bS
	Fn9881(m, b+1024, b+768, b+752)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bU
	S = 0
	dH = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bV == 7 {
		goto r
	}
	g = S
s:
	if g == 0 {
		h = S
		goto t
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a7
t:
	if h == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[13])))
	if int32(uint32(B)>>16) != h {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	T = c + a8
	U = B & 65535
	V = U << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bW
	dI = *(*float64)(unsafe.Add(a, uint32(T+V+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dI
u:
	J = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = K
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b2
	Fn9870(m, b+992, b+720, b+704, b+688)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	i = 0
	W = 2
	C = Fn10106(m, i, W)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b4
	Fn10109(m, C, i, b+672)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+C))) = 1
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(C)
	X = Fn10106(m, i, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+X))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(X)
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
f:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b6
	Fn10157(m, b+1008, b+656, 151160, 3338664)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aD+-1) {
		goto v
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		goto b
	}
w:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if bF == 0 {
		goto x
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = do
	Fn9166(m, b+848, b+624, 127112, b+608, 3339240, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = du
	Fn9166(m, b+848, b+592, 151544, b+576, 3339312, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dw
	aw = 0
	dV = *(*float64)(unsafe.Add(a, uint32(l1)))
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dx == 7 {
		goto y
	}
	y = aw
z:
	if y == 0 {
		z = aw
		goto A
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = bI
A:
	if z == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[15])))
	if int32(uint32(I)>>16) != z {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	ax = c + bJ
	ay = I & 65535
	az = ay << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dy
	dW = *(*float64)(unsafe.Add(a, uint32(ax+az+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dW
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = N
	aW = 4681729856919044096
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	dB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aX
	Fn9876(m, l0, b+544, b+528, b+512, b+496)
	a = m.M
	bL = m.ExcPending
	if bL == 0 {
		m.G0 = b + 3088
		return
	}
a:
	return
n:
	e = base.I32_trunc_sat_f64_u(dF)
	goto o
d:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bQ
	Fn9162(m, b+848, b+784, 244960, 3338520)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto q
r:
	g = base.I32_trunc_sat_f64_u(dH)
	goto s
e:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bY
	Fn9162(m, b+848, b+736, 291976, 3338592)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto u
b:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ca
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bd = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dJ))+12))
	if bd == 0 {
		goto B
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aE
	Fn10157(m, b+896, b+480, 111680, 3338736)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Z = 0
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cb == 7 {
		goto C
	}
	j = Z
D:
	if j == 0 {
		k = Z
		goto E
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bf
E:
	if k == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+3338808+k<<2&28)))
	if int32(uint32(D)>>16) != k {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aa = c + bg
	ab = D & 65535
	ac = ab << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cc
	dL = *(*float64)(unsafe.Add(a, uint32(aa+ac+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dL
F:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cg
	Fn9881(m, b+864, b+448, b+432)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cm
	Fn9870(m, b+960, b+416, b+400, b+384)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
G:
	ai = 0
	dO = *(*float64)(unsafe.Add(a, uint32(l1)))
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cC == 7 {
		goto H
	}
	q = ai
I:
	if q == 0 {
		r = ai
		goto J
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bp
J:
	if r == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+3338952+r<<2&28)))
	if int32(uint32(F)>>16) != r {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aj = c + bq
	ak = F & 65535
	al = ak << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cD
	dP = *(*float64)(unsafe.Add(a, uint32(aj+al+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dP
K:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cH
	Fn9881(m, b+848, b+256, b+240)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cJ
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bt = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dQ))+12))
	if bt == 0 {
		goto L
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	Fn10157(m, b+848, b+224, 111680, 3339024)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cN
	am = 0
	dR = *(*float64)(unsafe.Add(a, uint32(l1)))
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cO == 7 {
		goto M
	}
	s = am
N:
	if s == 0 {
		t = am
		goto O
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bv
O:
	if t == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+3339096+t<<2&28)))
	if int32(uint32(G)>>16) != t {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	an = c + bw
	ao = G & 65535
	ap = ao << 3
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cP
	dS = *(*float64)(unsafe.Add(a, uint32(an+ap+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dS
P:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cV
	Fn9870(m, b+848, b+192, b+176, b+160)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aS
	cW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	Fn9870(m, b+848, b+144, b+128, b+112)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c1
	goto f
v:
	if aD == 0 {
		goto b
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b8
	bc = Fn10003(m, b+640)
	a = m.M
	if bc != 0 {
		goto w
	}
	goto b
B:
	ad = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l1)))
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cn == 7 {
		goto Q
	}
	l = ad
R:
	if l == 0 {
		n = ad
		goto S
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bk
S:
	if n == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+3338880+n<<2&28)))
	if int32(uint32(E)>>16) != n {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ae = c + bl
	af = E & 65535
	ag = af << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = co
	dN = *(*float64)(unsafe.Add(a, uint32(ae+ag+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dN
T:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	Fn9881(m, b+848, b+352, b+336)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cu
	o = Fn10049(m, Y, 72)
	a = m.M
	p = c + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	cv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cw
	Fn10109(m, o, ah, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(o)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	cx = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cz
	Fn9301(m, b+848, b+304, b+288)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cB
	goto G
C:
	j = base.I32_trunc_sat_f64_u(dK)
	goto D
i:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	Fn9162(m, b+848, b+464, 292048, 3338808)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto F
Q:
	l = base.I32_trunc_sat_f64_u(dM)
	goto R
l:
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cq
	Fn9162(m, b+848, b+368, 292048, 3338880)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto T
H:
	q = base.I32_trunc_sat_f64_u(dO)
	goto I
j:
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	Fn9162(m, b+848, b+272, 266504, 3338952)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto K
L:
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c3
	aq = 0
	dT = *(*float64)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c4 == 7 {
		goto U
	}
	u = aq
V:
	if u == 0 {
		v = aq
		goto W
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bA
W:
	if v == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+3339168+v<<2&28)))
	if int32(uint32(H)>>16) != v {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ar = c + bB
	as = H & 65535
	at = as << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c5
	dU = *(*float64)(unsafe.Add(a, uint32(ar+at+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dU
X:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = db
	Fn9870(m, b+848, b+80, b+64, b+48)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dd
	w = Fn10049(m, Y, 72)
	a = m.M
	x = c + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	au = 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + au
	av = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	de = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = df
	Fn10109(m, w, av, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(w)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	dg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = di
	Fn9301(m, b+848, b+au, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dk
	goto f
M:
	s = base.I32_trunc_sat_f64_u(dR)
	goto N
k:
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cR
	Fn9162(m, b+848, b+208, 291976, 3339096)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto P
U:
	u = base.I32_trunc_sat_f64_u(dT)
	goto V
m:
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c7
	Fn9162(m, b+848, b+96, 291976, 3339168)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto X
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	y = base.I32_trunc_sat_f64_u(dV)
	goto z
g:
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dA
	Fn9162(m, b+848, b+560, 245008, 3339384)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn2452(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aZ, b, a0, a1, L, c, e, a2, f, y, a3, N, O, P, a4, a5 int32
	var Q, g, a6, h, z, a7, R, S, T, a8, a9, ba, U, i, bb, j int32
	var A, bc, V, W, X, bd, be, Y, k, bf, l, B, bg, Z, aa, ab int32
	var bh, bi, bj, bk, bl, bm, bn, ac, n, bo, o, C, bp, ad, ae, af int32
	var bq, br, ag, bs, bt, ah, p, bu, q, D, bv, ai, aj, ak, bw, bx int32
	var by, al, bz, bA, bB, bC, bD, bE, am, r, bF, s, E, bG, an, ao int32
	var ap, bH, bI, aq, t, bJ, u, F, bK, ar, as, at, bL, bM, au, v int32
	var bN, w, G, bO, av, aw, ax, bP, x, bQ int32
	var d, bR, bS, bT, bU, ay, az, bV, bW, bX, bY, bZ, b0, aA, aB, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, H, I, aC, aD, cb, cc, cd int64
	var ce, cf, cg, aE, aF, aG, aH, ch, ci, cj, aI, ck, cl, aJ, cm, cn int64
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, aK, aL, aM, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, J, K, aN, aO, cL, cM int64
	var aP, cN, cO, aQ, cP, cQ, cR, aR, aS, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, aT, aU, aV, aW, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ float64
	var aX, aY, dK, dL, dM, dN, dO, dP, dQ float64
	aZ = m.G0
	b = aZ - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a0-(b+1136)) < 131073 {
		goto b
	}
	Fn8678(m, b+1136)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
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
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bR == 7 {
		goto r
	}
	e = L
s:
	if e == 0 {
		f = L
		goto t
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a2
t:
	if f == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[16])))
	if int32(uint32(y)>>16) != f {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	N = c + a3
	O = y & 65535
	P = O << 3
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bS
	dv = *(*float64)(unsafe.Add(a, uint32(N+P+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dv
u:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ay
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bW
	Fn9881(m, b+1120, b+736, b+720)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Q = 0
	dw = *(*float64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bX == 7 {
		goto v
	}
	g = Q
w:
	if g == 0 {
		h = Q
		goto x
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a6
x:
	if h == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[17])))
	if int32(uint32(z)>>16) != h {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	R = c + a7
	S = z & 65535
	T = S << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bY
	dx = *(*float64)(unsafe.Add(a, uint32(R+T+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dx
y:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aA
	Fn10157(m, b+1072, b+688, 262944, 3119568)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b4
	Fn9907(m, b+928, b+672)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b6
	U = 0
	dy = *(*float64)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b7 == 7 {
		goto z
	}
	i = U
A:
	if i == 0 {
		j = U
		goto B
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bb
B:
	if j == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[18])))
	if int32(uint32(A)>>16) != j {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	V = c + bc
	W = A & 65535
	X = W << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b8
	dz = *(*float64)(unsafe.Add(a, uint32(V+X+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dz
C:
	H = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = H
	aC = 4637511347540590592
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = I
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aC
	Fn9870(m, b+928, b+640, b+624, b+608)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Y = 0
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cd == 7 {
		goto D
	}
	k = Y
E:
	if k == 0 {
		l = Y
		goto F
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bf
F:
	if l == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[19])))
	if int32(uint32(B)>>16) != l {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Z = c + bg
	aa = B & 65535
	ab = aa << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ce
	dB = *(*float64)(unsafe.Add(a, uint32(Z+ab+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dB
G:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	Fn10157(m, b+928, b+576, 245552, 3119784)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	Fn10157(m, b+1056, b+560, 45288, 3119856)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ci
	Fn10157(m, b+1040, b+544, 45288, 3119928)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if cj != 1 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_add(dC, float64(1))
I:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if cm != 1 {
		goto g
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if cn != 1 {
		goto g
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	dE = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_gt(dD, dE) != 0 {
		goto h
	}
i:
	ah = 0
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cH == 7 {
		goto J
	}
	p = ah
K:
	if p == 0 {
		q = ah
		goto L
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bu
L:
	if q == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[20])))
	if int32(uint32(D)>>16) != q {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ai = c + bv
	aj = D & 65535
	ak = aj << 3
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cI
	dJ = *(*float64)(unsafe.Add(a, uint32(ai+ak+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dJ
M:
	J = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = J
	aN = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aN
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cL
	Fn9870(m, b+864, b+352, b+336, b+320)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(aP+-1) {
		goto N
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto k
	}
l:
	au = 0
	dP = *(*float64)(unsafe.Add(a, uint32(l2)))
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dg == 7 {
		goto O
	}
	v = au
P:
	if v == 0 {
		w = au
		goto Q
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bN
Q:
	if w == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[21])))
	if int32(uint32(G)>>16) != w {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	av = c + bO
	aw = G & 65535
	ax = aw << 3
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dh
	dQ = *(*float64)(unsafe.Add(a, uint32(av+ax+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dQ
n:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 4681801325174849536
	x = b + 768
R:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = do
	ds = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		m.G0 = b + 3184
		return
	}
a:
	return
r:
	e = base.I32_trunc_sat_f64_u(du)
	goto s
c:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bU
	Fn9162(m, b+928, b+752, 244960, 3119424)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto u
v:
	g = base.I32_trunc_sat_f64_u(dw)
	goto w
d:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b0
	Fn9162(m, b+928, b+704, 245536, 3119496)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto y
z:
	i = base.I32_trunc_sat_f64_u(dy)
	goto A
e:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ca
	Fn9162(m, b+928, b+656, 267928, 3119640)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto C
D:
	k = base.I32_trunc_sat_f64_u(dA)
	goto E
f:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cg
	Fn9162(m, b+928, b+592, 245536, 3119712)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto G
H:
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aI
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cl
	aJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aI
	Fn9558(m, b+896, b+528, b+512)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto I
h:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ct
	ac = 0
	dF = *(*float64)(unsafe.Add(a, uint32(l2)))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cu == 7 {
		goto S
	}
	n = ac
T:
	if n == 0 {
		o = ac
		goto U
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bo
U:
	if o == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[22])))
	if int32(uint32(C)>>16) != o {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ad = c + bp
	ae = C & 65535
	af = ae << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cv
	dG = *(*float64)(unsafe.Add(a, uint32(ad+af+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dG
V:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	br = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	ag = c + br
	dH = *(*float64)(unsafe.Add(a, uint32(ag)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dH
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aM
	cy = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cy
	Fn10157(m, b+944, b+448, 276080, 3120072)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cB
	Fn9876(m, b+928, b+432, b+416, b+400, b+384)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto i
g:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cr
	bm = Fn10149(m, b+496, b+480)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 1 {
		goto i
	}
	goto h
S:
	n = base.I32_trunc_sat_f64_u(dF)
	goto T
o:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cx
	Fn9162(m, b+928, b+464, 245448, 3120000)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto V
J:
	p = base.I32_trunc_sat_f64_u(dI)
	goto K
j:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cK
	Fn9162(m, b+928, b+368, 264544, 3120144)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto M
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	al = c + l1
	dK = *(*float64)(unsafe.Add(a, uint32(al)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dK
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aQ
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cP
	bz = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	Fn10157(m, b+1008, b+288, 376, 3120216)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cR
	Fn8763(m, b+832, b+272)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aR
	aS = 4688504085496725504
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cV
	Fn9218(m, b+992, b+256, b+240, b+224)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cZ
	Fn9881(m, b+976, b+208, b+192)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bz == 0 {
		goto W
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c3
	Fn9166(m, b+928, b+176, 3152, b+160, 3120288, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	am = 0
	dL = *(*float64)(unsafe.Add(a, uint32(l2)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c4 == 7 {
		goto X
	}
	r = am
Y:
	if r == 0 {
		s = am
		goto Z
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bF
Z:
	if s == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[23])))
	if int32(uint32(E)>>16) != s {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	an = c + bG
	ao = E & 65535
	ap = ao << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c5
	dM = *(*float64)(unsafe.Add(a, uint32(an+ap+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dM
aa:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aU
	aV = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c8
	Fn9870(m, b+928, b+128, b+112, b+96)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aq = 0
	dN = *(*float64)(unsafe.Add(a, uint32(l2)))
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if da == 7 {
		goto ab
	}
	t = aq
ac:
	if t == 0 {
		u = aq
		goto ad
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bJ
ad:
	if u == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[24])))
	if int32(uint32(F)>>16) != u {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ar = c + bK
	as = F & 65535
	at = as << 3
	db = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = db
	dO = *(*float64)(unsafe.Add(a, uint32(ar+at+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dO
ae:
	de = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4681651241837658112
	x = b + 784
	goto R
N:
	if aP == 0 {
		goto l
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cO
	by = Fn10003(m, b+304)
	a = m.M
	if by == 0 {
		goto l
	}
	goto k
W:
	Fn10017(m, 42, 96824)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	r = base.I32_trunc_sat_f64_u(dL)
	goto Y
p:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c7
	Fn9162(m, b+928, b+144, 268080, 3120360)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto aa
ab:
	t = base.I32_trunc_sat_f64_u(dN)
	goto ac
q:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dd
	Fn9162(m, b+928, b+80, 245008, 3120432)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto ae
O:
	v = base.I32_trunc_sat_f64_u(dP)
	goto P
m:
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	Fn9162(m, b+928, b+64, 245008, 3120504)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn2595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, c, i, d, t, e, g, u, j, k, l, v int32
	var w, x int32
	var n, y, z, A, B, C, o, p, f, D, E, F, G, H, I, J int64
	var K, L, N int64
	var O, P, Q float64
	q = m.G0
	b = q - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	O = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if z == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[25])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + u
	k = g & 65535
	l = k << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Q = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Q
g:
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn9876(m, b+144, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2240
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(P)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn9162(m, b+128, b+96, 97528, 4150896)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto i
}
func Fn3217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aK, b, aL, aM, aN, aO, aP, aQ, aR, aS, B, aT, aU, aV, aW, aX int32
	var aY, C, d, g, aZ, h, p, a0, D, E, F, a1, a2, a3, a4, a5 int32
	var a6, a7, G, H, I, J, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var K, i, bi, j, q, bj, L, N, O, bk, bl, bm, bn, P, e, k int32
	var bo, l, r, bp, Q, R, S, bq, br, bs, bt, bu, T, n, bv, o int32
	var s, bw, U, V, W, bx, by, bz int32
	var c, bA, bB, bC, bD, bE, bF, X, bG, bH, Y, bI, bJ, Z, bK, bL int64
	var bM, aa, ab, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, ac, ad, b3, b4, ae, b5, b6, af, ag, b7, b8, b9, ca int64
	var cb, cc, t, u, ah, ai, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, aj, ak, al, cp, cq, cr, cs, ct, cu, cv, cw, cx, am, an int64
	var ao, ap, cy, cz, cA, cB, aq, ar, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var as, at, au, av, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, v, w, aw, ax, c4, c5, c6, c7 int64
	var c8, c9, da, db, ay, az, dc, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, x, y, aA, aB, dw, dx int64
	var dy, dz int64
	var dA, aC, aD, dB, aE, aF, dC, dD, dE, f, aG, z, aH, aI, A, dF float64
	var aJ, dG, dH, dI, dJ, dK, dL float64
	aK = m.G0
	b = aK - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aL-(b+1360)) < 131073 {
		goto d
	}
	Fn8678(m, b+1360)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
d:
	c = 0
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
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bB
	Fn10157(m, b+1344, b+992, 97528, 3638040)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bD
	aO = Fn10129(m, b+976, 98296, 11)
	a = m.M
	if aO == 0 {
		goto c
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bF
	Fn10157(m, b+1328, b+960, 207456, 3638112)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if X == 0 {
		goto b
	}
	if X != 7 {
		goto m
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(dA) == 0 {
		goto b
	}
m:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bH
	Fn10157(m, b+1312, b+944, 244688, 3638184)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(Y+-1) {
		goto n
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto c
	}
b:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ac
	ad = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ad
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ac
	Fn9906(m, b+1184, b+912, b+896)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(ae+-1) {
		goto o
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto e
	}
f:
	P = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c8 == 7 {
		goto p
	}
	k = P
q:
	if k == 0 {
		l = P
		goto r
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e+k)+6)))
	l = bo
r:
	if l == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+l<<2&28)+uint32(_consts[26])))
	if int32(uint32(r)>>16) != l {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+k)+12))
	Q = e + bp
	R = r & 65535
	S = R << 3
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c9
	dJ = *(*float64)(unsafe.Add(a, uint32(Q+S+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dJ
s:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dd
	Fn9881(m, b+1152, b+320, b+304)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dh
	Fn10157(m, b+1152, b+288, 368, 3638832)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dj
	bt = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if bt == 0 {
		goto t
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dn
	Fn9166(m, b+1152, b+272, 368, b+256, 3638904, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dr
	T = 0
	dK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ds == 7 {
		goto u
	}
	n = T
v:
	if n == 0 {
		o = T
		goto w
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(e+n)+6)))
	o = bv
w:
	if o == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+o<<2&28)+uint32(_consts[27])))
	if int32(uint32(s)>>16) != o {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	U = e + bw
	V = s & 65535
	W = V << 3
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dt
	dL = *(*float64)(unsafe.Add(a, uint32(U+W+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dL
i:
	x = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = y
	aA = 4682116885012021248
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	Fn9876(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
j:
	m.G0 = b + 3408
	return
a:
	return
t:
	Fn10017(m, 42, 96824)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(l1)
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aS + l1
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	dB = *(*float64)(unsafe.Add(a, uint32(B)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	Fn10157(m, b+1296, b+160, 376, 3638256)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	Fn8763(m, b+1216, b+144)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aa
	ab = 4688547791083929600
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	Fn9218(m, b+1280, b+128, b+112, b+96)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto j
n:
	if Y == 0 {
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bJ
	aR = Fn10003(m, b+928)
	a = m.M
	if aR == 0 {
		goto b
	}
	goto c
e:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = af
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b8
	C = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = *(*float64)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 7 {
		goto x
	}
	g = C
y:
	if g == 0 {
		h = C
		goto z
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aZ
z:
	if h == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[28])))
	if int32(uint32(p)>>16) != h {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	D = d + a0
	E = p & 65535
	F = E << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ca
	dD = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dD
A:
	t = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = u
	ah = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = u
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ai
	Fn9876(m, b+1280, b+848, b+832, b+816, b+800)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if a3 == 0 {
		goto B
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ck
	Fn9166(m, b+1248, b+784, 132312, b+768, 3638400, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cm
	Fn9907(m, b+1152, b+752)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = co
	aj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(aj) != 4 {
		goto C
	}
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ak
	al = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = al
	cp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cp
	Fn9070(m, b+1152, 6, b+720, b+704)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cs
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	A = dE
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(l1)
	J = d + l1
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cv
	dF = *(*float64)(unsafe.Add(a, uint32(J)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dF
	aJ = float64(0)
	if base.F64_gt(A, aJ)|base.F64_lt(A, aJ) != 1 {
		goto E
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cx
	Fn10157(m, b+1152, b+688, 376, 3638472)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	Fn8763(m, b+1104, b+672)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ao
	ap = 4688790508275761152
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cB
	Fn9218(m, b+1232, b+656, b+640, b+624)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aq
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ar
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cE
	Fn9870(m, b+1152, b+608, b+592, b+576)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cH
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	bg = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if bg == 0 {
		goto G
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cX
	Fn9166(m, b+1296, b+448, 127048, b+432, 3638616, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cZ
	K = 0
	dG = *(*float64)(unsafe.Add(a, uint32(l2)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c0 == 7 {
		goto H
	}
	i = K
I:
	if i == 0 {
		j = K
		goto J
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = bi
J:
	if j == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[29])))
	if int32(uint32(q)>>16) != j {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	L = d + bj
	N = q & 65535
	O = N << 3
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c1
	dH = *(*float64)(unsafe.Add(a, uint32(L+O+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dH
K:
	v = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = w
	aw = 4681988791907385344
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ax
	Fn9876(m, l0, b+400, b+384, b+368, b+352)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto j
o:
	if ae == 0 {
		goto f
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b6
	aY = Fn10003(m, b+880)
	a = m.M
	if aY == 0 {
		goto f
	}
	goto e
x:
	g = base.I32_trunc_sat_f64_u(dC)
	goto y
k:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cc
	Fn9162(m, b+1152, b+864, 310360, 3638328)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto A
G:
	Fn10017(m, 42, 96824)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if aj == 1 {
		G = l6
		goto L
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cu
	Fn9067(m, b+1152, b+736)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	G = b + 1152
L:
	f = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	aI = base.F64_convert_i32_u(I & 8)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = aI
	A = aI
	goto D
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		H = 0
		goto O
	}
	aG = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aG)), f)
	if base.F64_lt(z, float64(0)) != 0 {
		goto P
	}
	aH = z
Q:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aH))
O:
	I = H
	goto N
P:
	aH = base.F64_add(z, aG)
	goto Q
E:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cJ
	Fn10157(m, b+1152, b+560, 376, 3638544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	Fn8763(m, b+1056, b+544)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = au
	av = 4688791470348435456
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = au
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cN
	Fn9218(m, b+1232, b+528, b+512, b+496)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cR
	Fn9881(m, b+1152, b+480, b+464)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cT
	goto F
H:
	i = base.I32_trunc_sat_f64_u(dG)
	goto I
l:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c3
	Fn9162(m, b+1152, b+416, 245008, 3638688)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto K
p:
	k = base.I32_trunc_sat_f64_u(dI)
	goto q
g:
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = db
	Fn9162(m, b+1152, b+336, 268064, 3638760)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto s
u:
	n = base.I32_trunc_sat_f64_u(dK)
	goto v
h:
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dv
	Fn9162(m, b+1152, b+240, 310360, 3638976)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn3517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var av, b, aw, ax, A, e, B, v, ay, C, w, x, d, D, az, aA int32
	var E, aB, y, aC, aD, aE, F, aF, aG, aH, g, aI, aJ, aK, aL, aM int32
	var G, j, aN, H, aO, aP, aQ, aR, aS, l, n, I, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, o, p, J, a1, a2, K, a3, a4, a5, a6, a7, L int32
	var f, a8, a9, N, ba, bb, bc, bd, be, q, r, O, P, bf, bg, bh int32
	var c, Q, R, bi, bj, bk, bl, h, bm, bn, bo, bp, i, S, T, bq int64
	var br, bs, bt, bu, U, V, bv, W, bw, X, Y, Z, aa, bx, by, ab int64
	var bz, bA, ac, ad, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ae, bK, bL int64
	var bM, bN, bO, bP, bQ, af, bR, bS, bT, bU, bV, bW, bX, ag, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, ah, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ai, ch, ci, cj, ck, cl, cm, cn, co, cp, aj, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, k, ak, cz, cA, al, cB, cC, cD, cE, cF int64
	var am, cG, cH, cI, cJ, cK, cL, s, t, an, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, cY, ao, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9 int64
	var da, db, ap, aq, dc, ar, as, dd, de, df, at, au, dg, dh, di, dj float64
	var z, u, dk float64
	av = m.G0
	b = av - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aw-(b+1280)) < 131073 {
		goto i
	}
	Fn8678(m, b+1280)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
i:
	c = 0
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
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	B = Fn10106(m, A, 2)
	a = m.M
	v = e + B
	*(*int32)(unsafe.Add(a, uint32(v))) = A
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	da = *(*float64)(unsafe.Add(a, uint32(l3)))
	R = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if R == Q {
		goto p
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bj
	Fn9115(m, b+1264, b+848)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bl
	Fn10116(m, b+832)
	a = m.M
p:
	C = base.I32_trunc_sat_f64_u(da)
	w = e + C
	x = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	d = 0
b:
	if R != 72 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if D <= d {
		goto c
	}
	if uint32(D) <= uint32(d) {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(az) <= uint32(d) {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+aA+d<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = V
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bv
	if base.I32_wrap_i64(V) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(C)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bw
	Fn9424(m, b+1232, b+768, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
s:
	g = d + 1
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	Fn10157(m, b+1072, b+752, 107104, 4559712)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Z
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = by
	Fn9881(m, b+1024, b+736, b+720)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(ab+-1) {
		goto t
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto j
	}
k:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b2
	Fn10157(m, b+1216, b+480, 101728, 4559856)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b6
	Fn9881(m, b+960, b+464, b+448)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(ah+-1) {
		goto u
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+960))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto l
	}
m:
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cy
	Fn10157(m, b+1072, b+272, 262976, 4560000)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = k
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ak
	if k == 0 {
		goto v
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	K = base.I32_trunc_sat_f64_u(dh)
	if k != 7 {
		goto n
	}
	if K != 0 {
		goto n
	}
v:
	Fn10017(m, 42, 97192)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = U
	goto e
c:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if bs != 0 {
		goto w
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.I32_trunc_sat_f64_u(dc) == 0 {
		goto x
	}
w:
	Fn10117(m)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bu
	Fn9116(m, b+1072, b+784)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
x:
	m.G0 = b + 3328
	return
q:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bn
	Fn9207(m, b+1072, b+816)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bp
	db = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	y = e + base.I32_trunc_sat_f64_u(db)
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(aC) < 3 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(aD) <= 2 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aE)+16))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i
h:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(T+-1) {
		goto z
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		g = d
		goto f
	}
	goto c
r:
	if h&4398046511104 != 0 {
		E = b + 1072
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
g:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = S
	goto h
y:
	if i&4398046511104 != 0 {
		F = b + 1040
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
z:
	if T == 0 {
		g = d
		goto f
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = br
	aF = Fn10003(m, b+800)
	a = m.M
	if aF == 0 {
		g = d
		goto f
	}
	goto c
j:
	ac = 4684092157651320832
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ad
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ad
	Fn9900(m, b+1200, b+688, b+672)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bI
	Fn3494(m, b+1184, l1, b+656, b+640)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	G = 2
	Fn9120(m, b+1168, G)
	a = m.M
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	j = e + base.I32_trunc_sat_f64_u(dd)
	aN = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693371692192366592
	de = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = de
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(bJ)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	if H != 0 {
		goto A
	}
	aO = Fn10115(m, 597728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aO)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ae
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bM
	Fn9394(m, b+1072, b+624, 2351760, b+608)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aQ == 0 {
		goto C
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bQ
	Fn10157(m, b+1072, b+592, 111680, 4559784)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = df
	af = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(l0)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bS
	Fn9870(m, b+1072, b+576, b+560, b+544)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = g
	goto b
t:
	if ab == 0 {
		goto k
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bA
	aK = Fn10003(m, b+704)
	a = m.M
	if aK == 0 {
		goto k
	}
	goto j
A:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(H)
	goto B
C:
	l = Fn10049(m, x, 72)
	a = m.M
	n = e + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	I = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bX
	Fn10109(m, l, I, b+528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(l)
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bY
	Fn9301(m, b+1072, b+512, b+496)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	d = g
	goto b
l:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cc
	Fn3494(m, b+1072, l1, b+416, b+400)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ce
	aY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aY == 0 {
		goto D
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cg
	Fn10157(m, b+1072, b+384, 111680, 4559928)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dg
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l0)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ci
	Fn9870(m, b+1072, b+368, b+352, b+336)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cn
E:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cw
	d = g
	goto b
u:
	if ah == 0 {
		goto m
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b8
	aW = Fn10003(m, b+432)
	a = m.M
	if aW == 0 {
		goto m
	}
	goto l
D:
	o = Fn10049(m, x, 72)
	a = m.M
	p = e + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	J = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	co = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	Fn10109(m, o, J, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(o)
	cq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(l0)))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cq
	Fn9301(m, b+1072, b+304, b+288)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cu
	goto E
n:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cA
	Fn10157(m, b+1072, b+256, 97528, 4560072)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = al
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cB
	if al&4294967167 != 67 {
		goto F
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cD
G:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 4693381931394400256
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cG
	di = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = 4693369836766494720
	Fn10143(m, b+1072, 3, b+896)
	a = m.M
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	Fn10157(m, b+1152, b+224, 214592, 4560144)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cL
	Fn10157(m, b+1072, b+208, 128032, 4560216)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if s == 0 {
		goto H
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if s != 7 {
		u = z
		t = s
		goto o
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		u = z
		t = s
		goto o
	}
H:
	u = float64(0)
	t = 7
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = u
	L = 4
	Fn9120(m, b+1120, L)
	a = m.M
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	f = e + base.I32_trunc_sat_f64_u(dk)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cJ)
	a8 = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(a8)
	a9 = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(a9)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4693368118779576320
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = dj
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if N != 0 {
		goto I
	}
	ba = Fn10115(m, 597792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(ba)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cO
	Fn9394(m, b+1072, b+192, 2351832, b+176)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
J:
	if base.I32_wrap_i64(k) != 72 {
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e+K)+12))
	if bc == 0 {
		goto L
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cQ
	Fn10157(m, b+1104, b+96, 111680, 4560288)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	Fn9870(m, b+1072, b+80, b+64, b+48)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	d = g
	goto b
F:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cF
	Fn9072(m, b+1072, b+240)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto G
I:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(N)
	goto J
K:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c3
	Fn10157(m, b+1088, b+160, 111680, 6260856)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c9
	Fn9870(m, b+1072, b+144, b+128, b+112)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	d = g
	goto b
L:
	q = Fn10049(m, x, 72)
	a = m.M
	r = e + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	O = 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + O
	P = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	Fn10109(m, q, P, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(q)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = c1
	Fn9301(m, b+1072, b+O, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	d = g
	goto b
}
func Fn3705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, d, r, i, C, am, an, D, A, B, E, ao, ap int32
	var aq, ar, as, at, au, av, j, k, s, F, aw, ax, ay, az, aA, l int32
	var t, G, aB, aC, aD, aE, aF, n, u, H, aG, I, f, J, aH, aI int32
	var aJ, aK, aL, aM, o, v, K, aN, aO, aP, aQ, aR, p, w, L, aS int32
	var aT, aU, aV, aW, q, x, N, aX, O, g, P, aY, aZ, Q, e, R int32
	var a0, a1, h int32
	var c, S, T, a2, a3, a4, a5, a6, a7, a8, a9, U, V, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, W, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, X, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, Y, b2, b3, Z, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, aa, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, ab, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, ac, cM, cN, ad, cO, cP, cQ, cR, ae int64
	var cS, cT, cU, cV, cW int64
	var y, af, cX, z, ag, cY, cZ, c0, c1, c2, ah, c3, c4, c5, ai, c6 float64
	aj = m.G0
	b = aj - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ak-(b+1504)) < 131073 {
		goto f
	}
	Fn8678(m, b+1504)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	r = d + l1
	y = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[33]))))
	S = base.I64_extend_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = y
	af = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if T != 1 {
		goto h
	}
	if i != 1 {
		goto c
	}
	if base.F64_ne(af, y) != 0 {
		goto c
	}
	h = l3
b:
	cV = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cW
	m.G0 = b + 3568
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = z
	B = A & 255
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if V != 1 {
		goto i
	}
	if B != 1 {
		goto d
	}
	if base.F64_eq(ag, z) != 0 {
		goto e
	}
d:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bj
	Fn10157(m, b+3552, b+784, 222304, 4979040)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	cY = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bm
	Fn10157(m, b+3552, b+768, 222320, 4979112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bp
	Fn10157(m, b+1488, b+752, 128016, 4979184)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = br
	Fn10157(m, b+1472, b+736, 45288, 4979256)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bt
	Fn10157(m, b+1456, b+720, 128016, 4979328)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bv
	Fn10157(m, b+1440, b+704, 45288, 4979400)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	k = Fn10049(m, j, 72)
	a = m.M
	s = d + k
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k + 16
	F = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bx
	Fn10109(m, k, F, b+688)
	a = m.M
	by = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bz
	Fn10109(m, k, 1, b+672)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(k)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bA
	Fn8762(m, b+3552, b+656)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bD
	Fn10157(m, b+1424, b+640, 128016, 4979472)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bF
	Fn10157(m, b+1408, b+624, 222232, 4979544)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bH
	Fn10157(m, b+1392, b+608, 128016, 4979616)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bJ
	Fn10157(m, b+1376, b+592, 222232, 4979688)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = Fn10049(m, j, 72)
	a = m.M
	t = d + l
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l + 16
	G = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bL
	Fn10109(m, l, G, b+576)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	Fn10109(m, l, 1, b+560)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(l)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bO
	Fn8762(m, b+3552, b+544)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bR
	Fn10157(m, b+1360, b+528, 128016, 4979760)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bT
	Fn10157(m, b+1344, b+512, 222240, 4979832)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bV
	Fn10157(m, b+1328, b+496, 128016, 4979904)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bX
	Fn10157(m, b+1312, b+480, 222240, 4979976)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = Fn10049(m, j, 72)
	a = m.M
	u = d + n
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n + 16
	H = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bZ
	Fn10109(m, n, H, b+464)
	a = m.M
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b1
	Fn10109(m, n, 1, b+448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(n)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b2
	Fn8762(m, b+3552, b+432)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	I = 3
	Fn9120(m, b+1296, I)
	a = m.M
	ah = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	f = d + base.I32_trunc_sat_f64_u(ah)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bP)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(b3)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = c0
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = c1
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = c2
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if J != 0 {
		goto j
	}
	aH = Fn10115(m, 663672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aH)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b6
	Fn9394(m, b+3552, b+416, 2420376, b+400)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
k:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	Fn10157(m, b+1280, b+384, 128040, 4980048)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cb
	Fn10157(m, b+1264, b+368, 45288, 4980120)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cd
	Fn10157(m, b+1248, b+352, 128040, 4980192)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cf
	Fn10157(m, b+1232, b+336, 45288, 4980264)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	o = Fn10049(m, j, 72)
	a = m.M
	v = d + o
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o + 16
	K = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ch
	Fn10109(m, o, K, b+320)
	a = m.M
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cj
	Fn10109(m, o, 1, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(o)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ck = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ck
	Fn8761(m, b+3552, b+288)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cn
	Fn10157(m, b+1216, b+272, 128040, 4980336)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cp
	Fn10157(m, b+1200, b+256, 222232, 4980408)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cr
	Fn10157(m, b+1184, b+240, 128040, 4980480)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ct
	Fn10157(m, b+1168, b+224, 222232, 4980552)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	p = Fn10049(m, j, 72)
	a = m.M
	w = d + p
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p + 16
	L = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cv
	Fn10109(m, p, L, b+208)
	a = m.M
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cx
	Fn10109(m, p, 1, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(p)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	cy = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	Fn8761(m, b+3552, b+176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cB
	Fn10157(m, b+1152, b+160, 128040, 4980624)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cD
	Fn10157(m, b+1136, b+144, 222240, 4980696)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cF
	Fn10157(m, b+1120, b+128, 128040, 4980768)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cH
	Fn10157(m, b+1104, b+112, 222240, 4980840)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	q = Fn10049(m, j, 72)
	a = m.M
	x = d + q
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q + 16
	N = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cJ
	Fn10109(m, q, N, b+96)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	Fn10109(m, q, 1, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(q)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	cM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	Fn8761(m, b+3552, b+64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	O = 3
	Fn9120(m, b+1088, O)
	a = m.M
	ai = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	g = d + base.I32_trunc_sat_f64_u(ai)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cz)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(cN)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = c3
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = c4
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = c5
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if P != 0 {
		goto l
	}
	aY = Fn10115(m, 663712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aY)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cQ
	Fn9394(m, b+3552, b+48, 2420448, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
m:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	Q = 4
	Fn9120(m, b+1072, Q)
	a = m.M
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	e = d + base.I32_trunc_sat_f64_u(c6)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bk)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(cR)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cZ
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cY
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ah
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = ai
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if R != 0 {
		goto n
	}
	a0 = Fn10115(m, 663752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(a0)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b))) = cU
	Fn9394(m, b+3552, b+16, 2420520, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	h = b + 1072
	goto b
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[33]))))
	cX = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	A = D
	z = cX
	U = base.I64_extend_i32_u(D) & 255
	goto g
h:
	C = base.I32_wrap_i64(T)
	if C&-129 != 67 {
		goto o
	}
	if i&127 == 67 {
		goto p
	}
o:
	if C != i {
		A = i
		z = y
		U = S
		goto g
	}
	if i != 4 {
		goto q
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a5
	am = Fn10146(m, b+912, b+896)
	a = m.M
	if am != 0 {
		goto c
	}
	h = l3
	goto b
p:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a9
	an = Fn10130(m, b+880, b+864)
	a = m.M
	if an != 0 {
		h = l3
		goto b
	}
	goto c
q:
	if base.I32_trunc_sat_f64_u(af) != base.I32_trunc_sat_f64_u(y) {
		goto c
	}
	h = l3
	goto b
e:
	h = l2
	goto b
i:
	E = base.I32_wrap_i64(V)
	if E&-129 != 67 {
		goto r
	}
	if B&127 == 67 {
		goto s
	}
r:
	if E != B {
		goto d
	}
	if A&255 != 4 {
		goto t
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bd
	ao = Fn10146(m, b+848, b+832)
	a = m.M
	if ao == 0 {
		goto e
	}
	goto d
s:
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bh
	ap = Fn10130(m, b+816, b+800)
	a = m.M
	if ap != 0 {
		goto e
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(ag) != base.I32_trunc_sat_f64_u(z) {
		goto d
	}
	goto e
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(J)
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(P)
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(R)
	h = b + 1072
	goto b
}
func Fn4078(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aA, b, aB, aC, e, K, aD, aE, L, aF, N, h, O, t, aG, aH int32
	var aI, P, aJ, aK, aL, aM, aN, aO, aP, u, aQ, aR, aS, Q, g, R int32
	var aT, aU, aV, aW, aX, aY, aZ, S, T, i, U, v, a0, a1, a2, V int32
	var a3, a4, a5, a6, a7, W, X, j, Y, w, a8, a9, ba, Z, bb, bc int32
	var bd, be, aa, ab, k, ac, x, bf, bg, bh, ad, bi, bj, bk, bl int32
	var c, bm, bn, bo, bp, ae, bq, br, l, bs, y, af, bt, bu, z, bv int64
	var bw, bx, by, ag, ah, bz, bA, bB, bC, ai, aj, ak, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, al, bN, bO, bP, bQ, am, bR, bS, bT, bU int64
	var bV, bW, an, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, ao, cc, cd, r, ce, cf, s, cg, ch, ap, n, ci, A, aq int64
	var cj, ck, B, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, ar, o, cF, C, as, cG, cH, D, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, p, c0, E, at, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, de, F int64
	var d, df, dg, au, dh, di, av, dj, G, dk, dl, dm, dn, aw, do, dp float64
	var dq, dr, f, q, ds, dt, du, ax, dv, H, dw, dx, ay, dy, I, dz float64
	var dA, az, dB, J float64
	aA = m.G0
	b = aA - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aB-(b+944)) < 131073 {
		goto n
	}
	Fn8678(m, b+944)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bn
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = float64(0)
E:
	if K == 72 {
		goto F
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bp
	Fn9872(m, b+896, b+688)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(ae) == 4 {
		goto G
	}
	if ae == 1 {
		L = b + 896
		goto H
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = br
	Fn9067(m, b+816, b+672)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	L = b + 816
H:
	df = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(d, base.F64_add(df, float64(-1))) == 0 {
		goto o
	}
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	if K&-129 != 67 {
		goto J
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b3
	Fn9060(m, b+816, b+528, b+512)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b5
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if ao == 0 {
		goto p
	}
	if ao != 7 {
		goto K
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(dr) == 0 {
		goto p
	}
K:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cd
	Fn10157(m, b+816, b+352, 130592, 3662880)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = r
	f = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = f
	ce = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cf
	Fn10157(m, b+816, b+336, 45288, 3662952)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+816))
	s = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = q
	cg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = s
	if base.I32_wrap_i64(s) == 0 {
		goto L
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+936))
	ar = ch
M:
	W = base.I32_wrap_i64(ar)
	if W != 72 {
		goto N
	}
	if r != 1 {
		goto h
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto q
	}
	j = base.I32_trunc_sat_f64_u(f)
O:
	if 2147483646 < uint32(j) {
		goto r
	}
	if base.F64_ne(f, base.F64_convert_i32_u(j)) != 0 {
		goto r
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+928))
	Y = base.I32_trunc_sat_f64_u(dw)
	w = e + Y
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a8) <= uint32(j) {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(a9) <= uint32(j) {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+ba+j<<3)))
	if o == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(o) {
		goto P
	}
	D = 1
	I = base.F64_reinterpret_i64(o)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = I
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if aa != 72 {
		goto Q
	}
	if s != 1 {
		goto j
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto t
	}
	k = base.I32_trunc_sat_f64_u(q)
R:
	if 2147483646 < uint32(k) {
		goto u
	}
	if base.F64_ne(q, base.F64_convert_i32_u(k)) != 0 {
		goto u
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ac = base.I32_trunc_sat_f64_u(dz)
	x = e + ac
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bf) <= uint32(k) {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bg) <= uint32(k) {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+bh+k<<3)))
	if p == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(p) {
		goto S
	}
	F = 1
	J = base.F64_reinterpret_i64(p)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = J
T:
	d = base.F64_add(d, float64(1))
	goto E
a:
	return
w:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bM
	Fn9878(m, b+832, b+496, b+480)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if al == 0 {
		goto x
	}
	if al != 7 {
		goto U
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(dn) == 0 {
		goto x
	}
U:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bO
	Fn10157(m, b+816, b+464, 130592, 3663024)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	aw = *(*float64)(unsafe.Add(a, uint32(b)+816))
	am = *(*int64)(unsafe.Add(a, uint32(b)+824))
	Fn10157(m, l0, b+448, 45288, 3663096)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aw
	bR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bS
	do = *(*float64)(unsafe.Add(a, uint32(l0)))
	bT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Q = 3
	Fn9120(m, b+816, Q)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	dp = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = e + base.I32_trunc_sat_f64_u(dp)
	dq = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = dq
	bW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bT)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = aw
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = do
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	if R != 0 {
		goto V
	}
	aT = Fn10115(m, 317032)
	a = m.M
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aT)
	bX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	Fn9394(m, b+816, b+432, 2227704, b+416)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
W:
	m.G0 = b + 2992
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	dm = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_add(dm, float64(-1))
	goto w
o:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = d
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bC
	Fn9872(m, b+912, b+624)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if base.I32_wrap_i64(ai) != 4 {
		goto X
	}
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ak
	bD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	Fn9070(m, b+816, 1, b+592, b+576)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bG
	goto w
G:
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ah
	bz = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ah
	Fn9070(m, b+816, 1, b+656, b+640)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_lt(d, dl) != 0 {
		goto I
	}
	goto o
F:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	dg = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(dg))))
	au = base.F64_convert_i32_u(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = au
	if base.F64_lt(d, base.F64_add(au, float64(-1))) == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto y
	}
	h = base.I32_trunc_sat_f64_u(d)
Z:
	if 2147483646 < uint32(h) {
		goto z
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto z
	}
	dh = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = base.I32_trunc_sat_f64_u(dh)
	t = e + O
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aG) <= uint32(h) {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aH) <= uint32(h) {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+aI+h<<3)))
	if l == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto aa
	}
	z = 1
	G = base.F64_reinterpret_i64(l)
A:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = G
	goto g
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	dk = *(*float64)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(dk))))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(aL)
	u = b + 912
	goto k
y:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ab
	}
	N = 0
ac:
	h = N
	goto Z
ab:
	N = -1
	goto ac
z:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	Fn9878(m, b+880, b+400, b+384)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(O)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bt
	Fn9424(m, b+816, b+368, h)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+816))
	z = bu
	G = dj
	goto A
aa:
	if l&4398046511104 == 0 {
		goto ad
	}
	P = b + 816
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	di = *(*float64)(unsafe.Add(a, uint32(b)+816))
	y = bs
	av = di
ae:
	if base.I32_wrap_i64(y) != 0 {
		z = y
		G = av
		goto A
	}
	goto d
ad:
	y = int64(uint64(l)>>43) & 255
	av = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto ae
X:
	if ai == 1 {
		u = b + 912
		goto k
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	Fn9067(m, b+816, b+608)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	u = b + 816
	goto k
x:
	Fn10017(m, 42, 96968)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(R)
	goto W
J:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b9
	Fn9878(m, b+816, b+560, b+544)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cb
	goto g
p:
	Fn10017(m, 42, 96968)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+936))
	ds = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ds) != 0 {
		ar = ap
		goto M
	}
	S = base.I32_wrap_i64(ap)
	if S != 72 {
		goto af
	}
	if r != 1 {
		goto l
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto B
	}
	i = base.I32_trunc_sat_f64_u(f)
ag:
	if 2147483646 < uint32(i) {
		goto C
	}
	if base.F64_ne(f, base.F64_convert_i32_u(i)) != 0 {
		goto C
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+928))
	U = base.I32_trunc_sat_f64_u(dt)
	v = e + U
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(a0) <= uint32(i) {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(a1) <= uint32(i) {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+a2+i<<3)))
	if n == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(n) {
		goto ah
	}
	B = 1
	H = base.F64_reinterpret_i64(n)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = H
m:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cE
	goto T
l:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cA
	Fn9878(m, b+816, b+64, b+48)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cC
	goto m
af:
	if S&-129 != 67 {
		goto l
	}
	if r != 1 {
		goto l
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cu
	Fn9060(m, b+816, b+96, b+80)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cw
	goto m
B:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ai
	}
	T = 0
aj:
	i = T
	goto ag
ai:
	T = -1
	goto aj
C:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	Fn9878(m, b+816, b+32, b+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cq
	goto m
e:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(U)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	cj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = cj
	Fn9424(m, b+816, b, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	dv = *(*float64)(unsafe.Add(a, uint32(b)+816))
	B = ck
	H = dv
	goto D
ah:
	if n&4398046511104 == 0 {
		goto ak
	}
	V = b + 816
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+824))
	du = *(*float64)(unsafe.Add(a, uint32(b)+816))
	A = ci
	ax = du
al:
	if base.I32_wrap_i64(A) != 0 {
		B = A
		H = ax
		goto D
	}
	goto e
ak:
	A = int64(uint64(n)>>43) & 255
	ax = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto al
h:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cX
	Fn9878(m, b+816, b+288, b+272)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cZ
	goto i
N:
	if W&-129 != 67 {
		goto h
	}
	if r != 1 {
		goto h
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cR
	Fn9060(m, b+816, b+320, b+304)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cT
	goto i
q:
	if base.F64_gt(f, float64(0)) != 0 {
		goto am
	}
	X = 0
an:
	j = X
	goto O
am:
	X = -1
	goto an
r:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cL
	Fn9878(m, b+816, b+256, b+240)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cN
	goto i
b:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(Y)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	cG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cG
	Fn9424(m, b+816, b+224, j)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+816))
	D = cH
	I = dy
	goto s
P:
	if o&4398046511104 == 0 {
		goto ao
	}
	Z = b + 816
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	dx = *(*float64)(unsafe.Add(a, uint32(b)+816))
	C = cF
	ay = dx
ap:
	if base.I32_wrap_i64(C) != 0 {
		D = C
		I = ay
		goto s
	}
	goto b
ao:
	C = int64(uint64(o)>>43) & 255
	ay = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto ap
f:
	de = *(*int64)(unsafe.Add(a, uint32(b)+824))
	dB = *(*float64)(unsafe.Add(a, uint32(b)+816))
	F = de
	J = dB
	goto v
j:
	da = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	Fn9878(m, b+816, b+176, b+160)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto f
Q:
	if aa&-129 != 67 {
		goto j
	}
	if s != 1 {
		goto j
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c9
	Fn9060(m, b+816, b+208, b+192)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto f
t:
	if base.F64_gt(q, float64(0)) != 0 {
		goto aq
	}
	ab = 0
ar:
	k = ab
	goto R
aq:
	ab = -1
	goto ar
u:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c5
	Fn9878(m, b+816, b+144, b+128)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
c:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(ac)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c1
	Fn9424(m, b+816, b+112, k)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto f
S:
	if p&4398046511104 == 0 {
		goto as
	}
	ad = b + 816
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	dA = *(*float64)(unsafe.Add(a, uint32(b)+816))
	E = c0
	az = dA
at:
	if base.I32_wrap_i64(E) != 0 {
		F = E
		J = az
		goto v
	}
	goto c
as:
	E = int64(uint64(p)>>43) & 255
	az = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto at
}
func Fn4557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aS, b, aT, aU, aV, g, d, aW, e, c, B, aX, aY, D, h, aZ int32
	var E, a0, a1, a2, a3, F, G, a4, a5, H, a6, I, J, a7, a8, K int32
	var a9, L, N, ba, bb, O, bc, P, Q, bd, be, R, bf, S, T, bg int32
	var bh, U, bi, V, W, bj, bk, X, bl, Y, Z, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, C, bA, bB, bC, bD, bE, bF int32
	var bG int32
	var f, aa, bH, bI, bJ, ab, ac, bK, bL, bM, bN, ad, bO, i, bP, bQ int64
	var bR, bS, ae, j, bT, af, ag, k, bU, ah, ai, l, bV, aj, ak, n int64
	var bW, al, am, o, bX, an, ao, p, bY, ap, aq, q, bZ, ar, as, r int64
	var b0, at, au, s, b1, av, aw, t, b2, ax, ay, u, b3, az, v, b4 int64
	var aA, aB, w, b5, aC, b6, b7, aD, x, b8, aE, y, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, ci, cj, aF, ck, cl, aG, aH, aI, cm, cn, aJ int64
	var aK, aL, z, co, cp, cq, aM, cr, cs, aN, aO, aP, A, ct, cu, cv int64
	var aQ, aR int64
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL float64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 float64
	_ = aV
	aS = m.G0
	b = aS - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aT-(b+1280)) < 131073 {
		goto b
	}
	Fn8678(m, b+1280)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	aV = 0
	g = *(*int32)(unsafe.Add(a, _consts[38]))
	d = Fn10114(m, l1, 22)
	a = m.M
	aW = Fn10113(m, g+4578, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + e
	B = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(aW)
	Fn10056(m, d)
	a = m.M
	aX = Fn10113(m, g+4580, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(aX)
	Fn10056(m, d)
	a = m.M
	aY = Fn10113(m, g+4598, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(aY)
	Fn10056(m, d)
	a = m.M
	D = 2
	Fn9120(m, b+1248, D)
	a = m.M
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	h = e + base.I32_trunc_sat_f64_u(cw)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aZ)
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	if E != 0 {
		goto c
	}
	a0 = Fn10115(m, 517968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(a0)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bJ
	Fn9394(m, b+1264, b+816, 2314680, b+800)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
d:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ab
	ac = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ac
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ab
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bN
	Fn9304(m, b+1264, b+784, b+768, b+752)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ad
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bO
	if base.I32_wrap_i64(ad) == 0 {
		goto e
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	Fn9166(m, b+1120, b+736, 6328, b+720, 4430328, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(F)
	G = e + F
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(G)+2992)))
	cx = *(*float64)(unsafe.Add(a, uint32(G)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ae
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ae
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	Fn9881(m, b+1120, b+704, b+688)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	af = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = cy
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	H = e + a5
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(H)+3008)))
	cz = *(*float64)(unsafe.Add(a, uint32(H)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ag
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bU
	Fn9881(m, b+1120, b+672, b+656)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = cA
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(I)
	J = e + I
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(J)+2752)))
	cB = *(*float64)(unsafe.Add(a, uint32(J)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ai
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bV
	Fn9881(m, b+1120, b+640, b+624)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = cC
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	K = e + a8
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(K)+3520)))
	cD = *(*float64)(unsafe.Add(a, uint32(K)+3512))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ak
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bW
	Fn9881(m, b+1120, b+608, b+592)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	al = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = cE
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(L)
	N = e + L
	am = int64(*(*uint8)(unsafe.Add(a, uint32(N)+3344)))
	cF = *(*float64)(unsafe.Add(a, uint32(N)+3336))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = am
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bX
	Fn9881(m, b+1120, b+576, b+560)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	an = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = cG
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	O = e + bb
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(O)+3536)))
	cH = *(*float64)(unsafe.Add(a, uint32(O)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ao
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bY
	Fn9881(m, b+1120, b+544, b+528)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = cI
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(P)
	Q = e + P
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+2976)))
	cJ = *(*float64)(unsafe.Add(a, uint32(Q)+2968))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aq
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bZ
	Fn9881(m, b+1120, b+512, b+496)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = cK
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	R = e + be
	as = int64(*(*uint8)(unsafe.Add(a, uint32(R)+3360)))
	cL = *(*float64)(unsafe.Add(a, uint32(R)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cL
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b0
	Fn9881(m, b+1232, b+480, b+464)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = cM
	at = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(at)
	if uint32(base.I32_wrap_i64(at)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(S)
	T = e + S
	au = int64(*(*uint8)(unsafe.Add(a, uint32(T)+3408)))
	cN = *(*float64)(unsafe.Add(a, uint32(T)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = au
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b1
	Fn9881(m, b+1120, b+448, b+432)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	av = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = cO
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	U = e + bh
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(U)+3568)))
	cP = *(*float64)(unsafe.Add(a, uint32(U)+3560))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aw
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b2
	Fn9881(m, b+1120, b+416, b+400)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = cQ
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(V)
	W = e + V
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(W)+3584)))
	cR = *(*float64)(unsafe.Add(a, uint32(W)+3576))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cR
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ay
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b3
	Fn9881(m, b+1216, b+384, b+368)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	X = e + bk
	az = int64(*(*uint8)(unsafe.Add(a, uint32(X)+3600)))
	cS = *(*float64)(unsafe.Add(a, uint32(X)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = az
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b4
	Fn9881(m, b+1120, b+352, b+336)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = cT
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(Y)
	Z = e + Y
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+3472)))
	cU = *(*float64)(unsafe.Add(a, uint32(Z)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aB
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b5
	Fn9881(m, b+1120, b+320, b+304)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = cV
	if uint32(base.I32_wrap_i64(aC)) < 3 {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b7
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cW = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cW
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b8
	Fn9881(m, b+1200, b+288, b+272)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn10113(m, g+4582, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(bo)
	aE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aE
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cb
	Fn9870(m, b+1168, b+256, b+240, b+224)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bq == 0 {
		goto r
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	Fn9166(m, b+1120, b+208, 6328, b+192, 4434432, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ch
	Fn10157(m, b+1264, b+176, 516744, 4435440)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cj
	Fn4558(m, b+1120, d, b+160)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = cX
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	Fn10157(m, b+1120, b+144, 516872, 4435512)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	Fn4558(m, b+1120, d, b+128)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(aI)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = cY
	if uint32(base.I32_wrap_i64(aI)) < 3 {
		goto t
	}
	Fn10056(m, d)
	a = m.M
t:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cn
	Fn10157(m, b+1120, b+112, 486256, 4435584)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aJ
	bx = Fn10113(m, g+4595, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(bx)
	aL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aL
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	co = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	Fn9870(m, b+1120, b+96, b+80, b+64)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(aM)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = cZ
	if uint32(base.I32_wrap_i64(aM)) < 3 {
		goto u
	}
	Fn10056(m, d)
	a = m.M
u:
	bz = Fn10113(m, g+4599, 0)
	a = m.M
	C = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = base.F64_convert_i32_u(bz)
	Fn10056(m, d)
	a = m.M
	bA = Fn10113(m, g+4600, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = base.F64_convert_i32_u(bA)
	Fn10056(m, d)
	a = m.M
	bB = Fn10113(m, g+4601, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = base.F64_convert_i32_u(bB)
	Fn10056(m, d)
	a = m.M
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	Fn10157(m, b+1120, b+48, 486280, 4439112)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aN
	bD = Fn10113(m, g+4603, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(bD)
	aP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aP
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	Fn9870(m, b+1120, b+32, b+16, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = c0
	if uint32(base.I32_wrap_i64(aQ)) < 3 {
		goto v
	}
	Fn10056(m, d)
	a = m.M
v:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	m.G0 = b + 3328
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(E)
	goto d
r:
	Fn10017(m, 42, 96824)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aA, b, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, v, a2, a3 int32
	var a4, w, a5, x, y, e, z, a6, a7, a8, a9, ba, A, bb, bc, j int32
	var bd, be, k, bf, bg, B, C, f, D, bh, bi, bj, bk, bl, bm, bn int32
	var E, F, g, G, bo, bp, d, bq int32
	var c, l, br, bs, bt, H, bu, bv, bw, bx, by, bz, bA, bB, I, J int64
	var bC, bD, bE, bF, bG, bH, K, L, bI, bJ, bK, bL, bM, bN, n, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, N, O, bZ, b0, b1, b2 int64
	var b3, b4, P, Q, R, b5, b6, b7, b8, S, T, b9, ca, U, V, cb int64
	var cc, o, cd, W, ce, cf, X, cg, ch, p, Y, ci, cj, ck, cl, q int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, Z, cw, cx, cy, cz, cA int64
	var aa, ab, cB, cC, r, cD, cE, cF, cG, cH, cI, cJ, ac, cK, cL, ad int64
	var cM, cN, ae, af, cO, cP, cQ, ag, cR, cS, cT, cU, cV, ah, ai, cW int64
	var cX, s, t, cY, cZ, c0, h, c1, c2, c3, c4, c5, aj, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg int64
	var ak, al, am, an, ao, ap, aq, ar, dh, as, at, au, av, aw, di, dj float64
	var ax, dk, dl, u, dm, dn, do, ay, az, dp, i, dq, dr float64
	aA = m.G0
	b = aA - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aB-(b+1104)) < 131073 {
		goto j
	}
	Fn8678(m, b+1104)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
j:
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
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = l
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = br
	if 1 < uint64(l+-1) {
		goto r
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l3)))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		goto d
	}
b:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(R+-1) {
		goto s
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto e
	}
t:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = T
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ca
	Fn10157(m, b+896, b+480, 97528, 3836616)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	aZ = Fn10129(m, b+464, 102208, 10)
	a = m.M
	if aZ == 0 {
		goto u
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cc
	Fn10157(m, b+896, b+448, 128032, 3836688)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = o
	cd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cd
	if o == 0 {
		goto v
	}
	if o != 7 {
		goto k
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.I32_trunc_sat_f64_u(dh) != 0 {
		goto k
	}
v:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = W
	v = 0
	at = float64(0)
w:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ch
	Fn10157(m, b+896, b+416, 128032, 3836832)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = p
	au = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = au
	if p == 0 {
		goto x
	}
	if p != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(au) != 0 {
		goto l
	}
x:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Y
y:
	q = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = q
	cm = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cm
	if 1 < uint64(q+-1) {
		goto z
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) != 1 {
		goto f
	}
m:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cu
	x = 2
	Fn9120(m, b+944, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	di = *(*float64)(unsafe.Add(a, uint32(b)+944))
	e = y + base.I32_trunc_sat_f64_u(di)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = at
	dj = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = dj
	cv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cv)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[40])))
	if z != 0 {
		goto A
	}
	a6 = Fn10115(m, 444840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(a6)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	cw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cy
	Fn9394(m, b+896, b+352, 2262048, b+336)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = b + 944
c:
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = da
B:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bq == 0 {
		goto C
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = de
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 3152
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(H+-1) {
		goto D
	}
	am = *(*float64)(unsafe.Add(a, uint32(l4)))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto n
	}
	goto b
r:
	if l == 0 {
		goto d
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bt
	aD = Fn10003(m, b+800)
	a = m.M
	if aD != 0 {
		goto b
	}
	goto d
n:
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bx
	Fn10157(m, b+1072, b+768, 97528, 3836040)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bz
	aG = Fn10129(m, b+752, 107264, 18)
	a = m.M
	if aG == 0 {
		goto E
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bB
	Fn10157(m, b+896, b+736, 111736, 3836112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = I
	goto b
D:
	if H == 0 {
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bv
	aE = Fn10003(m, b+784)
	a = m.M
	if aE == 0 {
		goto b
	}
	goto n
E:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bD
	aI = Fn10129(m, b+720, 97912, 20)
	a = m.M
	if aI != 0 {
		goto F
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bF
	aJ = Fn10129(m, b+704, 97960, 17)
	a = m.M
	if aJ == 0 {
		goto G
	}
F:
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	Fn10157(m, b+896, b+688, 127160, 3836184)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = K
	goto b
G:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bJ
	aL = Fn10129(m, b+672, 106168, 14)
	a = m.M
	if aL != 0 {
		goto H
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bL
	aM = Fn10129(m, b+656, 99304, 13)
	a = m.M
	if aM == 0 {
		goto I
	}
H:
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bN
	Fn10157(m, b+896, b+640, 130528, 3836256)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = n
	bO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bO
	if 1 < uint64(n+-1) {
		goto J
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto o
	}
h:
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bY
	Fn10157(m, b+896, b+560, 130592, 3836472)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = N
	goto b
I:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b0
	aT = Fn10129(m, b+544, 99256, 20)
	a = m.M
	if aT != 0 {
		goto K
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b2
	aU = Fn10129(m, b+528, 97536, 21)
	a = m.M
	if aU == 0 {
		goto b
	}
K:
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	Fn10157(m, b+896, b+512, 130592, 3836544)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = P
	goto b
o:
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bS
	Fn10157(m, b+1056, b+608, 130592, 3836328)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bU
	Fn10157(m, b+1040, b+592, 97528, 3836400)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bW
	aR = Fn10129(m, b+576, 102240, 13)
	a = m.M
	if aR == 0 {
		goto b
	}
	goto h
J:
	if n == 0 {
		goto h
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bQ
	aO = Fn10003(m, b+624)
	a = m.M
	if aO == 0 {
		goto h
	}
	goto o
e:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aX == 0 {
		goto L
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto g
s:
	if R == 0 {
		goto e
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b6
	aW = Fn10003(m, b+496)
	a = m.M
	if aW != 0 {
		goto t
	}
	goto e
L:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto g
u:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cA
	Fn10157(m, b+896, b+320, 97528, 3837048)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	a9 = Fn10129(m, b+304, 106768, 11)
	a = m.M
	if a9 == 0 {
		goto M
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cC
	Fn10157(m, b+896, b+288, 128032, 3837120)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = r
	cD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cD
	ax = float64(0)
	A = 0
	if r == 0 {
		j = A
		u = ax
		goto p
	}
	if r != 7 {
		goto N
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(dk) == 0 {
		j = A
		u = ax
		goto p
	}
N:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cF
	Fn10157(m, b+896, b+272, 128016, 3837192)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+904)))
	dl = *(*float64)(unsafe.Add(a, uint32(b)+896))
	j = bc
	u = dl
p:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cH
	Fn10157(m, b+992, b+256, 111736, 3837264)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cJ
	Fn10157(m, b+976, b+240, 368, 3837336)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if k < 6 {
		goto i
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dm) == 0) != 0 {
		goto i
	}
	if k|128 == 195 {
		goto i
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ac
	cK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cL
	ad = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	Fn9293(m, b+960, b+224, b+208)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
O:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ae
	af = 4682414302907334656
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	cO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cP
	Fn9233(m, b+944, b+192, b+176)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	B = 2
	Fn9120(m, b+928, B)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	dn = *(*float64)(unsafe.Add(a, uint32(b)+928))
	f = C + base.I32_trunc_sat_f64_u(dn)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = u
	do = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = do
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cQ)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(B)
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[41])))
	if D != 0 {
		goto P
	}
	bh = Fn10115(m, 444872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bh)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	cR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cT
	Fn9394(m, b+896, b+160, 2262120, b+144)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = b + 928
	goto c
k:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cf
	Fn10157(m, b+896, b+432, 128016, 3836760)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = X
	as = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = as
	v = base.I32_wrap_i64(X)
	at = as
	goto w
l:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cj
	Fn10157(m, b+976, b+400, 222320, 3836904)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cl
	goto y
f:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cq
	w = 368
	Fn10157(m, b+960, b+w, w, 3836976)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cs
	goto m
z:
	if q == 0 {
		goto f
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = co
	a4 = Fn10003(m, b+384)
	a = m.M
	if a4 != 0 {
		goto m
	}
	goto f
A:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(z)
	d = b + 944
	goto c
M:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cV
	Fn10157(m, b+896, b+128, 97528, 3837408)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	bk = Fn10129(m, b+112, 102240, 13)
	a = m.M
	if bk == 0 {
		goto B
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cX
	Fn10157(m, b+896, b+96, 128032, 3837480)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = s
	ay = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ay
	az = float64(0)
	t = 0
	if s == t {
		h = t
		i = az
		goto q
	}
	if s != 7 {
		goto Q
	}
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		h = t
		i = az
		goto q
	}
Q:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	Fn10157(m, b+992, b+80, 128016, 3837552)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	dp = *(*float64)(unsafe.Add(a, uint32(b)+992))
	h = c0
	i = dp
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = i
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c2
	Fn10157(m, b+976, b+64, 3152, 3837624)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c4
	E = 2
	Fn9120(m, b+944, E)
	a = m.M
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+944))
	g = F + base.I32_trunc_sat_f64_u(dq)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = i
	dr = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = dr
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(c5)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(E)
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	if G != 0 {
		goto R
	}
	bo = Fn10115(m, 444904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(bo)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c8
	Fn9394(m, b+896, b+48, 2262192, b+32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	d = b + 944
	goto c
i:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cN
	goto O
P:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(D)
	d = b + 928
	goto c
R:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(G)
	d = b + 944
	goto c
C:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dg
	goto g
}
func Fn5885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var ay, a, az, aA, aB, aC, aD, aE, aF, e, v, o, d, w, aG, aH int32
	var x, aI, p, aJ, aK, aL, y, aM, aN, aO, j, l, aP, z, q, k int32
	var aQ, aR, aS, A, B, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, C int32
	var a3, D, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn int32
	var c, E, F, G, bo, bp, bq, br, H, I, bs, bt, bu, bv, f, bw int64
	var bx, by, bz, g, J, K, bA, bB, bC, bD, bE, L, N, bF, O, bG int64
	var bH, r, P, Q, bI, bJ, R, S, s, T, n, h, t, U, bK, bL int64
	var V, bM, bN, bO, bP, bQ, bR, W, X, bS, bT, bU, bV, Y, Z, bW int64
	var bX, bY, bZ, aa, ab, b0, b1, b2, b3, ac, ad, b4, ae, b5, b6, b7 int64
	var i, af, ag, b8, ah, b9, ca, cb, u, cc, cd, ai, ce, cf, cg, ch int64
	var aj, ak, al, am, ci, cj, an, ck, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ao, ap, cU, cV, cW int64
	var cX, aq, ar, as, at, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, au, av, c8, c9, da, aw, ax float64
	ay = m.G0
	a = ay - 3392
	m.G0 = a
	if 33030144 <= uint32(a+1344) {
		goto n
	}
	az = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(az-(a+1344)) < 131073 {
		goto n
	}
	Fn8678(m, a+1344)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
n:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = E
	F = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = F
	G = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	Fn9121(m, l0, a+832, a+816, a+800)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bp
	Fn10157(m, a+1328, a+784, 127048, 5189208)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = br
	Fn10157(m, a+1312, a+768, 622128, 5189280)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = H
	c6 = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	I = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1320)))
	if I == 72 {
		goto u
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bt
	Fn9115(m, a+1296, a+752)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bv
	Fn10116(m, a+736)
	b = m.M
u:
	aF = 0
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	v = base.I32_trunc_sat_f64_u(c6)
	o = e + v
	d = aF
b:
	if I != 72 {
		goto v
	}
	w = *(*int32)(unsafe.Add(b, uint32(o)))
	if w <= d {
		goto c
	}
	if uint32(w) <= uint32(d) {
		goto d
	}
	aG = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(aG) <= uint32(d) {
		goto d
	}
	aH = *(*int32)(unsafe.Add(b, uint32(o)+4))
	f = *(*int64)(unsafe.Add(b, uint32(e+aH+d<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = f
e:
	N = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = N
	bF = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bF
	if base.I32_wrap_i64(N) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(v)
	O = 72
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = O
	bG = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bG
	Fn9424(m, a+1264, a+672, d)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
x:
	j = d + 1
f:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bH
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = r
	P = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = P
	l = base.I32_wrap_i64(P)
	if uint32(l+-80) < 12 {
		t = r
		goto o
	}
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	Q = 0
	if l == 72 {
		n = Q
		goto p
	}
	if l == 195 {
		n = Q
		goto p
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bJ
	Fn9115(m, a+992, a+656)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = R
	Fn10116(m, a+640)
	b = m.M
	da = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	z = base.I32_trunc_sat_f64_u(da)
	s = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	T = s & 4294967295
	if T != 0 {
		goto q
	}
	if z != 0 {
		goto q
	}
	n = s
p:
	if l != 72 {
		t = n
		goto o
	}
	q = base.I32_trunc_sat_f64_u(c9)
	k = e + q
	aQ = *(*int32)(unsafe.Add(b, uint32(k)))
	if aQ == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if aR == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(b, uint32(k)+4))
	h = *(*int64)(unsafe.Add(b, uint32(e+aS)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = h
h:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ad
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = b4
	if base.I32_wrap_i64(ad) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = base.F64_convert_i32_u(q)
	ae = 72
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ae
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = b5
	Fn9424(m, a+1232, a+624, 0)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
z:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = b7
	a0 = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(a0) < 2 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if uint32(a1) <= 1 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(k)+4))
	i = *(*int64)(unsafe.Add(b, uint32(e+a2)+8))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = i
j:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ag
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = b8
	if base.I32_wrap_i64(ag) != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = base.F64_convert_i32_u(q)
	ah = 72
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ah
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b9
	Fn9424(m, a+1216, a+608, 1)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
B:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cb
	u = n
r:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cd
	D = 0
	ai = u
C:
	if ai != 0 {
		goto D
	}
	if D == 0 {
		goto E
	}
D:
	Fn10117(m)
	b = m.M
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cf
	Fn9116(m, a+992, a+432)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
E:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ch
	Fn10157(m, a+992, a+416, 622144, 5189352)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aj
	Fn10157(m, a+992, a+400, 139696, 5189424)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = al
	a7 = Fn10129(m, a+384, 268120, 5)
	b = m.M
	if a7 == 0 {
		d = j
		goto b
	}
	ci = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cj
	Fn8778(m, a+848, a+368)
	b = m.M
	an = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if 1 < uint64(an+-1) {
		goto F
	}
	aw = *(*float64)(unsafe.Add(b, uint32(a)+848))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto k
	}
s:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cR
	Fn10157(m, a+1200, a+144, 622144, 5189928)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cT
	Fn10157(m, a+992, a+128, 268120, 5190000)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ao
	Fn10157(m, a+1168, a+112, 111736, 5190072)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cX
	Fn10157(m, a+992, a+96, 622144, 5190144)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aq
	Fn10157(m, a+992, a+80, 142488, 5190216)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = at
	cY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = as
	Fn9900(m, a+1104, a+64, a+48)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a))) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c5
	Fn8759(m, a+992, a+32, a+16, a)
	b = m.M
	bn = m.ExcPending
	if bn == 0 {
		d = j
		goto b
	}
a:
	return
d:
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = L
	goto e
c:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if bC != 0 {
		goto G
	}
	c8 = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	if base.I32_trunc_sat_f64_u(c8) == 0 {
		goto H
	}
G:
	Fn10117(m)
	b = m.M
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bE
	Fn9116(m, a+992, a+688)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
H:
	m.G0 = a + 3392
	return
v:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bx
	Fn9207(m, a+992, a+720)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bz
	c7 = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	p = e + base.I32_trunc_sat_f64_u(c7)
	aJ = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(aJ) < 3 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(aK) <= 2 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(b, uint32(p)+4))
	g = *(*int64)(unsafe.Add(b, uint32(e+aL)+16))
	if g == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(g) {
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = g
m:
	K = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if 1 < uint64(K+-1) {
		goto J
	}
	au = *(*float64)(unsafe.Add(b, uint32(a)+960))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		j = d
		goto f
	}
	goto c
w:
	if f&4398046511104 != 0 {
		x = a + 992
		*(*int64)(unsafe.Add(b, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
l:
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = J
	goto m
I:
	if g&4398046511104 != 0 {
		y = a + 960
		*(*int64)(unsafe.Add(b, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto m
J:
	if K == 0 {
		j = d
		goto f
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bB
	aM = Fn10003(m, a+704)
	b = m.M
	if aM == 0 {
		j = d
		goto f
	}
	goto c
g:
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ac
	goto h
t:
	if B != 67 {
		goto K
	}
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = Y
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = Z
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = Z
	Fn9060(m, a+992, a+464, a+448)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bZ
	u = t
	goto r
L:
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = W
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = X
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = X
	Fn9060(m, a+992, a+528, a+512)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bV
	goto t
q:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bN
	Fn9207(m, a+992, a+592)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bP
	Fn9207(m, a+992, a+576)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bR
	D = base.B2i32(T == 0) | base.B2i32(z != 0)
	ai = s
	goto C
o:
	B = l & -129
	if B == 67 {
		goto L
	}
	U = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = U
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bL
	V = 0
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = U
	Fn9878(m, a+1248, a+560, a+544)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto t
y:
	if h&4398046511104 != 0 {
		A = a + 992
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
K:
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aa
	ab = 1
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ab
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ab
	Fn9878(m, a+992, a+496, a+480)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = b3
	u = t
	goto r
i:
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = af
	goto j
A:
	if i&4398046511104 != 0 {
		C = a + 992
		*(*int64)(unsafe.Add(b, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
k:
	cm = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cp
	Fn10157(m, a+1184, a+336, 3128, 5189496)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ct
	Fn10157(m, a+1152, a+320, 622144, 5189568)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cv
	Fn10157(m, a+1136, a+304, 268120, 5189640)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cx
	Fn10157(m, a+1120, a+288, 111736, 5189712)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cB
	Fn10157(m, a+1088, a+272, 622144, 5189784)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cD
	Fn10157(m, a+1072, a+256, 142488, 5189856)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cH
	Fn9900(m, a+1056, a+240, a+224)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	cL = *(*int64)(unsafe.Add(b, uint32(l0)))
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cK
	Fn9876(m, a+992, a+208, a+192, a+176, a+160)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = j
	goto b
F:
	if an == 0 {
		goto s
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cl
	a8 = Fn10003(m, a+352)
	b = m.M
	if a8 == 0 {
		goto s
	}
	goto k
	goto k
}
func Fn8043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var V, b, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, r int32
	var aj, ak, f, k, al, am, an, ao, ap, aq, ar, as, at, s, au, av int32
	var g, l, aw, ax, o, t, p, u, v, d, ay, az, aA, w, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, h, n, x, y, aV, aW, aX, aY int32
	var c, aZ, a0, a1, a2, a3, a4, z, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, A, bH int64
	var bI, bJ, bK, bL, B, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, C int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, D, cg, E, F, G, ch, ci, q, e, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, H int64
	var I, cB, J, cC, cD, cE, cF, cG, i, cH, cI, K, cJ, cK, cL, cM int64
	var L, cN, N, O, P, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, Q, dF int64
	var R, S, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT float64
	var j, T, U, dU, dV, dW float64
	V = m.G0
	b = V - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(W-(b+1120)) < 131073 {
		goto j
	}
	Fn8678(m, b+1120)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a2
	Fn9878(m, b+1104, b+912, b+896)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a4
	Fn8039(m, b+3168, b+880)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if 1 < uint64(z+-1) {
		goto x
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto b
	}
y:
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bc
	Fn10157(m, b+1088, b+848, 128016, 4227792)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bd != 1 {
		goto k
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if be != 1 {
		goto k
	}
	dG = *(*float64)(unsafe.Add(a, uint32(l3)))
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.F64_ge(dG, dH) != 0 {
		goto l
	}
c:
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bL
	Fn10157(m, b+3168, b+656, 468832, 4228008)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = B
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bN != 1 {
		goto m
	}
	if B != 1 {
		goto m
	}
	dM = *(*float64)(unsafe.Add(a, uint32(l3)))
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.F64_ge(dM, dN) != 0 {
		goto n
	}
d:
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if E != 1 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	dS = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_add(dS, float64(1))
A:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	dT = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = base.I32_trunc_sat_f64_u(dT)
	p = o + t
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
B:
	q = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if u != 72 {
		goto C
	}
	if q != 1 {
		goto e
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_gt(j, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto o
	}
	d = base.I32_trunc_sat_f64_u(j)
D:
	if 2147483646 < uint32(d) {
		goto p
	}
	if base.F64_ne(j, base.F64_convert_i32_u(d)) != 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ay) <= uint32(d) {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(az) <= uint32(d) {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+aA+d<<3)))
	if e == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(e) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = e
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = I
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cB
	if base.I32_wrap_i64(I) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(t)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	cC = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cC
	Fn9424(m, b+3168, b+336, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cE
F:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cG
	i = 1
h:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cI
	Fn8039(m, b+3168, b+320)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if 1 < uint64(K+-1) {
		goto G
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto q
	}
r:
	cW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cZ
	Fn10157(m, b+3168, b+224, 128016, 4228224)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if aL == 0 {
		goto H
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c5
	Fn9166(m, b+1072, b+208, 468832, b+192, 4228296, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c9
	Fn10157(m, b+3168, b+176, 128040, 4228368)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = db
	aO = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if aO == 0 {
		goto I
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = df
	Fn9166(m, b+3168, b+160, 468856, b+144, 4228440, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dh
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aQ == 0 {
		goto J
	}
	di = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dl
	Fn9166(m, b+3168, b+128, 128016, b+112, 4228512, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dr
	Fn9166(m, b+3168, b+96, 128040, b+80, 4228584, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dt
	if E != 1 {
		goto s
	}
	du = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if du != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	dV = *(*float64)(unsafe.Add(a, uint32(l3)))
	dW = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_add(dV, dW)
K:
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	h = Fn10049(m, aU, 72)
	a = m.M
	n = o + h
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	x = 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h + x
	y = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dC
	Fn10109(m, h, y, b+32)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dE
	Fn10109(m, h, 1, b+x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(h)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	dF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b))) = dF
	Fn8762(m, l0, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
i:
	m.G0 = b + 3184
	return
a:
	return
J:
	Fn10017(m, 42, 96824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto i
x:
	if z == 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a6
	aa = Fn10003(m, b+864)
	a = m.M
	if aa != 0 {
		goto y
	}
	goto b
l:
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bm
	Fn10157(m, b+1056, b+800, 128040, 4227864)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bn != 1 {
		goto t
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if bo != 1 {
		goto t
	}
	dI = *(*float64)(unsafe.Add(a, uint32(l3)))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_lt(dI, dJ) == 0 {
		goto c
	}
L:
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bt != 1 {
		goto u
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bu != 1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	dK = *(*float64)(unsafe.Add(a, uint32(l3)))
	dL = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_add(dK, dL)
M:
	bz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bA
	Fn10157(m, b+3168, b+720, 128040, 4227936)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bC
	r = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	f = Fn10049(m, ak, 72)
	a = m.M
	k = aj + f
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bE
	Fn10109(m, f, r, b+704)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bG
	Fn10109(m, f, 1, b+688)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(f)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = A
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bH
	Fn8762(m, l0, b+672)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto i
k:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	ac = Fn10149(m, b+832, b+816)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 1 < uint32(ac) {
		goto c
	}
	goto l
t:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bs
	af = Fn10149(m, b+784, b+768)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != -1 {
		goto c
	}
	goto L
u:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	Fn9558(m, b+1072, b+752, b+736)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto M
n:
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bV
	Fn10157(m, b+3168, b+608, 468856, 4228080)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = C
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bX != 1 {
		goto v
	}
	if C != 1 {
		goto v
	}
	dO = *(*float64)(unsafe.Add(a, uint32(l3)))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_lt(dO, dP) == 0 {
		goto d
	}
N:
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b2 != 1 {
		goto w
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if b3 != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	dQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	dR = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_add(dQ, dR)
O:
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b9
	Fn10157(m, b+3168, b+528, 468856, 4228152)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cb
	s = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	g = Fn10049(m, av, 72)
	a = m.M
	l = au + g
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cd
	Fn10109(m, g, s, b+512)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cf
	Fn10109(m, g, 1, b+496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(g)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cg
	Fn8762(m, l0, b+480)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto i
m:
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bR
	an = Fn10149(m, b+640, b+624)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if 1 < uint32(an) {
		goto d
	}
	goto n
v:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b1
	aq = Fn10149(m, b+592, b+576)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		goto d
	}
	goto N
w:
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b7
	Fn9558(m, b+1072, b+560, b+544)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto O
z:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = F
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = G
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	Fn9558(m, b+1040, b+464, b+448)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto A
f:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = H
	goto g
e:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cy
	Fn9878(m, b+3168, b+400, b+384)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cA
	i = q
	goto h
C:
	if u&-129 != 67 {
		goto e
	}
	if q != 1 {
		goto e
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cs
	Fn9060(m, b+3168, b+432, b+416)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cu
	i = 1
	goto h
o:
	if base.F64_gt(j, float64(0)) != 0 {
		goto P
	}
	v = 0
Q:
	d = v
	goto D
P:
	v = -1
	goto Q
p:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cm
	Fn9878(m, b+3168, b+368, b+352)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = co
	i = 1
	goto h
E:
	if e&4398046511104 != 0 {
		w = b + 3168
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto g
q:
	if base.I32_wrap_i64(i) == 1 {
		N = i
		goto R
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cM
	Fn9067(m, b+3168, b+288)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = L
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cN
	N = L & 4294967295
R:
	if base.I32_wrap_i64(N) != 4 {
		goto S
	}
	O = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Fn9085(m, b+960, b+272)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cR
	Fn9070(m, b+3168, 0, b+256, b+240)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cT
T:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cV
	goto B
G:
	if K == 0 {
		goto r
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cK
	aG = Fn10003(m, b+304)
	a = m.M
	if aG == 0 {
		goto r
	}
	goto q
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_add(dU, float64(1))
	goto T
s:
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dy
	Fn9558(m, b+3168, b+64, b+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dA
	goto K
}
func Fn8325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a2, b, a3, a4, c, f, e, a5, a6, L, h, a7, i, C, a8, N int32
	var O, P, a9, ba, Q, j, bb, k, D, bc, R, S, T, bd, be, U int32
	var l, bf, n, E, bg, V, W, X, bh, bi, Y, bj, bk, o, bl, p int32
	var F, bm, Z, aa, ab, bn, bo, bp, bq, br, ac, q, bs, r, G, bt int32
	var ad, ae, af, bu, bv, bw, bx, ag, s, by, t, H, bz, ah, ai, aj int32
	var bA, bB, bC, ak, u, bD, v, I, bE, al, am, an, bF, ao, w, bG int32
	var x, J, bH, ap, aq, ar, bI, bJ, bK, as, y, bL, z, K, bM, at int32
	var au, av, bN, bO, bP, bQ int32
	var d, aw, ax, ay, az, bR, bS, aA, bT, bU, aB, bV, bW, bX, bY, aC int64
	var aD, bZ, b0, b1, b2, b3, b4, aE, b5, aF, aG, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, aH, ci, cj, ck, cl, cm, g, cn, co int64
	var cp, cq, aI, cr, cs, ct, cu, cv, cw, cx, cy, cz, aJ, cA, cB, cC int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, aK, cQ, cR int64
	var cS, cT, aL, aM, cU, cV, cW, cX, aN, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, aO, aP, aQ, aR, da, db, aS, dc, dd, de, df int64
	var dg, dh, aT, aU, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var A, du, dv, dw, dx, dy, dz int64
	var dA, dB, aV, aW, dC, dD, dE, dF, dG, dH, B, dI, dJ, aX, dK, dL float64
	var dM, dN, dO, aY, aZ, dP, dQ, dR, dS, a0, a1, dT, dU float64
	a2 = m.G0
	b = a2 - 2976
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a3-(b+912)) < 131073 {
		goto e
	}
	Fn8678(m, b+912)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
e:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 4)
	a = m.M
	e = c + f
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = dA
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(aw)
	if uint32(base.I32_wrap_i64(aw)) < 3 {
		goto t
	}
	Fn10056(m, f)
	a = m.M
t:
	dB = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = dB
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto u
	}
	Fn10056(m, f)
	a = m.M
u:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ay
	az = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = az
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ay
	Fn9906(m, b+720, b+624, b+608)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(aA+-1) {
		goto v
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) != 1 {
		goto b
	}
w:
	L = 0
	dC = *(*float64)(unsafe.Add(a, uint32(l2)))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bV == 7 {
		goto x
	}
	h = L
y:
	if h == 0 {
		i = L
		goto z
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = a7
z:
	if i == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[43])))
	if int32(uint32(C)>>16) != i {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	N = c + a8
	O = C & 65535
	P = O << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bW
	dD = *(*float64)(unsafe.Add(a, uint32(N+P+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = dD
A:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aC
	Fn10157(m, b+864, b+560, 263368, 3552216)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b0
	Q = 0
	dE = *(*float64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b1 == 7 {
		goto B
	}
	j = Q
C:
	if j == 0 {
		k = Q
		goto D
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bb
D:
	if k == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[44])))
	if int32(uint32(D)>>16) != k {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	R = c + bc
	S = D & 65535
	T = S << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = b2
	dF = *(*float64)(unsafe.Add(a, uint32(R+T+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = dF
E:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aE
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b5
	if base.I32_wrap_i64(aE) == 0 {
		goto F
	}
	aF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aF
	aG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aG
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aG
	Fn9166(m, b+2960, b+528, 263368, b+512, 3552360, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cb
	U = 0
	dG = *(*float64)(unsafe.Add(a, uint32(l2)))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cc == 7 {
		goto G
	}
	l = U
H:
	if l == 0 {
		n = U
		goto I
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bf
I:
	if n == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[45])))
	if int32(uint32(E)>>16) != n {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	V = c + bg
	W = E & 65535
	X = W << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cd
	dH = *(*float64)(unsafe.Add(a, uint32(V+X+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = dH
J:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ch
	bi = 0
	Y = *(*int32)(unsafe.Add(a, _consts[38]))
	bj = Fn10113(m, Y+2331, f)
	a = m.M
	aH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(bj)
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ck
	Fn9870(m, b+2960, b+480, b+464, b+448)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = B
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto K
	}
	Fn10056(m, f)
	a = m.M
K:
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cn == 7 {
		goto L
	}
	o = 0
M:
	if o == 0 {
		p = bi
		goto N
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bl
N:
	if p == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[46])))
	if int32(uint32(F)>>16) != p {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Z = c + bm
	aa = F & 65535
	ab = aa << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = co
	dJ = *(*float64)(unsafe.Add(a, uint32(Z+ab+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = dJ
O:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aI
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cr
	if base.I32_wrap_i64(aI) == 0 {
		goto P
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cv
	Fn9166(m, b+2960, b+416, 263368, b+400, 3553656, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cx
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = g
	if 1 < uint64(g+-1) {
		goto Q
	}
	aX = float64(0)
	if base.F64_gt(B, aX)|base.F64_lt(B, aX) != 1 {
		goto c
	}
R:
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cB
	ac = 0
	dK = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC == 7 {
		goto S
	}
	q = ac
T:
	if q == 0 {
		r = ac
		goto U
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bs
U:
	if r == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[47])))
	if int32(uint32(G)>>16) != r {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ad = c + bt
	ae = G & 65535
	af = ae << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cD
	dL = *(*float64)(unsafe.Add(a, uint32(ad+af+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = dL
V:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cJ
	Fn10157(m, b+848, b+352, 45288, 3553800)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cM
	Fn9870(m, b+832, b+336, b+320, b+304)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = dM
	aK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(aK)
	if uint32(base.I32_wrap_i64(aK)) < 3 {
		goto W
	}
	Fn10056(m, f)
	a = m.M
W:
	bx = Fn10113(m, Y+2332, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(bx)
	ag = 0
	dN = *(*float64)(unsafe.Add(a, uint32(l2)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cQ == 7 {
		goto X
	}
	s = ag
Y:
	if s == 0 {
		t = ag
		goto Z
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = by
Z:
	if t == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[48])))
	if int32(uint32(H)>>16) != t {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ah = c + bz
	ai = H & 65535
	aj = ai << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cR
	dO = *(*float64)(unsafe.Add(a, uint32(ah+aj+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = dO
aa:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cU
	Fn9870(m, b+672, b+272, b+256, b+240)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(aN+-1) {
		goto ab
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto l
	}
m:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = A
	du = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dv
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9881(m, b+2960, b+16, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dx
ac:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
n:
	m.G0 = b + 2976
	return
a:
	return
b:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto n
v:
	if aA == 0 {
		goto b
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bU
	a6 = Fn10003(m, b+592)
	a = m.M
	if a6 != 0 {
		goto w
	}
	goto b
x:
	h = base.I32_trunc_sat_f64_u(dC)
	goto y
f:
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bY
	Fn9162(m, b+2960, b+576, 245536, 3552144)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto A
B:
	j = base.I32_trunc_sat_f64_u(dE)
	goto C
g:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b4
	Fn9162(m, b+2960, b+544, 245536, 3552288)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto E
P:
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	l = base.I32_trunc_sat_f64_u(dG)
	goto H
h:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cf
	Fn9162(m, b+2960, b+496, 308248, 3552432)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto J
L:
	o = base.I32_trunc_sat_f64_u(dI)
	goto M
i:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
	Fn9162(m, b+2960, b+432, 245536, 3553584)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto O
c:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	goto n
Q:
	if g == 0 {
		goto c
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cz
	bp = Fn10003(m, b+384)
	a = m.M
	if bp != 0 {
		goto R
	}
	goto c
S:
	q = base.I32_trunc_sat_f64_u(dK)
	goto T
j:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cF
	Fn9162(m, b+2960, b+368, 262328, 3553728)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto V
X:
	s = base.I32_trunc_sat_f64_u(dN)
	goto Y
k:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cT
	Fn9162(m, b+2960, b+288, 308560, 3554232)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto aa
l:
	ak = 0
	dP = *(*float64)(unsafe.Add(a, uint32(l2)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c0 == 7 {
		goto ad
	}
	u = ak
ae:
	if u == 0 {
		v = ak
		goto af
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bD
af:
	if v == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[49])))
	if int32(uint32(I)>>16) != v {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	al = c + bE
	am = I & 65535
	an = am << 3
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c1
	dQ = *(*float64)(unsafe.Add(a, uint32(al+an+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = dQ
ag:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c5
	ao = 0
	dR = *(*float64)(unsafe.Add(a, uint32(l2)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c6 == 7 {
		goto ah
	}
	w = ao
ai:
	if w == 0 {
		x = ao
		goto aj
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bG
aj:
	if x == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[50])))
	if int32(uint32(J)>>16) != x {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	ap = c + bH
	aq = J & 65535
	ar = aq << 3
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c7
	dS = *(*float64)(unsafe.Add(a, uint32(ap+ar+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = dS
ak:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aQ
	aR = 4688570056194392064
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = da
	Fn9870(m, b+768, b+176, b+160, b+144)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(aS+-1) {
		goto al
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) != 1 {
		goto d
	}
q:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	do = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	Fn9876(m, b+2960, b+80, b+64, b+48, b+32)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dt
	goto ac
ab:
	if aN == 0 {
		goto m
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cZ
	bC = Fn10003(m, b+224)
	a = m.M
	if bC == 0 {
		goto m
	}
	goto l
ad:
	u = base.I32_trunc_sat_f64_u(dP)
	goto ae
o:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c3
	Fn9162(m, b+2960, b+208, 308640, 3554304)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto ag
ah:
	w = base.I32_trunc_sat_f64_u(dR)
	goto ai
p:
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c9
	Fn9162(m, b+2960, b+192, 245184, 3554376)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto ak
d:
	as = 0
	dT = *(*float64)(unsafe.Add(a, uint32(l2)))
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if de == 7 {
		goto am
	}
	y = as
an:
	if y == 0 {
		z = as
		goto ao
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = bL
ao:
	if z == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[51])))
	if int32(uint32(K)>>16) != z {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	at = c + bM
	au = K & 65535
	av = au << 3
	df = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = df
	dU = *(*float64)(unsafe.Add(a, uint32(at+av+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = dU
s:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	Fn10157(m, b+736, b+96, 263632, 3554520)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dj
	goto q
al:
	if aS == 0 {
		goto d
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dd
	bK = Fn10003(m, b+128)
	a = m.M
	if bK != 0 {
		goto q
	}
	goto d
am:
	y = base.I32_trunc_sat_f64_u(dT)
	goto an
r:
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dh
	Fn9162(m, b+2960, b+112, 245536, 3554448)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn8453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aX, b, aY, aZ, a0, a1, a2, H, I, f, J, a3, a4, a5, a6, a7 int32
	var K, a8, d, L, u, a9, N, e, O, ba, bb, P, bc, v, bd, be int32
	var bf, Q, bg, bh, bi, p, o, bj, R, w, l, bk, bl, bm, S, T int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, U, bx, V, by, W, X int32
	var bz, bA, bB, Y, n, Z, bC, bD, q, r, aa, bE, bF, bG, bH int32
	var c, bI, bJ, bK, bL, ab, bM, bN, bO, bP, bQ, bR, bS, bT, bU, ac int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, ad, ae, af, b4, b5, b6, b7 int64
	var b8, x, h, b9, ca, cb, cc, i, ag, ah, cd, ce, cf, cg, ch, ai int64
	var aj, ci, ak, cj, al, y, z, am, ck, cl, an, ao, A, ap, s, j int64
	var B, aq, ar, cm, cn, co, cp, cq, cr, cs, ct, as, at, cu, cv, au int64
	var av, aw, cw, cx, cy, cz, ax, ay, cA, cB, cC, cD, az, aA, cE, aB int64
	var aC, cF, cG, aD, k, aE, aF, cH, aG, cI, cJ, cK, C, D, cL, aH int64
	var aI, aJ, cM, cN, cO, cP, cQ, cR, aK, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, aL, c0, c1, c2, c3, c4, t, c5, c6, aM, g, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, aN int64
	var aO, aP, dl, dm, dn, do, aQ, dp, E, dq, aR, aS, dr, ds, dt, du float64
	var dv, aT, dw, F, dx, aU, aV, G, dy, dz, aW float64
	aX = m.G0
	b = aX - 3248
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aY-(b+1184)) < 131073 {
		goto m
	}
	Fn8678(m, b+1184)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
m:
	c = 0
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
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bJ
	Fn10157(m, b+1168, b+720, 896072, 6126288)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bL
	Fn8451(m, b+3232, b+704)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if 1 < uint64(ab+-1) {
		goto u
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto n
	}
o:
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b3
	Fn10157(m, b+3232, b+608, 130624, 6126360)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ae
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = aQ
	af = ae & 4294967295
	if af == 72 {
		goto v
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b5
	Fn9115(m, b+1136, b+592)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b7
	Fn10116(m, b+576)
	a = m.M
v:
	K = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[38]))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	L = base.I32_trunc_sat_f64_u(aQ)
	u = d + L
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	dp = *(*float64)(unsafe.Add(a, uint32(b)+976))
	x = b8
	E = dp
	N = K
	e = K
w:
	if af != 72 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O <= e {
		goto b
	}
	if uint32(O) <= uint32(e) {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(ba) <= uint32(e) {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+bb+e<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
d:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aj
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ci
	if base.I32_wrap_i64(aj) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(L)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	cj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cj
	Fn9424(m, b+1088, b+512, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
z:
	p = e + 1
e:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = al
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = z
	o = base.I32_wrap_i64(z)
	if uint32(o+-80) < 12 {
		B = y
		goto p
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	am = 0
	if o == 72 {
		s = am
		goto q
	}
	if o == 195 {
		s = am
		goto q
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	Fn9115(m, b+3232, b+496)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = an
	Fn10116(m, b+480)
	a = m.M
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	R = base.I32_trunc_sat_f64_u(dt)
	A = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	ap = A & 4294967295
	if ap != 0 {
		goto r
	}
	if R != 0 {
		goto r
	}
	s = A
q:
	if o != 72 {
		B = s
		goto p
	}
	w = base.I32_trunc_sat_f64_u(ds)
	l = d + w
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk == 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bl == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bm)))
	if j == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(j) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = j
g:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aA
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cE
	aB = aA & 4294967295
	if aB != 0 {
		aD = aB
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(w)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	cF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cF
	Fn9424(m, b+1072, b+464, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	aD = cG
B:
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bu) < 2 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(bv) <= 1 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bw)+8))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = k
i:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aF
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cH
	if base.I32_wrap_i64(aF) != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(w)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	cI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cI
	Fn9424(m, b+1040, b+448, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
D:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cK
	C = aD
	D = s
	F = dw
s:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	V = 0
	aH = C
	aU = dx
	aI = D
	aV = F
	aJ = cL
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aU
	if aI != 0 {
		goto F
	}
	if V == 0 {
		goto G
	}
F:
	Fn10117(m)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cN
	Fn9116(m, b+3232, b+272)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
G:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cR
	W = 0
	X = Fn10106(m, W, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+X))) = W
	G = base.F64_convert_i32_u(X)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = G
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	cS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cU
	Fn9212(m, b+3232, b+256, b+240)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cW
	Fn10157(m, b+1024, b+224, 896072, 6126432)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cY
	Fn8450(m, b+3232, b+208)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	Y = 2
	Fn9120(m, b+1008, Y)
	a = m.M
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	n = d + base.I32_trunc_sat_f64_u(dz)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(cZ)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = dy
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = aV
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if Z != 0 {
		goto H
	}
	bC = Fn10115(m, 896408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bC)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c2
	Fn9394(m, b+3232, b+192, 2614560, b+176)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
I:
	q = Fn10049(m, a9, 72)
	a = m.M
	r = d + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	Fn10109(m, q, aa, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(q)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c6
	Fn9301(m, b+3232, b+144, b+128)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = G
	if N&1 != 0 {
		aM = x
		aW = E
		goto J
	}
	bF = Fn10113(m, a8+8202, l2)
	a = m.M
	aM = 6
	aW = base.F64_convert_i32_u(bF)
J:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	db = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b))) = di
	Fn8453(m, b+3232, b+112, l2, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	bG = m.ExcPending
	if bG == 0 {
		x = aM
		E = aW
		N = 1
		e = p
		goto w
	}
a:
	return
j:
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bH == 0 {
		goto K
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dk
L:
	m.G0 = b + 3248
	return
n:
	bO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bR
	dl = *(*float64)(unsafe.Add(a, uint32(l7)))
	bS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	H = 3
	Fn9120(m, b+1120, H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	f = I + base.I32_trunc_sat_f64_u(dm)
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dn
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bS)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = dl
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bT)
	do = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = do
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bU)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(H)
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	if J != 0 {
		goto M
	}
	a3 = Fn10115(m, 896368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(a3)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ac
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bX
	Fn9394(m, b+3232, b+672, 2614488, b+656)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
N:
	bY = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b1
	Fn9887(m, b+3232, b+640, b+624)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
u:
	if ab == 0 {
		goto o
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bN
	a2 = Fn10003(m, b+688)
	a = m.M
	if a2 == 0 {
		goto o
	}
	goto n
M:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(J)
	goto N
c:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ai
	goto d
b:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = E
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if cf != 0 {
		goto O
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(dr) == 0 {
		goto j
	}
O:
	Fn10117(m)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ch
	Fn9116(m, b+3232, b+528)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto j
x:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ca
	Fn9207(m, b+3232, b+560)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cc
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	v = d + base.I32_trunc_sat_f64_u(dq)
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bd) < 3 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(be) <= 2 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bf)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i
l:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(ah+-1) {
		goto Q
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) != 1 {
		p = e
		goto e
	}
	goto b
y:
	if h&4398046511104 != 0 {
		P = b + 3232
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
k:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ag
	goto l
P:
	if i&4398046511104 != 0 {
		Q = b + 928
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
Q:
	if ah == 0 {
		p = e
		goto e
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ce
	bg = Fn10003(m, b+544)
	a = m.M
	if bg == 0 {
		p = e
		goto e
	}
	goto b
f:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = az
	goto g
t:
	au = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if T != 67 {
		goto R
	}
	av = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aw
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	Fn9060(m, b+3232, b+304, b+288)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cz
	C = au
	D = B
	F = aT
	goto s
S:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = at
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	Fn9060(m, b+3232, b+368, b+352)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto t
r:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	Fn9207(m, b+3232, b+432)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	du = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	Fn9207(m, b+3232, b+416)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	dv = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	V = base.B2i32(ap == 0) | base.B2i32(R != 0)
	aH = cs
	aU = dv
	aI = A
	aV = du
	aJ = ct
	goto E
p:
	T = o & -129
	if T == 67 {
		goto S
	}
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ar
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	Fn9878(m, b+3232, b+400, b+384)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto t
A:
	if j&4398046511104 != 0 {
		S = b + 3232
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
R:
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ay
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	Fn9878(m, b+3232, b+336, b+320)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cD
	C = au
	D = B
	F = aT
	goto s
h:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aE
	goto i
C:
	if k&4398046511104 != 0 {
		U = b + 3232
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto i
H:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(Z)
	goto I
K:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto L
}
func Fn8598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var aV, b, aW, aX, J, K, v, c, aY, L, aZ, a0, d, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var f, N, O, P, Q, R, S, T, U, V, W, bh, bi, bj, bk, w int64
	var bl, bm, X, bn, bo, bp, bq, br, Y, bs, Z, aa, bt, ab, ac, o int64
	var ad, ae, bu, bv, bw, bx, by, bz, bA, bB, bC, x, bD, p, af, ag int64
	var ah, bE, y, g, ai, aj, ak, bF, z, al, am, an, ao, bG, A, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, B, bQ, q, ap, aq, ar, bR, C int64
	var as, at, au, bS, D, av, aw, ax, ay, bT, E, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, F, b3, r, az, aA, aB, b4, G, aC, aD, aE, b5 int64
	var H, aF, aG, aH, b6, I, b7, b8, b9, ca, cb, cc, cd, ce, cf, aI int64
	var aJ, s, aK, aL, cg, ch, ci, cj, ck, cl, cm, cn, co, aM, aN, t int64
	var aO, aP, cp, cq, cr, cs, ct, cu, cv, cw, cx, aQ, aR, u, aS, aT int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, aU, cL, h, cM, cN, cO, cP, cQ, cR, cS, cT, i, e, j, cU float64
	var k, l, cV, n, cW, cX, cY float64
	aV = m.G0
	b = aV - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aW-(b+1184)) < 131073 {
		goto k
	}
	Fn8678(m, b+1184)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if N != f {
		P = N
		goto u
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4684045978162954240
	P = O
u:
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if Q != 0 {
		S = Q
		goto v
	}
	R = 2
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	S = R
v:
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l9)+8)))
	if T != 0 {
		V = T
		goto w
	}
	U = 2
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l9))) = 0
	V = U
w:
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l10)+8)))
	if W == 0 {
		goto x
	}
	cK = *(*float64)(unsafe.Add(a, uint32(l10)))
	J = base.I32_wrap_i64(W)
	aU = cK
y:
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bk
	cL = *(*float64)(unsafe.Add(a, uint32(l9)))
	h = *(*float64)(unsafe.Add(a, uint32(l7)))
	w = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	cM = *(*float64)(unsafe.Add(a, uint32(l8)))
	cN = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = 8
	Fn9120(m, b+1120, K)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	c = v + base.I32_trunc_sat_f64_u(cO)
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = cP
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = cN
	aY = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681506106302791680
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(P)
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(bl)
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = cQ
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = cM
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aU
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(K)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = cL
	L = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	if L != 0 {
		goto z
	}
	aZ = Fn10115(m, 186648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(aZ)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = X
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bp
	Fn9394(m, b+1072, b+712, 2173200, b+696)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
A:
	d = v + l1
	cR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cR
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = br
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Y
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bs
	Fn10157(m, b+1136, b+680, 98512, 2796648)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aa
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bt
	cS = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Z
	Fn10157(m, b+1072, b+664, 139696, 2796720)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ac
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = o
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ad
	ae = 4684039930849001472
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ae
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bz
	Fn9924(m, b+1072, b+648, b+632, b+616, b+600, b+584, b+568)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bA
	cT = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cT
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bC
	Fn10157(m, b+1072, b+552, 130592, 2796792)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = x
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bD
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = p
	i = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	af = x + -1
	if 3 < uint64(af) {
		goto b
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto B
	}
	ag = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ag) {
		goto C
	}
	ah = ag
D:
	y = ah
l:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = y
	e = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	g = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	ai = g + -1
	if 3 < uint64(ai) {
		goto c
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto E
	}
	aj = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aj) {
		goto F
	}
	ak = aj
G:
	z = ak
m:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = -536561674224096
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	am = al + -1
	if 3 < uint64(am) {
		goto d
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	an = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(an) {
		goto I
	}
	ao = an
J:
	A = ao
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = A
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	Fn9895(m, b+1072, b+536, b+520, b+504, 5, b+968)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bN
	cU = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cU
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bP
	Fn10157(m, b+1072, b+488, 135176, 2796864)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = B
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bQ
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = q
	k = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	ap = B + -1
	if 3 < uint64(ap) {
		goto e
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto K
	}
	aq = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(aq) {
		goto L
	}
	ar = aq
M:
	C = ar
o:
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = C
	as = g + -1
	if 3 < uint64(as) {
		goto f
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto N
	}
	at = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(at) {
		goto O
	}
	au = at
P:
	D = au
p:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = -536561674219512
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = D
	l = *(*float64)(unsafe.Add(a, uint32(l6)))
	av = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aw = av + -1
	if 3 < uint64(aw) {
		goto g
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Q
	}
	ax = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ax) {
		goto R
	}
	ay = ax
S:
	E = ay
q:
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bZ
	Fn9895(m, b+1072, b+472, b+456, b+440, 5, b+896)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b0
	cV = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cV
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b2
	Fn10157(m, b+1072, b+424, 127048, 2796936)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = F
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b3
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = r
	n = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	az = F + -1
	if 3 < uint64(az) {
		goto h
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto T
	}
	aA = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aA) {
		goto U
	}
	aB = aA
V:
	G = aB
r:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = G
	aC = g + -1
	if 3 < uint64(aC) {
		goto i
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto W
	}
	aD = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aD) {
		goto X
	}
	aE = aD
Y:
	H = aE
s:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = H
	aF = w + -1
	if 3 < uint64(aF) {
		goto j
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Z
	}
	aG = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aG) {
		goto aa
	}
	aH = aG
ab:
	I = aH
t:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = I
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cc
	Fn9895(m, b+1072, b+408, b+392, b+376, 5, b+824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cd
	cW = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cW
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cf
	Fn10157(m, b+1072, b+360, 130528, 2797008)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aJ
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aK
	aL = 4683706229069971456
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	ck = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	Fn9924(m, b+1072, b+344, b+328, b+312, b+296, b+280, b+264)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cm
	cX = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cX
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = co
	Fn10157(m, b+1072, b+248, 135192, 2797080)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aN
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = t
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aO
	aP = 4683885174587392000
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	ct = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	Fn9924(m, b+1072, b+232, b+216, b+200, b+184, b+168, b+152)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cv
	cY = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cY
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	Fn10157(m, b+1072, b+136, 135208, 2797152)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aR
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aS
	aT = 4683885724343205888
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	cC = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cD
	Fn9924(m, b+1072, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bg == 0 {
		goto ac
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cH
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ad:
	m.G0 = b + 3232
	return
a:
	return
x:
	*(*int64)(unsafe.Add(a, uint32(l10)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l10))) = 0
	J = 2
	aU = float64(0)
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(L)
	goto A
b:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
B:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
ae:
	bE = Fn9997(m, i)
	a = m.M
	y = bE
	goto l
C:
	ah = 9221120237041090560
	goto D
c:
	z = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
E:
	if base.F64_ge(e, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
af:
	bF = Fn9997(m, e)
	a = m.M
	z = bF
	goto m
F:
	ak = 9221120237041090560
	goto G
d:
	A = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
H:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
ag:
	bG = Fn9997(m, j)
	a = m.M
	A = bG
	goto n
I:
	ao = 9221120237041090560
	goto J
e:
	C = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
K:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ah:
	bR = Fn9997(m, k)
	a = m.M
	C = bR
	goto o
L:
	ar = 9221120237041090560
	goto M
f:
	D = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto p
N:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
ai:
	bS = Fn9997(m, e)
	a = m.M
	D = bS
	goto p
O:
	au = 9221120237041090560
	goto P
g:
	E = av<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
aj:
	bT = Fn9997(m, l)
	a = m.M
	E = bT
	goto q
R:
	ay = 9221120237041090560
	goto S
h:
	G = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
T:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
ak:
	b4 = Fn9997(m, n)
	a = m.M
	G = b4
	goto r
U:
	aB = 9221120237041090560
	goto V
i:
	H = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto s
W:
	if base.F64_ge(e, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto i
	}
al:
	b5 = Fn9997(m, e)
	a = m.M
	H = b5
	goto s
X:
	aE = 9221120237041090560
	goto Y
j:
	I = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto t
Z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto j
	}
am:
	b6 = Fn9997(m, h)
	a = m.M
	I = b6
	goto t
aa:
	aH = 9221120237041090560
	goto ab
ac:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
	goto ad
}

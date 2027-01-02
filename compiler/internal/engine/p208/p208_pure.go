package p208

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p207"
	"math"
	"unsafe"
)

func Fn658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aQ, b, aR, aS, w, e, N, i, f, x, aT, y, z, O, A, aU int32
	var d, P, aV, aW, Q, aX, aY, aZ, a0, a1, R, a2, j, a3, a4, a5 int32
	var a6, a7, u, v, S, T, a8, a9, ba, bb, bc, bd, be, bf, U, q int32
	var V, B, bg, bh, W, bi, C, X, k, Y, D, bj, bk, bl, Z, bm int32
	var bn, bo, bp, bq, aa, ab, br int32
	var c, bs, bt, bu, bv, r, l, bw, E, ac, bx, by, F, bz, bA, G int64
	var n, ad, ae, bB, bC, g, bD, bE, bF, af, bG, bH, ag, ah, ai, aj int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, ak, bQ, bR, bS, bT, bU, bV, al int64
	var am, an, ao, ap, aq, ar, as, bW, bX, at, au, bY, bZ, av, aw, b0 int64
	var b1, ax, b2, b3, b4, o, ay, az, b5, aA, b6, b7, b8, H, b9, p int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, aB, I, cn int64
	var aC, co, cp, aD, J, cq, cr, cs, ct, cu, cv, cw, aE, cx, cy, cz int64
	var cA, cB int64
	var aF, aG, cC, s, cD, aH, cE, K, L, aI, aJ, h, aK, aL, cF, cG float64
	var aM, aN, cH, aO, t, cI, cJ, aP, cK float64
	aQ = m.G0
	b = aQ - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+960)) < 131073 {
		goto o
	}
	Fn8678(m, b+960)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	w = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	N = Fn10106(m, w, 2)
	a = m.M
	i = e + N
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 72
	aF = base.F64_convert_i32_u(N)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aF
	f = e + l1
	aG = *(*float64)(unsafe.Add(a, uint32(f)+1368))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aG
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1376)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = base.I64_extend_i32_u(x)
	if x == 72 {
		y = w
		goto t
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bt
	Fn9115(m, b+912, b+640)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	Fn10116(m, b+624)
	a = m.M
	cC = *(*float64)(unsafe.Add(a, uint32(b)+912))
	y = base.I32_trunc_sat_f64_u(cC)
t:
	z = e + y
	O = base.I32_trunc_sat_f64_u(aG)
	A = e + O
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	d = 0
	r = 0
	s = float64(0)
b:
	if x != 72 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if P <= d {
		goto d
	}
	if uint32(P) <= uint32(d) {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(aV) <= uint32(d) {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+aW+d<<3)))
	if l == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto v
	}
	K = base.F64_reinterpret_i64(l)
	F = 1
p:
	j = d + 1
	h = K
	g = F
e:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = h
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	Fn9886(m, b+768, b+160, b+144)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(af+-1) {
		goto w
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) != 1 {
		d = j
		r = g
		s = h
		goto b
	}
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if a5 == 0 {
		goto y
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ah
	ai = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn9303(m, b+848, b+112, b+96, -378767545)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	Fn9870(m, b+816, b+80, b+64, b+48)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
z:
	d = j
	r = g
	s = h
	goto b
a:
	return
d:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = r
	bT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if bT != 0 {
		goto A
	}
	if y == 0 {
		goto B
	}
A:
	Fn10117(m)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bV
	Fn9116(m, b+816, b+576)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
B:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ba == 0 {
		goto C
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = am
	an = 4681420344395825152
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ao
	Fn9303(m, b+816, b+560, b+544, -2121884290)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aq
	ar = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ap
	bW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bX
	Fn9870(m, b+816, b+528, b+512, b+496)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
D:
	av = *(*int64)(unsafe.Add(a, uint32(b)+824))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cF
	cG = *(*float64)(unsafe.Add(a, uint32(f)+1384))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = av
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1392)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aw
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b1
	Fn9900(m, l0, b+448, b+432)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(ax+-1) {
		goto E
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l0)))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) != 1 {
		goto f
	}
q:
	m.G0 = b + 3008
	return
u:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bA
	Fn9207(m, b+816, b+608)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+824))
	L = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(aZ) < 3 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(a0) <= 2 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+a1)+16))
	if n == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(n) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = n
h:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(ae+-1) {
		goto G
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		j = d
		h = L
		g = G
		goto e
	}
	goto d
c:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(O)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	bx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	Fn9424(m, b+816, b+176, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+824))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+816))
	K = cE
	F = by
	goto p
v:
	if l&4398046511104 == 0 {
		goto H
	}
	Q = b + 816
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aH = cD
	E = bw
I:
	if base.I32_wrap_i64(E) != 0 {
		K = aH
		F = E
		goto p
	}
	goto c
H:
	aH = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	E = int64(uint64(l)>>43) & 255
	goto I
g:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ad
	goto h
F:
	if n&4398046511104 != 0 {
		R = b + 784
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
G:
	if ae == 0 {
		j = d
		h = L
		g = G
		goto e
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bC
	a2 = Fn10003(m, b+592)
	a = m.M
	if a2 != 0 {
		goto d
	}
	j = d
	h = L
	g = G
	goto e
w:
	if af == 0 {
		d = j
		r = g
		s = h
		goto b
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bH
	a4 = Fn10003(m, b+128)
	a = m.M
	if a4 == 0 {
		d = j
		r = g
		s = h
		goto b
	}
	goto x
y:
	u = Fn10049(m, aU, 72)
	a = m.M
	v = e + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	S = 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + S
	T = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	bO = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bP
	Fn10109(m, u, T, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(u)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	Fn9301(m, b+816, b+S, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto z
C:
	at = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = au
	bY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	Fn9192(m, b+816, b+480, b+464)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto D
f:
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1360)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	cH = *(*float64)(unsafe.Add(a, uint32(f)+1352))
	*(*float64)(unsafe.Add(a, uint32(l0))) = cH
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U < 1 {
		goto J
	}
	q = 0
	V = U
	B = e
K:
	if uint32(V) <= uint32(q) {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bg) <= uint32(q) {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = *(*int64)(unsafe.Add(a, uint32(B+bh)))
	if o == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(o) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = o
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = az
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b5
	if base.I32_wrap_i64(az) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aF
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b6
	Fn9424(m, b+816, b+400, q)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b8
M:
	H = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = H
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b9
	aO = *(*float64)(unsafe.Add(a, uint32(f)+1400))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aO
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1408)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = base.I64_extend_i32_u(C)
	if C != 72 {
		goto N
	}
	if H != 1 {
		goto k
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto r
	}
	k = base.I32_trunc_sat_f64_u(t)
O:
	if 2147483646 < uint32(k) {
		goto s
	}
	if base.F64_ne(t, base.F64_convert_i32_u(k)) != 0 {
		goto s
	}
	Y = base.I32_trunc_sat_f64_u(aO)
	D = e + Y
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bj) <= uint32(k) {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bk) <= uint32(k) {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+bl+k<<3)))
	if p == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(p) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = p
m:
	I = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	cn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cn
	if base.I32_wrap_i64(I) != 0 {
		aD = I
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(Y)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	co = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = co
	Fn9424(m, b+864, b+288, k)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+872))
	aD = cp
Q:
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aP = cJ
	J = aD
R:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	cq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cu
	Fn9870(m, b+816, b+272, b+256, b+240)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
	aa = q + 1
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if aa < ab {
		q = aa
		V = ab
		B = B + 8
		goto K
	}
J:
	cK = *(*float64)(unsafe.Add(a, uint32(f)+1384))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cK
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1392)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	cx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cB
	Fn9901(m, b+816, b+224, b+208, b+192)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto q
E:
	if ax == 0 {
		goto f
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	bf = Fn10003(m, b+416)
	a = m.M
	if bf != 0 {
		goto q
	}
	goto f
i:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ay
	goto j
L:
	if o&4398046511104 != 0 {
		W = b + 816
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto j
l:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aB
	goto m
n:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aP = cI
	J = cm
	goto R
k:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cl
	Fn9878(m, b+816, b+352, b+336)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto n
N:
	if C&127 != 67 {
		goto k
	}
	if H != 1 {
		goto k
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ch
	Fn9060(m, b+816, b+384, b+368)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto n
r:
	if base.F64_gt(t, float64(0)) != 0 {
		goto S
	}
	X = 0
T:
	k = X
	goto O
S:
	X = -1
	goto T
s:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cd
	Fn9878(m, b+816, b+320, b+304)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto n
P:
	if p&4398046511104 != 0 {
		Z = b + 816
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto m
}
func Fn946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var az, b, aA, aB, aC, g, aD, aE, aF, aG, aH, H, I, r, h, aI int32
	var aJ, aK, aL, f, J, aM, i, aN, aO, aP, aQ, aR, aS, aT, aU, K int32
	var d, j, aV, k, s, aW, L, N, O, aX, aY, P, l, aZ, n, t int32
	var a0, Q, R, S, a1, a2, a3, T, U, u, o, a4, a5, a6, a7, e int32
	var V, a8, p, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var c, bj, bk, bl, bm, bn, bo, W, X, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, v, bz, bA, bB, w, bC, bD, bE, bF, bG, bH, bI, x int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, Y, bU, bV, bW, bX int64
	var bY, bZ, b0, y, b1, b2, b3, b4, b5, b6, b7, b8, b9, z, A, Z int64
	var aa, ca, cb, cc, cd, ce, cf, ab, ac, cg, ch, ci, cj, ck, cl, cm int64
	var cn, B, co, cp, cq, cr, cs, ct, cu, cv, cw, C, cx, cy, cz, cA int64
	var cB, D, cC, cD, cE, E, cF, cG, cH, cI, cJ, cK, cL, F, cM, cN int64
	var cO, cP, cQ, ad, cR, cS, cT, cU, cV, cW, cX, ae int64
	var G, af, ag, ah, ai, aj, ak, al, am, q, an, ao, cY, cZ, c0, c1 float64
	var ap, aq, ar, as, at, au, av, aw, ax, ay float64
	az = m.G0
	b = az - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+832)) < 131073 {
		goto k
	}
	Fn8678(m, b+832)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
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
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bk
	Fn10157(m, b+816, b+608, 97528, 3883488)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bm
	g = Fn10129(m, b+592, 99256, 20)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bo
	Fn10157(m, b+784, b+576, 97528, 3883560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	aE = Fn10129(m, b+560, 97536, 21)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	G = base.F64_convert_i32_s(aE)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = G
	af = float64(0)
	if base.F64_gt(G, af)|base.F64_lt(G, af) != 0 {
		goto w
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bq
	Fn10157(m, b+768, b+544, 97528, 3883632)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bs
	aG = Fn10129(m, b+528, 99304, 13)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(aG)
w:
	ag = base.F64_convert_i32_s(g)
	bt = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = by
	aH = 2
	H = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[3]))))
	r = H * 12
	h = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(aI) <= uint32(h) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = h + I
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = 72
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(h)>>4)))) = uint8(aK)
	f = h
y:
	J = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	i = aM + f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	v = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = v
	bz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bz
	if 1 < uint64(v+-1) {
		goto z
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto b
	}
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = w
	bC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bC
	if 1 < uint64(w+-1) {
		goto A
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto m
	}
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = x
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bJ
	if 1 < uint64(x+-1) {
		goto B
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+752))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto n
	}
d:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bN
	Fn10112(m, f, 0, b+448)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	if g != 0 {
		goto C
	}
	q = float64(1)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = q
	if g != 0 {
		goto E
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bP
	Fn10157(m, b+704, b+432, 149920, 3884568)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bR
E:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	Fn10112(m, f, 1, b+416)
	a = m.M
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(f)
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	Fn947(m, b+640, b+400, b+384, b+368)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b0
	Fn10157(m, b+640, b+352, 124360, 3884640)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = y
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b1
	if 1 < uint64(y+-1) {
		goto F
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto o
	}
e:
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cj
	a3 = 3
	T = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[3]))))
	u = T * 12
	o = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(a4) <= uint32(o) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = o + U
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	a6 = 72
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(o)>>4)))) = uint8(a6)
	e = o
H:
	V = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	p = a8 + e
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = q
	if g != 0 {
		goto I
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cl
	Fn10157(m, b+752, b+208, 146256, 3884856)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cn
I:
	B = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	co = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = co
	if 1 < uint64(B+-1) {
		goto J
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto p
	}
f:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cs
	Fn10112(m, e, 0, b+176)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = q
	if g != 0 {
		goto K
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cu
	Fn10157(m, b+720, b+160, 149944, 3884928)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cw
K:
	C = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = C
	cx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cx
	if 1 < uint64(C+-1) {
		goto L
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+736))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto q
	}
g:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	Fn10112(m, e, 1, b+128)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	cC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cC
	if 1 < uint64(D+-1) {
		goto M
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+800))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		goto h
	}
r:
	E = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	cF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cF
	if 1 < uint64(E+-1) {
		goto N
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto s
	}
i:
	F = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	cM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cM
	if 1 < uint64(F+-1) {
		goto O
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto t
	}
j:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cQ
	Fn10112(m, e, 2, b+48)
	a = m.M
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(e)
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn947(m, b+640, b+32, b+16, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bi == 0 {
		goto P
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
Q:
	m.G0 = b + 2880
	return
a:
	return
x:
	aL = Fn10019(m, I, 72)
	a = m.M
	f = aL
	goto y
b:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ag
	goto l
z:
	if v == 0 {
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bB
	aN = Fn10003(m, b+512)
	a = m.M
	if aN != 0 {
		goto l
	}
	goto b
m:
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bG
	Fn10157(m, b+736, b+480, 135424, 3884496)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bI
	goto c
A:
	if w == 0 {
		goto c
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bE
	aO = Fn10003(m, b+496)
	a = m.M
	if aO == 0 {
		goto c
	}
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4683893146046693376
	goto d
B:
	if x == 0 {
		goto d
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bL
	aQ = Fn10003(m, b+464)
	a = m.M
	if aQ == 0 {
		goto d
	}
	goto n
C:
	q = float64(0)
	goto D
o:
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b5
	K = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = *(*float64)(unsafe.Add(a, uint32(l3)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b6 == 7 {
		goto R
	}
	j = K
S:
	if j == 0 {
		k = K
		goto T
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aV
T:
	if k == 0 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[8])))
	if int32(uint32(s)>>16) != k {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	L = d + aW
	N = s & 65535
	O = N << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b7
	cZ = *(*float64)(unsafe.Add(a, uint32(L+O+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cZ
U:
	z = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	Z = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	Fn9870(m, b+640, b+304, b+288, b+272)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	P = 0
	c0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cc == 7 {
		goto V
	}
	l = P
W:
	if l == 0 {
		n = P
		goto X
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = aZ
X:
	if n == 0 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[9])))
	if int32(uint32(t)>>16) != n {
		goto v
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	Q = d + a0
	R = t & 65535
	S = R << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cd
	c1 = *(*float64)(unsafe.Add(a, uint32(Q+S+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = c1
Y:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ch
	Fn9881(m, b+640, b+240, b+224)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto e
F:
	if y == 0 {
		goto e
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b3
	aU = Fn10003(m, b+336)
	a = m.M
	if aU == 0 {
		goto e
	}
	goto o
R:
	j = base.I32_trunc_sat_f64_u(cY)
	goto S
u:
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b9
	Fn9162(m, b+640, b+320, 444072, 3884712)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto U
V:
	l = base.I32_trunc_sat_f64_u(c0)
	goto W
v:
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
	Fn9162(m, b+640, b+256, 444040, 3884784)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto Y
G:
	a7 = Fn10019(m, U, 72)
	a = m.M
	e = a7
	goto H
p:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 4684265330732695552
	goto f
J:
	if B == 0 {
		goto f
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cq
	ba = Fn10003(m, b+192)
	a = m.M
	if ba == 0 {
		goto f
	}
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4684392049447796736
	goto g
L:
	if C == 0 {
		goto g
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	bc = Fn10003(m, b+144)
	a = m.M
	if bc == 0 {
		goto g
	}
	goto q
h:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ag
	goto r
M:
	if D == 0 {
		goto h
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	bd = Fn10003(m, b+112)
	a = m.M
	if bd != 0 {
		goto r
	}
	goto h
s:
	cI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cJ
	Fn10157(m, b+672, b+80, 153848, 3885000)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cL
	goto i
N:
	if E == 0 {
		goto i
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	be = Fn10003(m, b+96)
	a = m.M
	if be == 0 {
		goto i
	}
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4684526189866385408
	goto j
O:
	if F == 0 {
		goto j
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	bg = Fn10003(m, b+64)
	a = m.M
	if bg == 0 {
		goto j
	}
	goto t
P:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto Q
}
func Fn1096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aQ, b, aR, aS, aT, aU, aV, aW, aX, aY, d, E, F, G, aZ, a0 int32
	var a1, H, q, a2, a3, a4, a5, a6, I, l, a7, n, r, a8, J, K int32
	var L, a9, ba, N, bb, o, bc, O, bd, be, bf, bg, P, bh, bi, bj int32
	var bk int32
	var c, Q, R, s, S, T, t, U, V, u, W, X, v, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, Y, Z, p, bx, by, bz, bA int64
	var bB, aa, ab, ac, ad, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, w int64
	var bM, bN, bO, ae, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, af, bZ int64
	var b0, ag, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ah int64
	var ce, ai, aj, ak, al, cf, cg, ch, ci, cj, ck, am, an, ao, ap, aq int64
	var cl, x, ar, as, at, au, cm, y, av, aw, ax, cn, z, ay, az, aA int64
	var aB, co, A, aC, aD, aE, cp, B, aF, aG, aH, cq, C, aI, aJ, aK int64
	var cr, D, cs, ct, cu, cv, cw, cx, aL int64
	var cy, aM, aN, cz, aO, aP, cA, cB, cC, cD, cE, cF, e, f, g, h float64
	var i, j, k float64
	aQ = m.G0
	b = aQ - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+848)) < 131073 {
		goto l
	}
	Fn8678(m, b+848)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
l:
	c = 0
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
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(Q) != 0 {
		s = Q
		goto u
	}
	R = 1
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4634204016564240384
	s = R
u:
	S = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.I32_wrap_i64(S) != 0 {
		t = S
		goto v
	}
	T = 2
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	t = T
v:
	U = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if base.I32_wrap_i64(U) != 0 {
		u = U
		goto w
	}
	V = 2
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	u = V
w:
	W = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if base.I32_wrap_i64(W) != 0 {
		v = W
		goto x
	}
	X = 2
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l9))) = 0
	v = X
x:
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	Fn10157(m, b+832, b+552, 97528, 3201432)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bo
	aU = Fn10129(m, b+536, 101936, 16)
	a = m.M
	if aU != 0 {
		goto y
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bq
	Fn10157(m, b+816, b+520, 97528, 3201504)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bs
	aW = Fn10129(m, b+504, 97912, 20)
	a = m.M
	if aW == 0 {
		goto b
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bu
	Fn10157(m, b+800, b+488, 131160, 3201576)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bw
	aY = Fn10129(m, b+472, 127784, 1)
	a = m.M
	if aY != 0 {
		goto b
	}
y:
	Y = 37
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(l1)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	E = d + l1
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(F)
	G = d + F
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(G)+880)))
	cy = *(*float64)(unsafe.Add(a, uint32(G)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cy
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	Fn9870(m, b+784, b+456, b+440, b+424)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	Fn10157(m, b+688, b+408, 97528, 3201648)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aa
	a1 = Fn10129(m, b+392, 102184, 18)
	a = m.M
	if a1 == 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l3)))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if ad != 1 {
		goto z
	}
	if ac != 1 {
		goto c
	}
	if base.F64_eq(aN, aM) != 0 {
		goto d
	}
c:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bS
	I = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bT == 7 {
		goto A
	}
	l = I
B:
	if l == 0 {
		n = I
		goto C
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = a7
C:
	if n == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[10])))
	if int32(uint32(r)>>16) != n {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	J = d + a8
	K = r & 65535
	L = K << 3
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bU
	cB = *(*float64)(unsafe.Add(a, uint32(J+L+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cB
D:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bY
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	N = d + ba
	cC = *(*float64)(unsafe.Add(a, uint32(N)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cC
	af = int64(*(*uint8)(unsafe.Add(a, uint32(N)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bZ
	Fn10157(m, b+736, b+248, 235712, 3201936)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l4)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+720, 2)
	a = m.M
	cE = *(*float64)(unsafe.Add(a, uint32(b)+720))
	o = d + base.I32_trunc_sat_f64_u(cE)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(b0)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = cD
	bc = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bc)
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if O != 0 {
		goto E
	}
	bd = Fn10115(m, 280384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(bd)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b3
	Fn9394(m, b+688, b+232, 2216328, b+216)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
F:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b6
	cc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cd
	Fn9933(m, b+688, b+200, b+184, b+168, b+152, b+136)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
G:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	m.G0 = b + 2896
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l1)
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	P = bg + l1
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	cF = *(*float64)(unsafe.Add(a, uint32(P)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ce = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ce
	Fn10157(m, b+688, b+120, 376, 3202008)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	Fn8763(m, b+656, b+104)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ak
	al = 4688382314583949312
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	cf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	Fn9218(m, b+688, b+88, b+72, b+56)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ao = an + -1
	if 3 < uint64(ao) {
		goto e
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	ap = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ap) {
		goto I
	}
	aq = ap
J:
	x = aq
n:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	as = ar + -1
	if 3 < uint64(as) {
		goto f
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto K
	}
	at = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(at) {
		goto L
	}
	au = at
M:
	y = au
o:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	av = s + -1
	if 3 < uint64(av) {
		goto g
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto N
	}
	aw = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aw) {
		goto O
	}
	ax = aw
P:
	z = ax
p:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	ay = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto h
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto Q
	}
	aA = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aA) {
		goto R
	}
	aB = aA
S:
	A = aB
q:
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = A
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	aC = t + -1
	if 3 < uint64(aC) {
		goto i
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto T
	}
	aD = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aD) {
		goto U
	}
	aE = aD
V:
	B = aE
r:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	j = *(*float64)(unsafe.Add(a, uint32(l8)))
	aF = u + -1
	if 3 < uint64(aF) {
		goto j
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto W
	}
	aG = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(aG) {
		goto X
	}
	aH = aG
Y:
	C = aH
s:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = C
	k = *(*float64)(unsafe.Add(a, uint32(l9)))
	aI = v + -1
	if 3 < uint64(aI) {
		goto k
	}
	switch base.I32_wrap_i64(aI) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto Z
	}
	aJ = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(aJ) {
		goto aa
	}
	aK = aJ
ab:
	D = aK
t:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	cs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	Fn9895(m, b+688, b+40, b+24, b+8, 7, b+568)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto G
d:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	Fn10157(m, b+688, b+312, 207456, 3201720)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = w
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bM
	if w == 0 {
		goto b
	}
	if w != 7 {
		goto ac
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.I32_trunc_sat_f64_u(cz) == 0 {
		goto b
	}
ac:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bO
	Fn10157(m, b+768, b+296, 244688, 3201792)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(ae+-1) {
		goto ad
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto c
	}
	goto b
z:
	H = base.I32_wrap_i64(ac)
	q = base.I32_wrap_i64(ad)
	if q&-129 != 67 {
		goto ae
	}
	if H&-129 == 67 {
		goto af
	}
ae:
	if q != H {
		goto c
	}
	if q != 4 {
		goto ag
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bF
	a2 = Fn10146(m, b+376, b+360)
	a = m.M
	if a2 == 0 {
		goto d
	}
	goto c
af:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bJ
	a3 = Fn10130(m, b+344, b+328)
	a = m.M
	if a3 == 0 {
		goto c
	}
	goto d
ag:
	if base.I32_trunc_sat_f64_u(aN) == base.I32_trunc_sat_f64_u(aM) {
		goto d
	}
	goto c
ad:
	if ae == 0 {
		goto b
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	a6 = Fn10003(m, b+280)
	a = m.M
	if a6 == 0 {
		goto b
	}
	goto c
A:
	l = base.I32_trunc_sat_f64_u(cA)
	goto B
m:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	Fn9162(m, b+688, b+264, 245448, 3201864)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(O)
	goto F
e:
	x = an<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto n
H:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
ah:
	cl = Fn9997(m, e)
	a = m.M
	x = cl
	goto n
I:
	aq = 9221120237041090560
	goto J
f:
	y = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto o
K:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
ai:
	cm = Fn9997(m, f)
	a = m.M
	y = cm
	goto o
L:
	au = 9221120237041090560
	goto M
g:
	z = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto p
N:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
aj:
	cn = Fn9997(m, g)
	a = m.M
	z = cn
	goto p
O:
	ax = 9221120237041090560
	goto P
h:
	A = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
ak:
	co = Fn9997(m, h)
	a = m.M
	A = co
	goto q
R:
	aB = 9221120237041090560
	goto S
i:
	B = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto r
T:
	if base.F64_ge(i, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
al:
	cp = Fn9997(m, i)
	a = m.M
	B = cp
	goto r
U:
	aE = 9221120237041090560
	goto V
j:
	C = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto s
W:
	if base.F64_ge(j, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto j
	}
am:
	cq = Fn9997(m, j)
	a = m.M
	C = cq
	goto s
X:
	aH = 9221120237041090560
	goto Y
k:
	D = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto t
Z:
	if base.F64_ge(k, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto k
	}
an:
	cr = Fn9997(m, k)
	a = m.M
	D = cr
	goto t
aa:
	aK = 9221120237041090560
	goto ab
}
func Fn1616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var av, b, aw, ax, ay, az, aA, aB, C, d, g, aC, h, t, aD, D int32
	var E, F, aE, aF, aG, G, aH, aI, H, e, i, aJ, j, u, aK, I int32
	var J, K, aL, aM, L, aN, aO, f, N, k, aP, l, v, aQ, O, P int32
	var Q, aR, aS, aT, aU, aV, aW, R, n, o, aX, p, w, aY, S, T int32
	var U, aZ, a0, a1, a2, a3, a4, V, q, r, a5, s, x, a6, W, X int32
	var Y, a7, a8, a9, ba, bb, bc, Z, bd, be, bf, bg, bh int32
	var c, bi, bj, aa, bk, bl, ab, bm, bn, bo, bp, bq, br, y, z, bs int64
	var bt, ac, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, ad int64
	var ae, af, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ag int64
	var ah, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ai, ca, cb, cc, cd, A, B, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, aj, ak int64
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, al, cM, cN, cO int64
	var am, an, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, ao int64
	var ap, aq, ar, as, c1, c2, c3, c4, c5, c6, c7, c8, at, au, c9, da float64
	var db, dc, dd float64
	av = m.G0
	b = av - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aw-(b+960)) < 131073 {
		goto d
	}
	Fn8678(m, b+960)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	c = 0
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
	ay = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ay != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
p:
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bj
	Fn1615(m, b+3008, b+784)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if 1 < uint64(aa+-1) {
		goto q
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto e
	}
f:
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	Fn10157(m, b+944, b+432, 97528, 3609384)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	aV = Fn10129(m, b+416, 102344, 23)
	a = m.M
	if aV != 0 {
		goto r
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b9
	aW = Fn10129(m, b+320, 97912, 20)
	a = m.M
	if aW == 0 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ai+-1) {
		goto s
	}
	at = *(*float64)(unsafe.Add(a, uint32(l4)))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(l1)
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = bc + l1
	al = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	dd = *(*float64)(unsafe.Add(a, uint32(Z)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	cM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cM
	Fn10157(m, b+896, b+128, 376, 3609888)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	Fn8763(m, b+816, b+112)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = am
	an = 4687670243366010880
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	cP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	Fn9218(m, b+880, b+96, b+80, b+64)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c0
	Fn9876(m, b+3008, b+48, b+32, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
g:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	m.G0 = b + 3024
	return
a:
	return
t:
	Fn10017(m, 42, 96824)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ab+-1) {
		goto u
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto h
	}
i:
	H = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD == 7 {
		goto v
	}
	i = H
w:
	if i == 0 {
		j = H
		goto x
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+i)+6)))
	j = aJ
x:
	if j == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+j<<2&28)+uint32(_consts[12])))
	if int32(uint32(u)>>16) != j {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+i)+12))
	I = e + aK
	J = u & 65535
	K = J << 3
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bE
	c5 = *(*float64)(unsafe.Add(a, uint32(I+K+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = c5
y:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	aM = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	L = e + aM
	af = int64(*(*uint8)(unsafe.Add(a, uint32(L)+1232)))
	c6 = *(*float64)(unsafe.Add(a, uint32(L)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	bH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bH
	Fn10157(m, b+848, b+608, 303112, 3609168)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bK
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bP
	Fn9876(m, b+3008, b+592, b+576, b+560, b+544)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	f = e
z:
	N = 0
	c7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bQ == 7 {
		goto A
	}
	k = N
B:
	if k == 0 {
		l = N
		goto C
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(f+k)+6)))
	l = aP
C:
	if l == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(f+l<<2&28)+uint32(_consts[13])))
	if int32(uint32(v)>>16) != l {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+k)+12))
	O = f + aQ
	P = v & 65535
	Q = P << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bR
	c8 = *(*float64)(unsafe.Add(a, uint32(O+Q+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = c8
D:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ag
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bV
	Fn10157(m, b+896, b+512, 133880, 3609312)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bY
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b3
	Fn9876(m, b+3008, b+496, b+480, b+464, b+448)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto g
q:
	if aa == 0 {
		goto f
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bl
	aA = Fn10003(m, b+768)
	a = m.M
	if aA == 0 {
		goto f
	}
	goto e
h:
	C = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bo == 7 {
		goto E
	}
	g = C
F:
	if g == 0 {
		h = C
		goto G
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aC
G:
	if h == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[14])))
	if int32(uint32(t)>>16) != h {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	D = d + aD
	E = t & 65535
	F = E << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bp
	c2 = *(*float64)(unsafe.Add(a, uint32(D+F+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = c2
H:
	y = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = y
	Fn10157(m, b+912, b+720, 267424, 3608952)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bt
	aG = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	G = d + aG
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(G)+1232)))
	c3 = *(*float64)(unsafe.Add(a, uint32(G)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ac
	bu = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bu
	Fn10157(m, b+832, b+704, 303112, 3609024)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	Fn9876(m, b+3008, b+688, b+672, b+656, b+640)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = d
	goto z
u:
	if ab == 0 {
		goto i
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bn
	aB = Fn10003(m, b+752)
	a = m.M
	if aB == 0 {
		goto i
	}
	goto h
E:
	g = base.I32_trunc_sat_f64_u(c1)
	goto F
l:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = br
	Fn9162(m, b+3008, b+736, 268152, 3608880)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto H
v:
	i = base.I32_trunc_sat_f64_u(c4)
	goto w
j:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bG
	Fn9162(m, b+3008, b+624, 269240, 3609096)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto y
A:
	k = base.I32_trunc_sat_f64_u(c7)
	goto B
k:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bT
	Fn9162(m, b+3008, b+528, 245352, 3609240)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto D
c:
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cn
	Fn10157(m, b+928, b+288, 127160, 3609528)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cp
	Fn10157(m, b+912, b+272, 97528, 3609600)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cr
	a4 = Fn10129(m, b+256, 308888, 20)
	a = m.M
	if a4 == 0 {
		goto b
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cv
	V = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	db = *(*float64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cw == 7 {
		goto I
	}
	r = V
J:
	if r == 0 {
		s = V
		goto K
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(q+r)+6)))
	s = a5
K:
	if s == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(q+s<<2&28)+uint32(_consts[15])))
	if int32(uint32(x)>>16) != s {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q+r)+12))
	W = q + a6
	X = x & 65535
	Y = X << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cx
	dc = *(*float64)(unsafe.Add(a, uint32(W+Y+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = dc
n:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aj
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cB
	Fn10157(m, b+864, b+224, 127160, 3609744)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cE
	Fn9870(m, b+848, b+208, b+192, b+176)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if ba == 0 {
		goto t
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cL
	Fn9166(m, b+832, b+160, 127160, b+144, 3609816, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
s:
	if ai == 0 {
		goto c
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cl
	a1 = Fn10003(m, b+304)
	a = m.M
	if a1 != 0 {
		goto b
	}
	goto c
r:
	R = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ca == 7 {
		goto L
	}
	o = R
M:
	if o == 0 {
		p = R
		goto N
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(n+o)+6)))
	p = aX
N:
	if p == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(n+p<<2&28)+uint32(_consts[16])))
	if int32(uint32(w)>>16) != p {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n+o)+12))
	S = n + aY
	T = w & 65535
	U = T << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cb
	da = *(*float64)(unsafe.Add(a, uint32(S+U+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = da
O:
	A = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cj
	Fn9876(m, b+3008, b+384, b+368, b+352, b+336)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto g
L:
	o = base.I32_trunc_sat_f64_u(c9)
	goto M
o:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cd
	Fn9162(m, b+3008, b+400, 309648, 3609456)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto O
I:
	r = base.I32_trunc_sat_f64_u(db)
	goto J
m:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cz
	Fn9162(m, b+3008, b+240, 279488, 3609672)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn2015(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, b, ak, al, am, an, e, ao, ap, aq, ar, as, at, au, av, aw int32
	var f, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, g int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var c, a0, a1, h, a2, a3, i, j, a4, a5, a6, a7, k, l, a8, a9 int64
	var ba, bb, n, o, bc, bd, be, bf, p, q, bg, bh, bi, bj, bk, bl int64
	var r, bm, bn, s, t, bo, bp, bq, br, u, v, bs, bt, bu, bv, w int64
	var x, bw, bx, by, bz, y, z, bA, bB, bC, bD, A, B, bE, bF, bG int64
	var bH, bI, bJ, C, bK, bL, bM, bN, bO, bP, D, bQ, bR, bS, bT, E int64
	var F, bU, bV, bW, bX, G, H, bY, bZ, b0, b1, I, J, b2, b3, b4 int64
	var b5, K, L, b6, b7, b8, b9, N, ca, cb, O, P, cc, cd, Q, ce int64
	var cf, R, S, cg, ch, T, ci, cj, ck, cl, cm, cn, co, cp int64
	var U, V, cq, W, X, cr, Y, Z, aa, ab, cs, ac, ad, ae, af, ag float64
	var ah, ai, d float64
	aj = m.G0
	b = aj - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+1168)) < 131073 {
		goto i
	}
	Fn8678(m, b+1168)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
i:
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
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a1
	Fn2008(m, b+1072, b+752)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(h+-1) {
		goto u
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto j
	}
k:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	Fn2009(m, b+992, b+576)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(r+-1) {
		goto v
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+992))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto l
	}
m:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bJ
	Fn2010(m, b+896, b+368)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(C+-1) {
		goto w
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+896))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto n
	}
o:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bP
	Fn2007(m, b+3216, l1, b+320)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if 1 < uint64(D+-1) {
		goto x
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto p
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g < 6 {
		goto e
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cs) == 0) != 0 {
		goto e
	}
	if g|128 == 195 {
		goto e
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	F = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = F
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	Fn9293(m, b+1136, b+272, b+256)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
y:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	H = 4691255201028374528
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bZ
	Fn9233(m, b+1120, b+240, b+224)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b1
	Fn2012(m, b+1088, l1, b+208)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if aO == 0 {
		goto z
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = J
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	Fn9166(m, b+3216, b+192, 437040, b+176, 3751800, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b5
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b7
	Fn9166(m, b+3216, b+160, 437064, b+144, 3751872, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b9
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(N+-1) {
		goto A
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto r
	}
	d = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = d
	aX = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if aX == 0 {
		goto B
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	Fn9166(m, b+3216, b+16, 97528, b, 3751944, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cp
c:
	m.G0 = b + 3232
	return
a:
	return
B:
	Fn10017(m, 42, 96824)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e < 6 {
		goto f
	}
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cq) == 0) != 0 {
		goto f
	}
	if e|128 == 195 {
		goto f
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = i
	j = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = j
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	Fn9293(m, b+1136, b+720, b+704)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
C:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = k
	l = 4691254238955700224
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a9
	Fn9233(m, b+1120, b+688, b+672)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bb
	Fn2012(m, b+1152, l1, b+656)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if ar == 0 {
		goto D
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = o
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	Fn9166(m, b+3216, b+640, 437040, b+624, 3751368, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bf
	p = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bh
	Fn9166(m, b+3216, b+608, 97528, b+592, 3751440, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	goto c
u:
	if h == 0 {
		goto k
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a3
	an = Fn10003(m, b+736)
	a = m.M
	if an == 0 {
		goto k
	}
	goto j
f:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a7
	goto C
D:
	Fn10017(m, 42, 96824)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < 6 {
		goto g
	}
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cr) == 0) != 0 {
		goto g
	}
	if f|128 == 195 {
		goto g
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = s
	t = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = t
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	Fn9293(m, b+1136, b+544, b+528)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
E:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = u
	v = 4691254513833607168
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bt
	Fn9233(m, b+1120, b+512, b+496)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bv
	Fn2012(m, b+1104, l1, b+480)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if aA == 0 {
		goto F
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = x
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	Fn9166(m, b+3216, b+464, 437040, b+448, 3751512, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bz
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bB
	Fn9166(m, b+3216, b+432, 437064, b+416, 3751584, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bD
	A = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bF
	Fn9166(m, b+3216, b+400, 97528, b+384, 3751656, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	goto c
v:
	if r == 0 {
		goto m
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bn
	aw = Fn10003(m, b+560)
	a = m.M
	if aw == 0 {
		goto m
	}
	goto l
g:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = br
	goto E
F:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bN
	Fn2014(m, l0, l1, b+336)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
w:
	if C == 0 {
		goto o
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bL
	aG = Fn10003(m, b+352)
	a = m.M
	if aG == 0 {
		goto o
	}
	goto n
p:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bT
	Fn2012(m, l0, l1, b+288)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
x:
	if D == 0 {
		goto q
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bR
	aJ = Fn10003(m, b+304)
	a = m.M
	if aJ == 0 {
		goto q
	}
	goto p
e:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bX
	goto y
s:
	d = float64(3)
	goto b
t:
	d = float64(2)
	goto b
z:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = O
	P = 4687715323342749696
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = P
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn9903(m, b+816, b+112, b+96)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(Q+-1) {
		goto G
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) != 1 {
		goto h
	}
	goto s
A:
	ae = float64(1)
	if N == 0 {
		d = ae
		goto b
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	aR = Fn10003(m, b+128)
	a = m.M
	if aR == 0 {
		d = ae
		goto b
	}
	goto r
h:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	S = 4682414302907334656
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = S
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn9903(m, b+784, b+64, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(T+-1) {
		goto H
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto d
	}
	goto t
G:
	if Q == 0 {
		goto h
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cf
	aT = Fn10003(m, b+80)
	a = m.M
	if aT != 0 {
		goto s
	}
	goto h
d:
	d = float64(4)
	goto b
H:
	if T == 0 {
		goto d
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	aV = Fn10003(m, b+32)
	a = m.M
	if aV != 0 {
		goto t
	}
	goto d
	goto d
}
func Fn2181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aQ, b, aR, aS, aT, aU, aV, N, O, aW, aX, P, Q, aY, aZ, c int32
	var a0, R, d, a1, h, s, a2, S, T, U, V, a3, a4, a5, i, t int32
	var a6, W, X, Y, Z, a7, a8, a9, j, u, ba, aa, ab, ac, ad, bb int32
	var bc, bd, k, v, be, ae, af, ag, ah, bf, bg, bh, l, w, bi, ai int32
	var aj, ak, al, bj, bk, bl, n, x, bm, am, an, ao, ap, bn, bo, bp int32
	var o, y, bq, aq, ar, as, at, br, bs, bt, bu, bv, p, z, bw, au int32
	var av, aw, ax, bx, by, bz int32
	var g, ay, bA, bB, bC, bD, A, bE, bF, az, bG, q, bH, bI, bJ, bK int64
	var aA, bL, aB, aC, r, bM, bN, aD, e, bO, B, bP, bQ, bR, bS, bT int64
	var bU, C, bV, bW, bX, bY, bZ, b0, D, b1, b2, b3, b4, b5, b6, E int64
	var b7, b8, b9, ca, cb, cc, F, cd, ce, cf, cg, ch, ci, G, cj, ck int64
	var cl, cm, cn, co, H, cp, cq, cr, cs, ct, cu, I, cv, cw, cx, cy int64
	var J, cz, cA, cB, cC, cD, cE int64
	var aE, aF, K, aG, cF, cG, cH, f, aH, aI, aJ, aK, aL, aM, aN, L float64
	var aO, aP float64
	aQ = m.G0
	b = aQ - 2784
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+672)) < 131073 {
		goto d
	}
	Fn8678(m, b+672)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ay+-1) {
		goto x
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 441144)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bD
	Fn10157(m, b+2768, b+560, 438496, 4462656)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	A = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = K
	if 1 < uint64(A+-1) {
		goto y
	}
	aG = float64(0)
	if base.F64_gt(K, aG)|base.F64_lt(K, aG) == 1 {
		goto g
	}
h:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = P + l1
	cG = *(*float64)(unsafe.Add(a, uint32(Q)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cG
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	bL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bL
	Fn10157(m, b+2768, b+464, 440376, 4462800)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aC
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bN
	Fn9870(m, b+2768, b+448, b+432, b+416)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = P
z:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aD
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	bO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bO
	Fn10157(m, b+2768, b+400, 312776, 4462872)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if base.I32_wrap_i64(e) == 0 {
		goto A
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	B = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = f
	R = 0
	if e == 7 {
		goto B
	}
	d = R
C:
	if d == 0 {
		h = R
		goto D
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	h = a1
D:
	if h == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[17])))
	if int32(uint32(s)>>16) != h {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	S = c + a2
	T = s & 65535
	U = 3
	V = T << (uint(U) % 32)
	*(*float64)(unsafe.Add(a, uint32(S+V+s&65528)+8)) = aH
	*(*uint8)(unsafe.Add(a, uint32(S+T+V&524224))) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < uint32(U) {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bU
	Fn10157(m, b+2768, b+352, 182856, 4463016)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	C = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = aI
	if d != 0 {
		goto E
	}
	i = 0
F:
	if i == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[18])))
	if int32(uint32(t)>>16) != i {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	W = c + a6
	X = t & 65535
	Y = 3
	Z = X << (uint(Y) % 32)
	*(*float64)(unsafe.Add(a, uint32(W+Z+t&65528)+8)) = aI
	*(*uint8)(unsafe.Add(a, uint32(W+X+Z&524224))) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < uint32(Y) {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b0
	Fn10157(m, b+2768, b+304, 438040, 4463160)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	D = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = aJ
	if d != 0 {
		goto G
	}
	j = 0
H:
	if j == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[19])))
	if int32(uint32(u)>>16) != j {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aa = c + ba
	ab = u & 65535
	ac = 3
	ad = ab << (uint(ac) % 32)
	*(*float64)(unsafe.Add(a, uint32(aa+ad+u&65528)+8)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(aa+ab+ad&524224))) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < uint32(ac) {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b6
	Fn10157(m, b+2768, b+256, 261248, 4463304)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	E = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = aK
	if d != 0 {
		goto I
	}
	k = 0
J:
	if k == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[20])))
	if int32(uint32(v)>>16) != k {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ae = c + be
	af = v & 65535
	ag = 3
	ah = af << (uint(ag) % 32)
	*(*float64)(unsafe.Add(a, uint32(ae+ah+v&65528)+8)) = aK
	*(*uint8)(unsafe.Add(a, uint32(ae+af+ah&524224))) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < uint32(ag) {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cc
	Fn10157(m, b+2768, b+208, 438000, 4463448)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	F = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = aL
	if d != 0 {
		goto K
	}
	l = 0
L:
	if l == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[21])))
	if int32(uint32(w)>>16) != l {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ai = c + bi
	aj = w & 65535
	ak = 3
	al = aj << (uint(ak) % 32)
	*(*float64)(unsafe.Add(a, uint32(ai+al+w&65528)+8)) = aL
	*(*uint8)(unsafe.Add(a, uint32(ai+aj+al&524224))) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < uint32(ak) {
		goto r
	}
	Fn10056(m, d)
	a = m.M
r:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	Fn10157(m, b+2768, b+160, 437960, 4463592)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	G = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = aM
	if d != 0 {
		goto M
	}
	n = 0
N:
	if n == 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[22])))
	if int32(uint32(x)>>16) != n {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	am = c + bm
	an = x & 65535
	ao = 3
	ap = an << (uint(ao) % 32)
	*(*float64)(unsafe.Add(a, uint32(am+ap+x&65528)+8)) = aM
	*(*uint8)(unsafe.Add(a, uint32(am+an+ap&524224))) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < uint32(ao) {
		goto t
	}
	Fn10056(m, d)
	a = m.M
t:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	Fn10157(m, b+2768, b+112, 437744, 4463736)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	H = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = aN
	if d != 0 {
		goto O
	}
	o = 0
P:
	if o == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[23])))
	if int32(uint32(y)>>16) != o {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aq = c + bq
	ar = y & 65535
	as = 3
	at = ar << (uint(as) % 32)
	*(*float64)(unsafe.Add(a, uint32(aq+at+y&65528)+8)) = aN
	*(*uint8)(unsafe.Add(a, uint32(aq+ar+at&524224))) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < uint32(as) {
		goto v
	}
	Fn10056(m, d)
	a = m.M
v:
	ct = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	Fn10157(m, b+2768, b+64, 536280, 4463880)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	I = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = L
	if 1 < uint64(I+-1) {
		goto Q
	}
	aO = float64(0)
	if base.F64_gt(L, aO)|base.F64_lt(L, aO) != 1 {
		goto c
	}
b:
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cE
	m.G0 = b + 2784
	return
x:
	if ay == 0 {
		goto f
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bB
	aT = Fn10003(m, b+576)
	a = m.M
	if aT == 0 {
		goto f
	}
	goto e
g:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = N + l1
	cF = *(*float64)(unsafe.Add(a, uint32(O)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cF
	az = int64(*(*uint8)(unsafe.Add(a, uint32(O)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = az
	bG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bG
	Fn10157(m, b+624, b+528, 440360, 4462728)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	bH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bK
	Fn9870(m, b+2768, b+512, b+496, b+480)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = N
	goto z
y:
	if A == 0 {
		goto h
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bF
	aV = Fn10003(m, b+544)
	a = m.M
	if aV == 0 {
		goto h
	}
	goto g
A:
	Fn10017(m, 42, 96824)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	d = base.I32_trunc_sat_f64_u(f)
	goto C
i:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bS
	Fn9166(m, b+2768, b+384, 312776, b+368, 4462944, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
E:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	i = a5
	goto F
k:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bY
	Fn9166(m, b+2768, b+336, 182856, b+320, 4463088, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto l
G:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	j = a9
	goto H
m:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b4
	Fn9166(m, b+2768, b+288, 438040, b+272, 4463232, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto n
I:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = bd
	goto J
o:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ca
	Fn9166(m, b+2768, b+240, 261248, b+224, 4463376, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto p
K:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	l = bh
	goto L
q:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	Fn9166(m, b+2768, b+192, 438000, b+176, 4463520, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto r
M:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	n = bl
	goto N
s:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cm
	Fn9166(m, b+2768, b+144, 437960, b+128, 4463664, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto t
O:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	o = bp
	goto P
u:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cs
	Fn9166(m, b+2768, b+96, 437744, b+80, 4463808, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto v
c:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cy
	Fn10157(m, b+2768, b+32, 437976, 4463952)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = J
	aP = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = f
	if d != 0 {
		goto R
	}
	p = 0
S:
	if p == 0 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[24])))
	if int32(uint32(z)>>16) != p {
		goto w
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	au = c + bw
	av = z & 65535
	aw = 3
	ax = av << (uint(aw) % 32)
	*(*float64)(unsafe.Add(a, uint32(au+ax+z&65528)+8)) = aP
	*(*uint8)(unsafe.Add(a, uint32(au+av+ax&524224))) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < uint32(aw) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
	goto b
Q:
	if I == 0 {
		goto c
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cw
	bt = Fn10003(m, b+48)
	a = m.M
	if bt != 0 {
		goto b
	}
	goto c
R:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	p = bv
	goto S
w:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cC
	Fn9166(m, b+2768, b+16, 437976, b, 4464024, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aT, b, aU, aV, Q, c, e, aW, f, x, aX, R, S, T, aY, aZ int32
	var U, g, a0, h, y, a1, V, W, X, a2, a3, a4, a5, z, A, i int32
	var a6, j, B, a7, Y, Z, aa, a8, a9, C, k, ba, l, D, bb, ab int32
	var ac, ad, bc, bd, be, ae, n, bf, o, E, bg, af, ag, ah, bh, bi int32
	var bj, ai, p, bk, q, F, bl, aj, ak, al, bm, am, bn, an, r, bo int32
	var s, G, bp, ao, ap, aq, bq, br, bs, bt, ar, t, bu, u, H, bv int32
	var as, at, au, bw, bx, av, v, by, w, I, bz, aw, ax, ay, bA, bB int32
	var d, bC, bD, bE, bF, J, K, bG, bH, bI, bJ, az, aA, aB, aC, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, aD, aE, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, aF, aG, b4, b5, b6, b7, b8, b9, ca, cb, aH int64
	var aI, cc, cd, aJ, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aK, co int64
	var cp, cq, cr, cs, aL, aM, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int64
	var cD, cE, cF, cG, cH, cI, L, N, aN, aO, cJ, cK, cL, cM, cN, cO int64
	var O, P, aP, aQ, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, aR, aS, c5, c6, c7, c8 float64
	var c9, da, db, dc, dd float64
	aT = m.G0
	b = aT - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aU-(b+912)) < 131073 {
		goto c
	}
	Fn8678(m, b+912)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
c:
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
	Q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cV = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC == 7 {
		goto o
	}
	e = Q
p:
	if e == 0 {
		f = Q
		goto q
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aW
q:
	if f == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[25])))
	if int32(uint32(x)>>16) != f {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	R = c + aX
	S = x & 65535
	T = S << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bD
	cW = *(*float64)(unsafe.Add(a, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cW
r:
	J = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	Fn10157(m, b+864, b+624, 214544, 3320448)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	U = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG == 7 {
		goto s
	}
	g = U
t:
	if g == 0 {
		h = U
		goto u
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a0
u:
	if h == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[26])))
	if int32(uint32(y)>>16) != h {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	V = c + a1
	W = y & 65535
	X = W << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bH
	cY = *(*float64)(unsafe.Add(a, uint32(V+X+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cY
v:
	az = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	Fn10157(m, b+832, b+592, 267640, 3320592)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aB
	aC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aB
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bL
	Fn2212(m, b+816, b+576, b+560)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bR
	Fn9870(m, b+736, b+544, b+528, b+512)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	z = 0
	A = Fn10106(m, z, 2)
	a = m.M
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bS == 7 {
		goto w
	}
	i = z
x:
	if i == 0 {
		j = z
		goto y
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a6
y:
	if j == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[27])))
	if int32(uint32(B)>>16) != j {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Y = c + a7
	Z = B & 65535
	aa = Z << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bT
	c0 = *(*float64)(unsafe.Add(a, uint32(Y+aa+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = c0
z:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aD
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bX
	Fn9881(m, b+704, b+480, b+464)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bZ
	C = 0
	Fn10112(m, A, C, b+448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+A))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(A)
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto A
	}
	k = C
B:
	if k == 0 {
		l = C
		goto C
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ba
C:
	if l == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[28])))
	if int32(uint32(D)>>16) != l {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ab = c + bb
	ac = D & 65535
	ad = ac << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b1
	c2 = *(*float64)(unsafe.Add(a, uint32(ab+ad+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = c2
D:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aF
	Fn10157(m, b+880, b+416, 214584, 3320808)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b7
	Fn9881(m, b+736, b+400, b+384)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ae = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b8 == 7 {
		goto E
	}
	n = ae
F:
	if n == 0 {
		o = ae
		goto G
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bf
G:
	if o == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[29])))
	if int32(uint32(E)>>16) != o {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	af = c + bg
	ag = E & 65535
	ah = ag << 3
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b9
	c4 = *(*float64)(unsafe.Add(a, uint32(af+ah+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = c4
H:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aH
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cd
	Fn9881(m, b+688, b+352, b+336)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(aJ+-1) {
		goto I
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto i
	}
b:
	ar = 0
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cF == 7 {
		goto J
	}
	t = ar
K:
	if t == 0 {
		u = ar
		goto L
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bu
L:
	if u == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[30])))
	if int32(uint32(H)>>16) != u {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	as = c + bv
	at = H & 65535
	au = at << 3
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cG
	db = *(*float64)(unsafe.Add(a, uint32(as+au+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = db
M:
	L = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = L
	aN = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aN
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	Fn9870(m, b+736, b+128, b+112, b+96)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	av = 0
	dc = *(*float64)(unsafe.Add(a, uint32(l2)))
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cL == 7 {
		goto N
	}
	v = av
O:
	if v == 0 {
		w = av
		goto P
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = by
P:
	if w == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[31])))
	if int32(uint32(I)>>16) != w {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aw = c + bz
	ax = I & 65535
	ay = ax << 3
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cM
	dd = *(*float64)(unsafe.Add(a, uint32(aw+ay+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = dd
l:
	O = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = P
	aP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aP
	aQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		m.G0 = b + 2960
		return
	}
a:
	return
o:
	e = base.I32_trunc_sat_f64_u(cV)
	goto p
d:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bF
	Fn9162(m, b+736, b+640, 268136, 3320376)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto r
s:
	g = base.I32_trunc_sat_f64_u(cX)
	goto t
e:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bJ
	Fn9162(m, b+736, b+608, 268136, 3320520)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto v
w:
	i = base.I32_trunc_sat_f64_u(cZ)
	goto x
f:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bV
	Fn9162(m, b+736, b+496, 269720, 3320664)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto z
A:
	k = base.I32_trunc_sat_f64_u(c1)
	goto B
g:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b3
	Fn9162(m, b+736, b+432, 268136, 3320736)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto D
E:
	n = base.I32_trunc_sat_f64_u(c3)
	goto F
h:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cb
	Fn9162(m, b+736, b+368, 267976, 3320880)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto H
i:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ch
	ai = 0
	c5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ci == 7 {
		goto Q
	}
	p = ai
R:
	if p == 0 {
		q = ai
		goto S
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bk
S:
	if q == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[32])))
	if int32(uint32(F)>>16) != q {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aj = c + bl
	ak = F & 65535
	al = ak << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cj
	c6 = *(*float64)(unsafe.Add(a, uint32(aj+al+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = c6
T:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cn
	am = c + l1
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(am)+144)))
	c7 = *(*float64)(unsafe.Add(a, uint32(am)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = co
	Fn10157(m, b+816, b+288, 236080, 3321024)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	an = 0
	c8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cp == 7 {
		goto U
	}
	r = an
V:
	if r == 0 {
		s = an
		goto W
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bo
W:
	if s == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[33])))
	if int32(uint32(G)>>16) != s {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ao = c + bp
	ap = G & 65535
	aq = ap << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cq
	c9 = *(*float64)(unsafe.Add(a, uint32(ao+aq+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = c9
X:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	Fn10157(m, b+768, b+256, 263688, 3321168)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cw
	Fn9881(m, b+752, b+240, b+224)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cz
	Fn9876(m, b+736, b+208, b+192, b+176, b+160)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
I:
	if aJ == 0 {
		goto b
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cf
	bj = Fn10003(m, b+320)
	a = m.M
	if bj == 0 {
		goto b
	}
	goto i
Q:
	p = base.I32_trunc_sat_f64_u(c5)
	goto R
m:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cl
	Fn9162(m, b+736, b+304, 245448, 3320952)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto T
U:
	r = base.I32_trunc_sat_f64_u(c8)
	goto V
n:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cs
	Fn9162(m, b+736, b+272, 245536, 3321096)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto X
J:
	t = base.I32_trunc_sat_f64_u(da)
	goto K
j:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cI
	Fn9162(m, b+736, b+144, 268080, 3321240)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto M
N:
	v = base.I32_trunc_sat_f64_u(dc)
	goto O
k:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	Fn9162(m, b+736, b+80, 281288, 3321312)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn2934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aP, b, aQ, aR, N, O, aS, P, x, d, aT, Q, aU, aV, e, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var f, R, S, q, T, U, y, V, W, r, X, Y, s, a7, a8, a9 int64
	var Z, ba, bb, bc, bd, be, aa, bf, z, bg, bh, t, ab, ac, ad, ae int64
	var bi, A, g, af, ag, ah, bj, B, ai, aj, ak, bk, C, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, u, al, am, an, ao, bu, D, ap, aq, ar int64
	var bv, E, as, at, au, bw, F, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, av, v, aw, ax, ay, bI, G, az, aA, aB, bJ, H, aC, aD int64
	var aE, bK, I, bL, bM, bN, bO, bP, bQ, bR, bS, bT, w, aF, aG, aH int64
	var aI, bU, J, aJ, aK, aL, bV, K, aM, aN, aO, bW, L, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, h, i, j, ca, cb, cc, cd, ce, k, c, cf, l, n, cg, o float64
	var ch, p float64
	aP = m.G0
	b = aP - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aQ-(b+736)) < 131073 {
		goto n
	}
	Fn8678(m, b+736)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
n:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(R) != 0 {
		q = R
		goto A
	}
	S = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	q = S
A:
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(T) != 0 {
		y = T
		goto B
	}
	U = 72
	N = 0
	O = Fn10106(m, N, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = U
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_convert_i32_u(O)
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(O+aS))) = N
	y = U
B:
	V = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(V) != 0 {
		r = V
		goto C
	}
	W = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	r = W
C:
	X = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.I32_wrap_i64(X) == 0 {
		goto D
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(l7)))
	s = X
	h = b9
E:
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a8
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	P = 5
	Fn9120(m, b+688, P)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+688))
	d = x + base.I32_trunc_sat_f64_u(ca)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(r)
	aT = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681602313570222080
	cb = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cb
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = i
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = h
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	if Q != 0 {
		goto F
	}
	aU = Fn10115(m, 182616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aU)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bc
	Fn9394(m, b+640, b+336, 2168952, b+320)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
G:
	e = x + l1
	cc = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = be
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	Fn10157(m, b+640, b+304, 99912, 2779944)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cd
	z = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bg
	ce = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ce
	bh = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	Fn10157(m, b+640, b+288, 146776, 2780016)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = t
	k = *(*float64)(unsafe.Add(a, uint32(b)+640))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+648))
	ac = ab + -1
	if 3 < uint64(ac) {
		goto b
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto H
	}
	ad = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ad) {
		goto I
	}
	ae = ad
J:
	A = ae
o:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	c = *(*float64)(unsafe.Add(a, uint32(b)+720))
	g = *(*int64)(unsafe.Add(a, uint32(b)+728))
	af = g + -1
	if 3 < uint64(af) {
		goto c
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto K
	}
	ag = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ag) {
		goto L
	}
	ah = ag
M:
	B = ah
p:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -536561674207912
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	ai = q + -1
	if 3 < uint64(ai) {
		goto d
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto N
	}
	aj = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(aj) {
		goto O
	}
	ak = aj
P:
	C = ak
q:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	bl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	Fn9895(m, b+640, b+272, b+256, b+240, 5, b+568)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	br = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = br
	cf = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cf
	bs = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bt
	Fn10157(m, b+640, b+224, 146936, 2780088)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u
	l = *(*float64)(unsafe.Add(a, uint32(b)+640))
	al = *(*int64)(unsafe.Add(a, uint32(b)+648))
	am = al + -1
	if 3 < uint64(am) {
		goto e
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto Q
	}
	an = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(an) {
		goto R
	}
	ao = an
S:
	D = ao
r:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	ap = g + -1
	if 3 < uint64(ap) {
		goto f
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto T
	}
	aq = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aq) {
		goto U
	}
	ar = aq
V:
	E = ar
s:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = -536561674207752
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	as = y + -1
	if 3 < uint64(as) {
		goto g
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto W
	}
	at = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(at) {
		goto X
	}
	au = at
Y:
	F = au
t:
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	bx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bC
	Fn9895(m, b+640, b+208, b+192, b+176, 5, b+496)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bD
	cg = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cg
	if base.I32_wrap_i64(z) != 9 {
		goto Z
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bF
	Fn8799(m, b+640, b+144)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
aa:
	av = *(*int64)(unsafe.Add(a, uint32(b)+648))
	o = *(*float64)(unsafe.Add(a, uint32(b)+640))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	aw = av + -1
	if 3 < uint64(aw) {
		goto h
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ab
	}
	ax = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ax) {
		goto ac
	}
	ay = ax
ad:
	G = ay
u:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	az = g + -1
	if 3 < uint64(az) {
		goto i
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ae
	}
	aA = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aA) {
		goto af
	}
	aB = aA
ag:
	H = aB
v:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674308400
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	aC = r + -1
	if 3 < uint64(aC) {
		goto j
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ah
	}
	aD = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aD) {
		goto ai
	}
	aE = aD
aj:
	I = aE
w:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = I
	bL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	Fn9895(m, b+640, b+128, b+112, b+96, 5, b+424)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bR
	ch = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ch
	bS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	Fn10157(m, b+640, b+80, 146384, 2780232)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	p = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	aG = aF + -1
	if 3 < uint64(aG) {
		goto k
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ak
	}
	aH = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aH) {
		goto al
	}
	aI = aH
am:
	J = aI
x:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	aJ = g + -1
	if 3 < uint64(aJ) {
		goto l
	}
	switch base.I32_wrap_i64(aJ) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto an
	}
	aK = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aK) {
		goto ao
	}
	aL = aK
ap:
	K = aL
y:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674208304
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	aM = s + -1
	if 3 < uint64(aM) {
		goto m
	}
	switch base.I32_wrap_i64(aM) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aq
	}
	aN = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aN) {
		goto ar
	}
	aO = aN
as:
	L = aO
z:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	bX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b2
	Fn9895(m, b+640, b+64, b+48, b+32, 5, b+352)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 0 {
		goto at
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	Fn10004(m, l0, b+16, b)
	a = m.M
au:
	m.G0 = b + 2784
	return
a:
	return
D:
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	s = Y
	h = float64(0)
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(Q)
	goto G
b:
	A = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
H:
	if base.F64_ge(k, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
av:
	bi = Fn9997(m, k)
	a = m.M
	A = bi
	goto o
I:
	ae = 9221120237041090560
	goto J
c:
	B = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
K:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
aw:
	bj = Fn9997(m, c)
	a = m.M
	B = bj
	goto p
L:
	ah = 9221120237041090560
	goto M
d:
	C = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
N:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
ax:
	bk = Fn9997(m, j)
	a = m.M
	C = bk
	goto q
O:
	ak = 9221120237041090560
	goto P
e:
	D = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
Q:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
ay:
	bu = Fn9997(m, l)
	a = m.M
	D = bu
	goto r
R:
	ao = 9221120237041090560
	goto S
f:
	E = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
T:
	if base.F64_ge(c, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
az:
	bv = Fn9997(m, c)
	a = m.M
	E = bv
	goto s
U:
	ar = 9221120237041090560
	goto V
g:
	F = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
W:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
aA:
	bw = Fn9997(m, n)
	a = m.M
	F = bw
	goto t
X:
	au = 9221120237041090560
	goto Y
Z:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	Fn10157(m, b+640, b+160, 46288, 2780160)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto aa
h:
	G = av<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
ab:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
aB:
	bI = Fn9997(m, o)
	a = m.M
	G = bI
	goto u
ac:
	ay = 9221120237041090560
	goto ad
i:
	H = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
ae:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
aC:
	bJ = Fn9997(m, c)
	a = m.M
	H = bJ
	goto v
af:
	aB = 9221120237041090560
	goto ag
j:
	I = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto w
ah:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto j
	}
aD:
	bK = Fn9997(m, i)
	a = m.M
	I = bK
	goto w
ai:
	aE = 9221120237041090560
	goto aj
k:
	J = aF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ak:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aE
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aE:
	bU = Fn9997(m, p)
	a = m.M
	J = bU
	goto x
al:
	aI = 9221120237041090560
	goto am
l:
	K = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
an:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aF
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aF:
	bV = Fn9997(m, c)
	a = m.M
	K = bV
	goto y
ao:
	aL = 9221120237041090560
	goto ap
m:
	L = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto z
aq:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aG
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto m
	}
aG:
	bW = Fn9997(m, h)
	a = m.M
	L = bW
	goto z
ar:
	aO = 9221120237041090560
	goto as
at:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto au
}
func Fn3583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, aW, aX, aY, N, c, e, aZ, f, y, a0, O, P, Q, a1 int32
	var a2, R, g, a3, h, z, a4, S, T, U, a5, a6, a7, V, i, a8 int32
	var j, A, a9, W, X, Y, ba, bb, bc, bd, Z, k, be, l, B, bf int32
	var aa, ab, ac, bg, ad, n, bh, o, C, bi, ae, af, ag, bj, ah, p int32
	var bk, q, D, bl, ai, aj, ak, bm, bn, bo, al, E, bp, bq, am, r int32
	var br, s, F, bs, an, ao, ap, bt, bu, aq, t, bv, u, G, bw, ar int32
	var as, at, bx, by, au, v, bz, w, H, bA, av, aw, ax, bB, bC, bD int32
	var bE int32
	var d, bF, bG, bH, bI, I, J, bJ, bK, bL, bM, bN, bO, ay, az, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, aA, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var aB, aC, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var x, aD, cj, ck, cl, cm, aE, aF, cn, co, cp, cq, aG, aH, cr, cs int64
	var ct, cu, aI, aJ, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, K, L, aK, aL, aM, aN, cJ, cK, aO, cL, cM, cN, cO, cP int64
	var cQ, aP, cR, cS, cT, cU, cV, cW, aQ int64
	var cX, cY, cZ, c0, aR, aS, c1, c2, c3, c4, c5, c6, c7, c8, c9, aT float64
	var aU, da, db, dc, dd float64
	aV = m.G0
	b = aV - 2800
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+704)) < 131073 {
		goto e
	}
	Fn8678(m, b+704)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
r:
	N = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cX = *(*float64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bF == 7 {
		goto s
	}
	e = N
t:
	if e == 0 {
		f = N
		goto u
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aZ
u:
	if f == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[35])))
	if int32(uint32(y)>>16) != f {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	O = c + a0
	P = y & 65535
	Q = P << 3
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bG
	cY = *(*float64)(unsafe.Add(a, uint32(O+Q+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cY
v:
	I = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	Fn10157(m, b+640, b+512, 443864, 4006104)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bK
	R = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bL == 7 {
		goto w
	}
	g = R
x:
	if g == 0 {
		h = R
		goto y
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a3
y:
	if h == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[36])))
	if int32(uint32(z)>>16) != h {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	S = c + a4
	T = z & 65535
	U = T << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bM
	c0 = *(*float64)(unsafe.Add(a, uint32(S+U+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = c0
z:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = az
	bP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = az
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	Fn9933(m, b+688, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(aA+-1) {
		goto A
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto h
	}
d:
	Z = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cf == 7 {
		goto B
	}
	k = Z
C:
	if k == 0 {
		l = Z
		goto D
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = be
D:
	if l == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[37])))
	if int32(uint32(B)>>16) != l {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aa = c + bf
	ab = B & 65535
	ac = ab << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cg
	c4 = *(*float64)(unsafe.Add(a, uint32(aa+ac+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = c4
E:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	if x == 1 {
		goto F
	}
	if base.I32_wrap_i64(x) != 1 {
		goto j
	}
c:
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cE
	am = 0
	da = *(*float64)(unsafe.Add(a, uint32(l1)))
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cF == 7 {
		goto G
	}
	r = am
H:
	if r == 0 {
		s = am
		goto I
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = br
I:
	if s == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[38])))
	if int32(uint32(F)>>16) != s {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	an = c + bs
	ao = F & 65535
	ap = ao << 3
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cG
	db = *(*float64)(unsafe.Add(a, uint32(an+ap+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = db
J:
	K = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	aK = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aM
	aN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	Fn9876(m, b+2784, b+112, b+96, b+80, b+64)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
b:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aO
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cL
	if base.I32_wrap_i64(aO) == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = -4616189618054758400
	aq = 0
	dc = *(*float64)(unsafe.Add(a, uint32(l1)))
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cM == 7 {
		goto L
	}
	t = aq
M:
	if t == 0 {
		u = aq
		goto N
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bv
N:
	if u == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[39])))
	if int32(uint32(G)>>16) != u {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ar = c + bw
	as = G & 65535
	at = as << 3
	*(*int64)(unsafe.Add(a, uint32(ar+at+G&65528)+8)) = -4616189618054758400
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))) = uint8(bx)
O:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aP
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cR
	if base.I32_wrap_i64(aP) == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = -4616189618054758400
	au = 0
	dd = *(*float64)(unsafe.Add(a, uint32(l1)))
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cS == 7 {
		goto Q
	}
	v = au
R:
	if v == 0 {
		w = au
		goto S
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bz
S:
	if w == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[40])))
	if int32(uint32(H)>>16) != w {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	av = c + bA
	aw = H & 65535
	ax = aw << 3
	*(*int64)(unsafe.Add(a, uint32(av+ax+H&65528)+8)) = -4616189618054758400
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))) = uint8(bB)
n:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	m.G0 = b + 2800
	return
a:
	return
s:
	e = base.I32_trunc_sat_f64_u(cX)
	goto t
f:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bI
	Fn9162(m, b+2784, b+528, 443848, 4006032)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto v
w:
	g = base.I32_trunc_sat_f64_u(cZ)
	goto x
g:
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bO
	Fn9162(m, b+2784, b+496, 450648, 4006176)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto z
h:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b0
	V = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b1 == 7 {
		goto T
	}
	i = V
U:
	if i == 0 {
		j = V
		goto V
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a8
V:
	if j == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[41])))
	if int32(uint32(A)>>16) != j {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	W = c + a9
	X = A & 65535
	Y = X << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = b2
	c2 = *(*float64)(unsafe.Add(a, uint32(W+Y+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = c2
W:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aB
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b6
	Fn10157(m, b+624, b+368, 128032, 4006320)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b8
	Fn10157(m, b+608, b+352, 128016, 4006392)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cb
	Fn9870(m, b+2784, b+336, b+320, b+304)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto d
A:
	if aA == 0 {
		goto d
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	a7 = Fn10003(m, b+400)
	a = m.M
	if a7 == 0 {
		goto d
	}
	goto h
T:
	i = base.I32_trunc_sat_f64_u(c1)
	goto U
o:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	Fn9162(m, b+2784, b+384, 443880, 4006248)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto W
B:
	k = base.I32_trunc_sat_f64_u(c3)
	goto C
i:
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ci
	Fn9162(m, b+2784, b+288, 450912, 4006464)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto E
j:
	ad = 0
	c6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cj == 7 {
		goto X
	}
	n = ad
Y:
	if n == 0 {
		o = ad
		goto Z
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bh
Z:
	if o == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[42])))
	if int32(uint32(C)>>16) != o {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ae = c + bi
	af = C & 65535
	ag = af << 3
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ck
	c7 = *(*float64)(unsafe.Add(a, uint32(ae+ag+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = c7
aa:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aE
	ah = 0
	c8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cn == 7 {
		goto ab
	}
	p = ah
ac:
	if p == 0 {
		q = ah
		goto ad
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bk
ad:
	if q == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[43])))
	if int32(uint32(D)>>16) != q {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ai = c + bl
	aj = D & 65535
	ak = aj << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = co
	c9 = *(*float64)(unsafe.Add(a, uint32(ai+ak+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = c9
ae:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	Fn10157(m, b+592, b+240, 442192, 4006680)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cu
	Fn9881(m, b+576, b+224, b+208)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if aJ != 1 {
		goto af
	}
	if aI != 1 {
		goto b
	}
	if base.F64_eq(aT, aU) != 0 {
		goto c
	}
	goto b
F:
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(c5, float64(-1)) != 0 {
		goto b
	}
	goto j
X:
	n = base.I32_trunc_sat_f64_u(c6)
	goto Y
p:
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cm
	Fn9162(m, b+2784, b+272, 450912, 4006536)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto aa
ab:
	p = base.I32_trunc_sat_f64_u(c8)
	goto ac
q:
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cq
	Fn9162(m, b+2784, b+256, 441472, 4006608)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto ae
af:
	al = base.I32_wrap_i64(aI)
	E = base.I32_wrap_i64(aJ)
	if E&-129 != 67 {
		goto ag
	}
	if al&-129 == 67 {
		goto ah
	}
ag:
	if E != al {
		goto b
	}
	if E != 4 {
		goto ai
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
	bp = Fn10146(m, b+192, b+176)
	a = m.M
	if bp == 0 {
		goto c
	}
	goto b
ah:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cC
	bq = Fn10130(m, b+160, b+144)
	a = m.M
	if bq == 0 {
		goto b
	}
	goto c
ai:
	if base.I32_trunc_sat_f64_u(aT) == base.I32_trunc_sat_f64_u(aU) {
		goto c
	}
	goto b
G:
	r = base.I32_trunc_sat_f64_u(da)
	goto H
k:
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cI
	Fn9162(m, b+2784, b+128, 441968, 4006752)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto J
P:
	Fn10017(m, 42, 96824)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	t = base.I32_trunc_sat_f64_u(dc)
	goto M
l:
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cQ
	Fn9166(m, b+2784, b+48, 450912, b+32, 4006824, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto O
Q:
	v = base.I32_trunc_sat_f64_u(dd)
	goto R
m:
	cT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cW
	Fn9166(m, b+2784, b+16, 450872, b, 4006896, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn3769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ag, b, ah, ai, aj, ak, al, am, an, ao, ap, aq, i, p, ar, as int32
	var at, au, av, k, aw, ax, ay, az, aA, q, e, r, l, aB, aC, aD int32
	var s, aE, aF, aG, aH, t, u, f, v, n, aI, aJ, aK, w, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, x, o, aT, aU, aV, aW int32
	var c, y, aX, aY, aZ, a0, a1, a2, a3, a4, z, A, a5, a6, B, C int64
	var D, E, a7, a8, F, a9, ba, bb, bc, bd, be, bf, bg, bh, G, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, g, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, H, I, bK, J int64
	var bL, bM, bN, bO, bP, K, h, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, L, N, b8, O, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, P, ck, cl, Q, R, cm, cn, S int64
	var T, co, cp, cq, cr, cs, ct, cu, cv, U, V, cw, cx, W, X, cy int64
	var cz int64
	var Y, Z, cA, aa, ab, d, cB, cC, cD, cE, j, cF, cG, ac, ad, ae float64
	var af float64
	_ = aw
	ag = m.G0
	b = ag - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+960)) < 131073 {
		goto n
	}
	Fn8678(m, b+960)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(y+-1) {
		goto w
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l6)))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto o
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(l1)
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	p = i + l1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	cA = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a9
	Fn10157(m, b+896, b+576, 6328, 2936760)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bb
	Fn10157(m, b+880, b+560, 212688, 2936832)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
	Fn10157(m, b+864, b+544, 97528, 2936904)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bh
	Fn9878(m, b+928, b+528, b+512)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(G+-1) {
		goto x
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+928))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto p
	}
e:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW == 0 {
		goto y
	}
	W = 2
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cz
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 3008
	return
a:
	return
o:
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a0
	Fn10157(m, b+944, b+704, 97528, 2936544)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a2
	al = Fn10129(m, b+688, 102208, 10)
	a = m.M
	if al == 0 {
		goto d
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	Fn10157(m, b+912, b+672, 97528, 2936616)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	an = Fn10129(m, b+656, 106168, 14)
	a = m.M
	if an == 0 {
		goto d
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	Fn10157(m, b+912, b+640, 97528, 2936688)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	ap = Fn10129(m, b+624, 101912, 16)
	a = m.M
	if ap == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto z
	}
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	Fn10004(m, l0, b+608, b+592)
	a = m.M
	goto c
w:
	if y == 0 {
		goto d
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aY
	aj = Fn10003(m, b+720)
	a = m.M
	if aj == 0 {
		goto d
	}
	goto o
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)+936))
	aw = base.B2i32(k != 72)
	d = float64(0)
A:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = d
	if k != 72 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	cB = *(*float64)(unsafe.Add(a, uint32(b)+928))
	ax = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(cB))))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(ax)
C:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if bm != 1 {
		goto q
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if bn != 1 {
		goto q
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.F64_lt(cC, cD) == 0 {
		goto e
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = d
	if k != 72 {
		goto E
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto r
	}
	e = base.I32_trunc_sat_f64_u(d)
F:
	if 2147483646 < uint32(e) {
		goto s
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto s
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+928))
	r = base.I32_trunc_sat_f64_u(cE)
	l = i + r
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aB) <= uint32(e) {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aC) <= uint32(e) {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = *(*int64)(unsafe.Add(a, uint32(i+aD+e<<3)))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
h:
	I = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bK
	if base.I32_wrap_i64(I) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(r)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	bL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bL
	Fn9424(m, b+832, b+336, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bN
H:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bP
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+888))
	t = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if t != 72 {
		goto I
	}
	if K != 1 {
		goto j
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_gt(j, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto t
	}
	f = base.I32_trunc_sat_f64_u(j)
J:
	if 2147483646 < uint32(f) {
		goto u
	}
	if base.F64_ne(j, base.F64_convert_i32_u(f)) != 0 {
		goto u
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l5)))
	v = base.I32_trunc_sat_f64_u(cF)
	n = i + v
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aI) <= uint32(f) {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aJ) <= uint32(f) {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int64)(unsafe.Add(a, uint32(i+aK+f<<3)))
	if h == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(h) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h
l:
	N = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b8
	if base.I32_wrap_i64(N) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(v)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	Fn9424(m, b+832, b+224, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cb
L:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cd
m:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cf
	Fn8719(m, b+832, b+208)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_eq(cG, float64(0)) != 0 {
		goto M
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	Fn9889(m, b+784, b+96, b+80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(P+-1) {
		goto N
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto v
	}
b:
	d = base.F64_add(d, float64(1))
	goto A
x:
	if G == 0 {
		goto e
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
	av = Fn10003(m, b+496)
	a = m.M
	if av == 0 {
		goto e
	}
	goto p
O:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aV == 0 {
		goto P
	}
	U = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	V = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cx
	Fn10004(m, l0, b+128, b+112)
	a = m.M
	goto c
B:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bl
	Fn9872(m, b+912, b+480)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto C
q:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = br
	az = Fn10149(m, b+464, b+448)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != -1 {
		goto e
	}
	goto D
g:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = H
	goto h
E:
	if k&-129 != 67 {
		goto Q
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bB
	Fn9060(m, b+832, b+400, b+384)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bD
	goto i
r:
	if base.F64_gt(d, float64(0)) != 0 {
		goto R
	}
	q = 0
S:
	e = q
	goto F
R:
	q = -1
	goto S
s:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bv
	Fn9878(m, b+832, b+368, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bx
	goto i
G:
	if g&4398046511104 != 0 {
		s = b + 832
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
Q:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bH
	Fn9878(m, b+832, b+432, b+416)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bJ
	goto i
k:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = L
	goto l
j:
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b5
	Fn9878(m, b+832, b+288, b+272)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b7
	goto m
I:
	if t&-129 != 67 {
		goto j
	}
	if K != 1 {
		goto j
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bZ
	Fn9060(m, b+832, b+320, b+304)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b1
	goto m
t:
	if base.F64_gt(j, float64(0)) != 0 {
		goto T
	}
	u = 0
U:
	f = u
	goto J
T:
	u = -1
	goto U
u:
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bT
	Fn9878(m, b+832, b+256, b+240)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bV
	goto m
K:
	if h&4398046511104 != 0 {
		w = b + 832
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto l
f:
	goto O
M:
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ae = *(*float64)(unsafe.Add(a, uint32(l4)))
	af = *(*float64)(unsafe.Add(a, uint32(b)+896))
	T = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if T != 1 {
		goto V
	}
	if S != 1 {
		goto b
	}
	if base.F64_eq(af, ae) != 0 {
		goto f
	}
	goto b
v:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aS == 0 {
		goto W
	}
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Q
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto c
N:
	if P == 0 {
		goto b
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	aR = Fn10003(m, b+64)
	a = m.M
	if aR == 0 {
		goto b
	}
	goto v
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
V:
	x = base.I32_wrap_i64(S)
	o = base.I32_wrap_i64(T)
	if o&-129 != 67 {
		goto X
	}
	if x&-129 == 67 {
		goto Y
	}
X:
	if o != x {
		goto b
	}
	if o != 4 {
		goto Z
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	aT = Fn10146(m, b+192, b+176)
	a = m.M
	if aT == 0 {
		goto f
	}
	goto b
Z:
	if base.I32_trunc_sat_f64_u(af) == base.I32_trunc_sat_f64_u(ae) {
		goto f
	}
	goto b
Y:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cv
	aU = Fn10130(m, b+160, b+144)
	a = m.M
	if aU == 0 {
		goto b
	}
	goto f
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn3852(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ak, b, al, am, d, e, an, x, ao, ap, y, aq, ar, as, z, at int32
	var au, av, aw, ax, h, i, A, B, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, C, aK, aL, aM, aN, aO, D, aP, aQ, aR, aS, j int32
	var E, F, aT, aU, f, p, aV, G, H, aW, I, aX, aY, aZ, a0, a1 int32
	var a2, k, l, J, a3, a4, a5, a6, a7 int32
	var c, a8, K, a9, n, ba, L, bb, N, bc, O, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, P, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, q, bL int64
	var bM, Q, R, bN, bO, bP, bQ, r, S, bR, bS, T, bT, bU, bV, bW int64
	var o, bX, bY, U, bZ, b0, b1, b2, b3, b4, s, b5, b6, t, V, b7 int64
	var b8, b9, ca, cb, W, X, Y, cc, g, Z, aa, ab, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, ac, cm, cn, co, cp, cq, cr, cs, ad, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, ae int64
	var cE, cF, cG, cH, cI, u, af, ag, v, cJ, cK, w, ah, ai, cL, aj float64
	var cM, cN, cO, cP float64
	ak = m.G0
	b = ak - 3168
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+1104)) < 131073 {
		goto d
	}
	Fn8678(m, b+1104)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8&4294967167 != 67 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	cE = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	Fn10157(m, b+1072, b+288, 710344, 5839152)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = n
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ba
	if n == 0 {
		goto e
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	x = base.I32_trunc_sat_f64_u(cF)
	if n != 7 {
		goto m
	}
	if x == 0 {
		goto e
	}
m:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(d+ao)))
	y = d + ap
	cG = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cG
	L = int64(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	Fn10157(m, b+992, b+272, 741264, 5839224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	N = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	cH = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	bc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	Fn10157(m, b+944, b+256, 3152, 5839296)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	z = d + as
	cI = *(*float64)(unsafe.Add(a, uint32(z)+24))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(z)+32)))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cI
	bf = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	bl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	Fn9933(m, b+896, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if base.I32_wrap_i64(n) != 72 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+x)+12))
	if au == 0 {
		goto o
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	Fn10157(m, b+880, b+96, 111680, 5839368)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	Fn9870(m, b+3152, b+80, b+64, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 3168
	return
a:
	return
f:
	Fn10017(m, 42, 97192)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = f + l1
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	cM = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cc
	Fn10157(m, b+3152, b+544, 710344, 5840088)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Z
	if g == 0 {
		goto f
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	G = base.I32_trunc_sat_f64_u(cN)
	if g != 7 {
		goto q
	}
	if G == 0 {
		goto f
	}
q:
	aa = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aa
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(H)
	aW = *(*int32)(unsafe.Add(a, uint32(f+H)))
	I = f + aW
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[45]))))
	cO = *(*float64)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cd
	Fn10157(m, b+992, b+528, 741264, 5840160)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cj
	Fn9870(m, b+976, b+512, b+496, b+480)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if base.I32_wrap_i64(g) != 72 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f+G)+12))
	if aZ == 0 {
		goto s
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cl
	Fn10157(m, b+3152, b+400, 111680, 5840232)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cP
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cq
	Fn9870(m, b+960, b+384, b+368, b+352)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
h:
	V = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = V
	ai = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = V
	E = *(*int32)(unsafe.Add(a, uint32(j+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(E)
	F = j + E
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b7
	cL = *(*float64)(unsafe.Add(a, uint32(F)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cL
	aT = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if aT == 0 {
		goto p
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cb
	Fn9166(m, b+3152, b+576, 726400, b+560, 5840016, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = W
	f = j
	aj = ai
	goto g
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 97192)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bK
	Fn10157(m, b+3152, b+768, 726456, 5839440)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	q = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = u
	if 1 < uint64(q+-1) {
		goto w
	}
	af = float64(0)
	if base.F64_gt(u, af)|base.F64_lt(u, af) == 1 {
		goto i
	}
c:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bQ
	Fn10157(m, b+3152, b+704, 125304, 5839584)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if r == 0 {
		goto j
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if r != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(ag) == 0 {
		goto j
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ag
y:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bW
	Fn10157(m, b+3152, b+656, 45304, 5839728)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if o == 0 {
		goto z
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if o != 7 {
		s = o
		w = v
		goto k
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		s = o
		w = v
		goto k
	}
z:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bY
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	C = aJ + l1
	cJ = *(*float64)(unsafe.Add(a, uint32(C)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(l1)
	U = int64(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bZ
	Fn10157(m, b+1024, b+640, 3152, 5839800)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if aL == 0 {
		goto t
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b3
	Fn9166(m, b+3152, b+624, 45304, b+608, 5839872, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	s = b4
	w = cK
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = w
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b6
	Fn10157(m, b+3152, b+592, 726400, 5839944)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if t != 0 {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	j = aO
	goto h
n:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bA
	Fn10157(m, b+848, b+160, 111680, 6312192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	Fn9870(m, b+3152, b+144, b+128, b+112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
o:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	h = Fn10049(m, ax, 72)
	a = m.M
	i = d + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	A = 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + A
	B = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	bu = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	Fn10109(m, h, B, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(h)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	Fn9301(m, b+3152, b+A, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
i:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if aD == 0 {
		goto v
	}
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = R
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	Fn9166(m, b+1088, b+736, 123656, b+720, 5839512, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
w:
	if q == 0 {
		goto c
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bM
	aC = Fn10003(m, b+752)
	a = m.M
	if aC == 0 {
		goto c
	}
	goto i
j:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if aG == 0 {
		goto u
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	bR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bS
	T = 4694448182795436032
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = S
	Fn9166(m, b+1072, b+688, 125304, b+672, 5839656, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bU
	goto y
A:
	ah = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if t != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		j = D
		goto h
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ah
	f = D
	aj = base.F64_convert_i32_u(l1)
	goto g
r:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cx
	Fn10157(m, b+848, b+464, 111680, 6312264)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cD
	Fn9870(m, b+3152, b+448, b+432, b+416)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
s:
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	k = Fn10049(m, a2, 72)
	a = m.M
	l = f + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	cr = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cs
	Fn10109(m, k, J, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(k)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cv
	Fn9301(m, b+960, b+320, b+304)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aG, b, aH, aI, y, e, l, aJ, n, p, aK, z, A, B, aL, aM int32
	var aN, aO, aP, C, q, d, D, aQ, aR, E, aS, r, aT, aU, aV, F int32
	var aW, aX, aY, f, g, aZ, G, H, s, a0, a1, a2, I, a3, a4, a5 int32
	var a6, a7, J, t, a8, a9, ba, K, bb, bc, bd, L, be, bf, bg, bh int32
	var bi, bj, bk, bl int32
	var c, bm, bn, bo, bp, bq, br, N, O, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, P, Q, bC, bD, bE, bF, h, bG, bH, bI, bJ, i, R int64
	var S, bK, bL, bM, bN, bO, T, U, V, bP, W, bQ, bR, u, X, Y int64
	var bS, bT, Z, aa, v, ab, o, j, w, ac, bU, bV, ad, ae, af, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, ag, ah, b8, ai, b9 int64
	var ca, cb, x, aj, ak, k, al, am, cc, cd, ce, cf, an, ao, cg, ch int64
	var ci, cj, ap, aq, ck, ar, cl, cm, cn, co, cp, as, cq, cr, cs, ct int64
	var at, au, av, cu, cv, cw, cx, aw, ax, cy, cz, ay, cA, cB, cC, cD int64
	var cE, cF int64
	var cG, cH, cI, cJ, az, aA, cK, aB, cL, aC, aD, aE, aF float64
	aG = m.G0
	b = aG - 2944
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aH-(b+880)) < 131073 {
		goto n
	}
	Fn8678(m, b+880)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
n:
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
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bn
	y = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bo == 7 {
		goto v
	}
	l = y
w:
	if l == 0 {
		n = y
		goto x
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = aJ
x:
	if n == 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[46])))
	if int32(uint32(p)>>16) != n {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	z = e + aK
	A = p & 65535
	B = A << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bp
	cH = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = cH
y:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = O
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	Fn9876(m, b+2928, b+560, b+544, b+528, b+512)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	Fn10157(m, b+864, b+496, 268120, 6090000)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bB
	Fn10157(m, b+848, b+480, 143416, 6090072)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = P
	cI = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+856)))
	if Q == 72 {
		goto z
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bD
	Fn9115(m, b+832, b+464)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bF
	Fn10116(m, b+448)
	a = m.M
z:
	C = base.I32_trunc_sat_f64_u(cI)
	q = e + C
	d = 0
b:
	if Q != 72 {
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if D <= d {
		goto c
	}
	if uint32(D) <= uint32(d) {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aQ) <= uint32(d) {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+aR+d<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = h
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bP
	if base.I32_wrap_i64(V) != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(C)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bQ
	Fn9424(m, b+800, b+384, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
C:
	f = d + 1
f:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bR
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = u
	X = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = X
	aB = *(*float64)(unsafe.Add(a, uint32(b)+816))
	g = base.I32_wrap_i64(X)
	if uint32(g+-80) < 12 {
		w = u
		goto p
	}
	Y = 0
	if g == 72 {
		o = Y
		goto q
	}
	if g == 195 {
		o = Y
		goto q
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bT
	Fn9115(m, b+2928, b+368)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	Fn10116(m, b+352)
	a = m.M
	cL = *(*float64)(unsafe.Add(a, uint32(b)+800))
	G = base.I32_trunc_sat_f64_u(cL)
	v = *(*int64)(unsafe.Add(a, uint32(b)+808))
	ab = v & 4294967295
	if ab != 0 {
		goto r
	}
	if G != 0 {
		goto r
	}
	o = v
q:
	if g != 72 {
		w = o
		goto p
	}
	H = base.I32_trunc_sat_f64_u(aB)
	s = e + H
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a0 == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if a1 == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+a2)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = j
h:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ah
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b8
	if base.I32_wrap_i64(ah) != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(H)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b9
	Fn9424(m, b+736, b+336, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
E:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cb
	x = o
s:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	if g != 72 {
		goto F
	}
	J = base.I32_trunc_sat_f64_u(aB)
	t = e + J
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(a8) < 2 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(a9) <= 1 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+ba)+8))
	if k == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(k) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = k
j:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aq
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ck
	if base.I32_wrap_i64(aq) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(J)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	cl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cl
	Fn9424(m, b+720, b+160, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
H:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cn
t:
	co = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cp
	L = 0
	as = x
I:
	if as != 0 {
		goto J
	}
	if L == 0 {
		goto K
	}
J:
	Fn10117(m)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	Fn9116(m, b+2928, b+144)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
K:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ct
	Fn10157(m, b+2928, b+128, 183536, 6090144)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn5822(m, b+2928, b+112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(av+-1) {
		goto L
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		d = f
		goto b
	}
u:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cx
	Fn10157(m, b+2928, b+80, 183536, 6090288)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cz
	Fn5826(m, b+2928, b, b+64, b+48)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(ay+-1) {
		goto M
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		d = f
		goto b
	}
k:
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cF
	Fn9887(m, b+2928, b+16, b)
	a = m.M
	bl = m.ExcPending
	if bl == 0 {
		d = f
		goto b
	}
a:
	return
v:
	l = base.I32_trunc_sat_f64_u(cG)
	goto w
o:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = br
	Fn9162(m, b+2928, b+576, 872224, 6089928)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto y
d:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = U
	goto e
c:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if bM != 0 {
		goto N
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(cK) == 0 {
		goto O
	}
N:
	Fn10117(m)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bO
	Fn9116(m, b+2928, b+400)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
O:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2944
	return
A:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bH
	Fn9207(m, b+2928, b+432)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bJ
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	r = e + base.I32_trunc_sat_f64_u(cJ)
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aT) < 3 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aU) <= 2 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aV)+16))
	if i == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(i) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
m:
	S = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(S+-1) {
		goto Q
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) != 1 {
		f = d
		goto f
	}
	goto c
B:
	if h&4398046511104 != 0 {
		E = b + 2928
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
l:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = R
	goto m
P:
	if i&4398046511104 != 0 {
		F = b + 688
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto m
Q:
	if S == 0 {
		f = d
		goto f
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bL
	aW = Fn10003(m, b+416)
	a = m.M
	if aW == 0 {
		f = d
		goto f
	}
	goto c
g:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ag
	goto h
r:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b1
	Fn9207(m, b+768, b+320)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	Fn9207(m, b+2928, b+304)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b7
	L = base.B2i32(ab == 0) | base.B2i32(G != 0)
	as = v
	goto I
p:
	if g&-129 != 67 {
		goto R
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ac
	bU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bV
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	Fn9060(m, b+752, b+256, b+240)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	x = w
	goto s
D:
	if j&4398046511104 != 0 {
		I = b + 2928
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
R:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	bW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	Fn9878(m, b+2928, b+288, b+272)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bZ
	x = w
	goto s
i:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ap
	goto j
F:
	if g&-129 != 67 {
		goto S
	}
	al = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = al
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = am
	cc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	Fn9060(m, b+2928, b+192, b+176)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cf
	goto t
G:
	if k&4398046511104 != 0 {
		K = b + 2928
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto j
S:
	an = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ao
	cg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	Fn9878(m, b+2928, b+224, b+208)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cj
	goto t
L:
	if av == 0 {
		goto u
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	bh = Fn10003(m, b+96)
	a = m.M
	if bh != 0 {
		d = f
		goto b
	}
	goto u
M:
	if ay == 0 {
		goto k
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	bk = Fn10003(m, b+32)
	a = m.M
	if bk != 0 {
		d = f
		goto b
	}
	goto k
	goto k
}
func Fn7435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, b, aj, ak, al, am, an, ao, ap, aq, ar, as, q, o, at, au int32
	var e, d, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, r, f, aO, s, aP, aQ, aR, t, g, aS, u int32
	var aT, aU, aV, l, n, v, w, aW, aX, x, h, aY, y, aZ, a0, a1 int32
	var c, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, z, A, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, j, bw, bx, B, C, D, E, p, by, bz, bA, F, G, bB, bC int64
	var bD, bE, bF, H, bG, bH, bI, bJ, bK, I, J, bL, bM, K, bN, bO int64
	var L, bP, bQ, bR, bS, bT, N, O, bU, bV, bW, bX, P, Q, bY, bZ int64
	var R, S, T, U, V, b0, W, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, X, cf, cg, ch, ci, cj, Y, ck, cl, cm, cn int64
	var co, cp, cq, Z, cr, cs, ct, cu, cv, cw, cx, cy, cz, aa int64
	var ab, ac, i, k, ad, ae, cA, cB, af, ag, cC, ah, cD, cE, cF, cG float64
	var cH, cI, cJ float64
	ai = m.G0
	b = ai - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+1056)) < 131073 {
		goto f
	}
	Fn8678(m, b+1056)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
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
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a3
	Fn10157(m, b+1040, b+800, 455032, 5389656)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a5
	Fn10157(m, b+1024, b+784, 704848, 5389728)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a7
	an = Fn10129(m, b+768, 276960, 3)
	a = m.M
	if an == 0 {
		goto c
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a9
	Fn10157(m, b+1008, b+752, 268120, 5389800)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bb
	Fn10157(m, b+992, b+736, 433024, 5389872)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bf
	Fn9881(m, b+976, b+720, b+704)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bh
	Fn10157(m, b+960, b+688, 268120, 5389944)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bj
	Fn10157(m, b+944, b+672, 317016, 5390016)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+976))
	z = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+944))
	A = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if A != 1 {
		goto h
	}
	if z != 1 {
		goto b
	}
	if base.F64_eq(ab, ac) != 0 {
		goto c
	}
b:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 3104
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = i
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bv
	Fn7436(m, b+896, av, b+592, b+576)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+904))
	k = *(*float64)(unsafe.Add(a, uint32(b)+896))
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bx
	Fn10157(m, b+896, b+560, 455032, 5400384)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	Fn10157(m, b+896, b+544, 594824, 5400456)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	Fn10157(m, b+896, b+528, 705640, 5400528)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = p
	by = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = by
	if 1 < uint64(p+-1) {
		goto i
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto g
	}
d:
	if base.I32_wrap_i64(j) != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		goto b
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = i
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bG
	Fn10157(m, b+896, b+448, 705696, 5402400)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bK
	Fn10157(m, b+896, b+432, 214592, 5402472)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = J
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	Fn9886(m, b+880, b+416, b+400)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(K+-1) {
		goto k
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) != 1 {
		goto e
	}
	goto b
h:
	q = base.I32_wrap_i64(z)
	o = base.I32_wrap_i64(A)
	if o&-129 != 67 {
		goto l
	}
	if q&-129 == 67 {
		goto m
	}
l:
	if o != q {
		goto b
	}
	if o != 4 {
		goto n
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bn
	at = Fn10146(m, b+656, b+640)
	a = m.M
	if at == 0 {
		goto c
	}
	goto b
m:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	au = Fn10130(m, b+624, b+608)
	a = m.M
	if au == 0 {
		goto b
	}
	goto c
n:
	if base.I32_trunc_sat_f64_u(ab) == base.I32_trunc_sat_f64_u(ac) {
		goto c
	}
	goto b
g:
	F = 37
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = i
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = G
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	Fn7437(m, b+896, aB, b+496, b+480, b+464)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
i:
	if p == 0 {
		goto d
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	aA = Fn10003(m, b+512)
	a = m.M
	if aA == 0 {
		goto d
	}
	goto g
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = i
	L = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bP
	Fn10157(m, b+896, b+368, 705696, 5402544)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	Fn10157(m, b+896, b+352, 214592, 5402616)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = O
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	Fn9887(m, b+896, b+336, b+320)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bX
	Fn10157(m, b+896, b+304, 211104, 5402688)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bZ
	Fn9881(m, b+896, b+288, b+272)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = i
	R = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = R
	ah = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ah
	if R != 72 {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ah))+12))
	if aM == 0 {
		goto p
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	Fn10157(m, b+896, b+160, 111680, 5402760)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = U
	cD = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = 3
	Fn9120(m, b+928, r)
	a = m.M
	cE = *(*float64)(unsafe.Add(a, uint32(b)+928))
	f = e + base.I32_trunc_sat_f64_u(cE)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(b0)
	aO = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4691297807103950848
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cD
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = k
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	if s != 0 {
		goto q
	}
	aP = Fn10115(m, 706216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aP)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	Fn9394(m, b+896, b+144, 2465952, b+128)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
r:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	Fn9870(m, b+896, b+112, b+96, b+80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
k:
	if K == 0 {
		goto e
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bO
	aG = Fn10003(m, b+384)
	a = m.M
	if aG != 0 {
		goto b
	}
	goto e
o:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = co
	Fn10157(m, b+896, b+256, 111680, 6288432)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cp
	cH = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cH
	cI = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = 3
	Fn9120(m, b+912, x)
	a = m.M
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+912))
	h = e + base.I32_trunc_sat_f64_u(cJ)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cq)
	aY = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4691297807103950848
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = cI
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = k
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	if y != 0 {
		goto s
	}
	aZ = Fn10115(m, 906096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aZ)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	cr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ct
	Fn9394(m, b+896, b+240, 5402832, b+224)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
t:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cz
	Fn9870(m, b+896, b+208, b+192, b+176)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = k
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cb
	t = 3
	Fn9120(m, b+896, t)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cd
	cF = *(*float64)(unsafe.Add(a, uint32(b)+944))
	g = e + base.I32_trunc_sat_f64_u(cF)
	aS = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4691297807103950848
	cG = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cG
	ce = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ce)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = k
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	if u != 0 {
		goto u
	}
	aT = Fn10115(m, 706256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aT)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	cf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ch
	Fn9394(m, b+896, b+64, 2466024, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
v:
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	l = Fn10049(m, aV, 72)
	a = m.M
	n = e + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	v = 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + v
	w = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	ci = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	Fn10109(m, l, w, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = cm
	Fn9301(m, b+896, b+v, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
q:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(s)
	goto r
u:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(u)
	goto v
s:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(y)
	goto t
}
func Fn7482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var aj, b, o, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, p, j, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, q int32
	var aK, aL, aM, aN, r, k, aO, aP, aQ, aR, aS, aT, aU, aV, s, t int32
	var l, f, aW, aX, aY, aZ, d, u, a0, g, a1, v, w, n, h, a2 int32
	var a3, a4, a5, e, x, a6, i, y, a7 int32
	var c, z, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, A, bq, br, B, bs, bt, C, bu, bv, bw, bx, D int64
	var by, bz, E, bA, bB, bC, bD, bE, bF, F, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, G, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, H, I, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, J, ci, cj, ck, cl, cm, cn, co, cp, K, cq, cr, L int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, N, cE, cF, O int64
	var cG, cH, cI, cJ, P, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, Q, c4, c5, c6, c7, c8 int64
	var c9, R, S, T, U, V, W, X, Y, Z, da, db, aa, ab, dc, ac float64
	var ad, ae, af, ag, ah, ai float64
	_ = aB
	aj = m.G0
	b = aj - 5104
	m.G0 = b
	o = 33030144
	if uint32(o) <= uint32(b+1008) {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+1008)) < 131073 {
		goto i
	}
	Fn8678(m, b+1008)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
i:
	c = 0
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
	if uint32(o) <= uint32(b+3056) {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+3056)) < 131073 {
		goto j
	}
	Fn8678(m, b+3056)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if z == 0 {
		goto k
	}
	if z != 7 {
		goto y
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(c9) == 0 {
		goto k
	}
y:
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a9
	Fn10157(m, b+992, b+800, 439744, 3765192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bb
	Fn10157(m, b+976, b+784, 439760, 3765264)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bd
	Fn10157(m, b+944, b+768, 439776, 3765336)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bh
	Fn10157(m, b+928, b+752, 439800, 3765408)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bl
	Fn7483(m, b+912, b+736, b+720)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bp
	Fn7484(m, b+896, l1, b+704, b+688)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(A+-1) {
		goto z
	}
	R = *(*float64)(unsafe.Add(a, uint32(l6)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto f
	}
A:
	aB = base.B2i32(33030144 <= uint32(b+3056))
	if 33030144 <= uint32(b+3056) {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+3056)) < 131073 {
		goto l
	}
	Fn8678(m, b+3056)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
l:
	if 33030144 <= uint32(b+3056) {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aE-(b+3056)) < 131073 {
		goto m
	}
	Fn8678(m, b+3056)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
m:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bO
	Fn7479(m, b+880, b, b+656, b+640)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if 1 < uint64(G+-1) {
		goto B
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l9)))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(l1)
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	q = aJ + l1
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(q)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bX
	da = *(*float64)(unsafe.Add(a, uint32(q)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = da
C:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if aK != 72 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	db = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+base.I32_trunc_sat_f64_u(db))))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aM)
E:
	aa = *(*float64)(unsafe.Add(a, uint32(b)+880))
	H = *(*int64)(unsafe.Add(a, uint32(b)+984))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+976))
	I = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if I != 1 {
		goto F
	}
	if H != 1 {
		goto b
	}
	if base.F64_eq(aa, ab) != 0 {
		goto e
	}
b:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto G
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto p
	}
d:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cJ
	P = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if 1 < uint64(P+-1) {
		goto H
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l9)))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto q
	}
r:
	a1 = 4
	v = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[3]))))
	n = v * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if uint32(a2) <= uint32(h) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = h + w
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	a4 = 72
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(h)>>4)))) = uint8(a4)
	e = h
J:
	x = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	i = a6 + e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	cW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cX
	Fn10109(m, e, 0, b+224)
	a = m.M
	cY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cZ
	Fn10109(m, e, 1, b+208)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c1
	Fn10109(m, e, 2, b+192)
	a = m.M
	c2 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c3
	Fn10109(m, e, 3, b+176)
	a = m.M
	y = e
K:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(y)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Q
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c8
	Fn7486(m, l0, b+160, b+144, b+128)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
g:
	m.G0 = b + 5104
	return
a:
	return
c:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bD
	p = 0
	j = Fn10106(m, p, 2)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	Fn10109(m, j, p, b+48)
	a = m.M
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(j+az))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(j)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	bG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	Fn7486(m, l0, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
s:
	D = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(D+-1) {
		goto L
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+832))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto c
	}
M:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto g
h:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	Fn7485(m, b+832, b+96, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto s
k:
	Fn10017(m, 42, 96968)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(B+-1) {
		goto N
	}
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto t
	}
	goto c
z:
	if A == 0 {
		goto f
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = br
	au = Fn10003(m, b+672)
	a = m.M
	if au != 0 {
		goto A
	}
	goto f
t:
	V = *(*float64)(unsafe.Add(a, uint32(b)+896))
	C = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if C != 1 {
		goto O
	}
	if base.F64_eq(V, float64(0)) != 0 {
		goto u
	}
	goto h
N:
	if B == 0 {
		goto c
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	av = Fn10003(m, b+112)
	a = m.M
	if av == 0 {
		goto c
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4607182418800017408
	goto s
O:
	if base.I32_wrap_i64(C) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(V) != 0 {
		goto h
	}
	goto u
L:
	if D == 0 {
		goto c
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	ay = Fn10003(m, b+64)
	a = m.M
	if ay == 0 {
		goto c
	}
	goto M
n:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bU
	Fn7479(m, b+3056, b, b+608, b+592)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bW
	goto C
B:
	if G == 0 {
		goto o
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bQ
	aH = Fn10003(m, b+624)
	a = m.M
	if aH == 0 {
		goto o
	}
	goto n
D:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b3
	Fn9872(m, b+3056, b+576)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b5
	goto E
e:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ch
	J = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	if J == 0 {
		goto v
	}
	if J != 7 {
		goto P
	}
	dc = *(*float64)(unsafe.Add(a, uint32(l10)))
	if base.I32_trunc_sat_f64_u(dc) == 0 {
		goto v
	}
P:
	ci = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cj
Q:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cp
	Fn9873(m, b+3056, b+496, b+480, b+464)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
F:
	r = base.I32_wrap_i64(H)
	k = base.I32_wrap_i64(I)
	if k&-129 != 67 {
		goto R
	}
	if r&-129 == 67 {
		goto S
	}
R:
	if k != r {
		goto b
	}
	if k != 4 {
		goto T
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b9
	aO = Fn10146(m, b+560, b+544)
	a = m.M
	if aO == 0 {
		goto e
	}
	goto b
S:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cd
	aP = Fn10130(m, b+528, b+512)
	a = m.M
	if aP == 0 {
		goto b
	}
	goto e
T:
	if base.I32_trunc_sat_f64_u(aa) == base.I32_trunc_sat_f64_u(ab) {
		goto e
	}
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 0
	goto Q
p:
	ae = *(*float64)(unsafe.Add(a, uint32(b)+896))
	L = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if L != 1 {
		goto U
	}
	if base.F64_eq(ae, float64(0)) != 0 {
		goto w
	}
x:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cD
	Fn7487(m, b+816, l1, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
V:
	N = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(N+-1) {
		goto W
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) != 1 {
		goto d
	}
X:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto g
G:
	if K == 0 {
		goto d
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cr
	aR = Fn10003(m, b+448)
	a = m.M
	if aR == 0 {
		goto d
	}
	goto p
w:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = 0
	goto V
U:
	if base.I32_wrap_i64(L) != 1 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(ae) != 0 {
		goto x
	}
	goto w
W:
	if N == 0 {
		goto d
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cF
	aT = Fn10003(m, b+336)
	a = m.M
	if aT == 0 {
		goto d
	}
	goto X
q:
	aV = 5
	s = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[3]))))
	l = s * 12
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	if uint32(aW) <= uint32(f) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))) = f + t
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = 72
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(f)>>4)))) = uint8(aY)
	d = f
Z:
	u = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	g = a0 + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	cM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cN
	Fn10109(m, d, 0, b+304)
	a = m.M
	cO = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cP
	Fn10109(m, d, 1, b+288)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cR
	Fn10109(m, d, 2, b+272)
	a = m.M
	cS = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cT
	Fn10109(m, d, 3, b+256)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cV
	Fn10109(m, d, 4, b+240)
	a = m.M
	y = d
	goto K
H:
	if P == 0 {
		goto r
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cL
	aU = Fn10003(m, b+320)
	a = m.M
	if aU == 0 {
		goto r
	}
	goto q
Y:
	aZ = Fn10019(m, t, 72)
	a = m.M
	d = aZ
	goto Z
I:
	a5 = Fn10019(m, w, 72)
	a = m.M
	e = a5
	goto J
}
func Fn7959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aI, b, aJ, aK, aL, aM, aN, aO, H, e, f, aP, g, u, aQ, I int32
	var J, K, aR, aS, aT, aU, L, c, h, aV, i, v, aW, N, O, P int32
	var aX, aY, aZ, Q, j, a0, k, w, a1, R, S, T, a2, a3, U, l int32
	var a4, n, x, a5, V, W, X, a6, a7, a8, a9, ba, bb, Y, o, bc int32
	var p, y, bd, Z, aa, ab, be, bf, ac, bg, bh, bi, bj, ad, q, bk int32
	var r, z, bl, ae, af, ag, bm, bn, ah, s, bo, t, A, bp, ai, aj int32
	var ak, bq, br, bs, bt, bu int32
	var d, bv, bw, B, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, C, bH int64
	var bI, bJ, bK, bL, bM, al, am, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, an, ao, bZ, b0, ap, aq, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, D, E, ar, as, cd, ce, cf, cg, ch, ci, at int64
	var au, cj, ck, cl, cm, cn, co, cp, cq, av, aw, cr, cs, ct, cu, cv int64
	var cw, ax, ay, az, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, aA, aB, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, F, G, aC, aD, cY, cZ, c0, c1 int64
	var aE, aF, aG, aH, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd float64
	var de, df, dg float64
	aI = m.G0
	b = aI - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aJ-(b+848)) < 131073 {
		goto d
	}
	Fn8678(m, b+848)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	d = 0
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
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bw
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = B
	bx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bx
	if 1 < uint64(B+-1) {
		goto p
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l5)))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		goto b
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if aM == 0 {
		goto q
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bD
	Fn9166(m, b+800, b+640, 176320, b+624, 3544728, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bG
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = C
	if 1 < uint64(C+-1) {
		goto r
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l4)))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) != 1 {
		goto c
	}
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if aT == 0 {
		goto s
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bS
	Fn9166(m, b+720, b+544, 111736, b+528, 3544872, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bU
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	c4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bV == 7 {
		goto t
	}
	h = L
u:
	if h == 0 {
		i = L
		goto v
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aV
v:
	if i == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[52])))
	if int32(uint32(v)>>16) != i {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	N = c + aW
	O = v & 65535
	P = O << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bW
	c5 = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c5
w:
	an = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = an
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b0
	Fn10157(m, b+784, b+496, 111736, 3545016)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ap
	aq = 4661225614328463360
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aq
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b3
	Fn9876(m, b+720, b+480, b+464, b+448, b+432)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b8
	Q = 0
	c6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 7 {
		goto x
	}
	j = Q
y:
	if j == 0 {
		k = Q
		goto z
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a0
z:
	if k == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[53])))
	if int32(uint32(w)>>16) != k {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	R = c + a1
	S = w & 65535
	T = S << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ca
	c7 = *(*float64)(unsafe.Add(a, uint32(R+T+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c7
A:
	D = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	ar = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ar
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	Fn9870(m, b+720, b+400, b+384, b+368)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	U = 0
	c8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto B
	}
	l = U
C:
	if l == 0 {
		n = U
		goto D
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a4
D:
	if n == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[54])))
	if int32(uint32(x)>>16) != n {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	V = c + a5
	W = x & 65535
	X = W << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cg
	c9 = *(*float64)(unsafe.Add(a, uint32(V+X+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c9
E:
	at = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ck
	Fn9881(m, b+768, b+336, b+320)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cm
	Fn10157(m, b+832, b+304, 148536, 3545232)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = co
	a9 = Fn10129(m, b+288, 97528, 4)
	a = m.M
	if a9 == 0 {
		goto j
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cq
	Fn10157(m, b+720, b+272, 97528, 3545304)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	bb = Fn10129(m, b+256, 108744, 25)
	a = m.M
	if bb != 0 {
		goto j
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cs
	Y = 0
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ct == 7 {
		goto F
	}
	o = Y
G:
	if o == 0 {
		p = Y
		goto H
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bc
H:
	if p == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[55])))
	if int32(uint32(y)>>16) != p {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Z = c + bd
	aa = y & 65535
	ab = aa << 3
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cu
	db = *(*float64)(unsafe.Add(a, uint32(Z+ab+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = db
I:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ax
	bf = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	ac = c + bf
	dc = *(*float64)(unsafe.Add(a, uint32(ac)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dc
	az = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = az
	cx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cx
	Fn10157(m, b+736, b+224, 301760, 3545448)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cA
	Fn9876(m, b+720, b+208, b+192, b+176, b+160)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
j:
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi == 0 {
		goto J
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cJ
	Fn9166(m, b+720, b+144, 176264, b+128, 3545520, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cL
	ad = 0
	dd = *(*float64)(unsafe.Add(a, uint32(l2)))
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cM == 7 {
		goto K
	}
	q = ad
L:
	if q == 0 {
		r = ad
		goto M
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bk
M:
	if r == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[56])))
	if int32(uint32(z)>>16) != r {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ae = c + bl
	af = z & 65535
	ag = af << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cN
	de = *(*float64)(unsafe.Add(a, uint32(ae+ag+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = de
N:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cR
	Fn9881(m, b+720, b+96, b+80)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cT
	ah = 0
	df = *(*float64)(unsafe.Add(a, uint32(l2)))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cU == 7 {
		goto O
	}
	s = ah
P:
	if s == 0 {
		t = ah
		goto Q
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bo
Q:
	if t == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[57])))
	if int32(uint32(A)>>16) != t {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ai = c + bp
	aj = A & 65535
	ak = aj << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cV
	dg = *(*float64)(unsafe.Add(a, uint32(ai+ak+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dg
n:
	F = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = G
	aC = 4681627602337660928
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c1
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	br = m.ExcPending
	if br == 0 {
		m.G0 = b + 2896
		return
	}
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = 0
	goto e
p:
	if B == 0 {
		goto b
	}
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bz
	aL = Fn10003(m, b+656)
	a = m.M
	if aL != 0 {
		goto e
	}
	goto b
J:
	Fn10017(m, 42, 96824)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bJ == 7 {
		goto R
	}
	f = H
S:
	if f == 0 {
		g = H
		goto T
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = aP
T:
	if g == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[58])))
	if int32(uint32(u)>>16) != g {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	I = e + aQ
	J = u & 65535
	K = J << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bK
	c3 = *(*float64)(unsafe.Add(a, uint32(I+K+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c3
U:
	al = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = al
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bO
	Fn9881(m, b+816, b+576, b+560)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto f
r:
	if C == 0 {
		goto c
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	aO = Fn10003(m, b+608)
	a = m.M
	if aO != 0 {
		goto f
	}
	goto c
R:
	f = base.I32_trunc_sat_f64_u(c2)
	goto S
o:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bM
	Fn9162(m, b+720, b+592, 269720, 3544800)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto U
t:
	h = base.I32_trunc_sat_f64_u(c4)
	goto u
g:
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bY
	Fn9162(m, b+720, b+512, 270080, 3544944)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto w
x:
	j = base.I32_trunc_sat_f64_u(c6)
	goto y
h:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cc
	Fn9162(m, b+720, b+416, 268080, 3545088)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto A
B:
	l = base.I32_trunc_sat_f64_u(c8)
	goto C
i:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ci
	Fn9162(m, b+720, b+352, 308144, 3545160)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto E
F:
	o = base.I32_trunc_sat_f64_u(da)
	goto G
k:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cw
	Fn9162(m, b+720, b+240, 245448, 3545376)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto I
K:
	q = base.I32_trunc_sat_f64_u(dd)
	goto L
l:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	Fn9162(m, b+720, b+112, 268064, 3545592)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto N
O:
	s = base.I32_trunc_sat_f64_u(df)
	goto P
m:
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	Fn9162(m, b+720, b+64, 245008, 3545664)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn9066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, cw, cx, aw, ax, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, ay, cL, az, aA, aB, cM, cN, cO, cP, j, aC, aD, aE, cQ int64
	var cR, X, cS, aF, aG, cT, cU, cV, cW, aH, cX, cY, aI, Y, aJ, k int64
	var aK, cZ, c0, aL, c1, c2, aM, c3, c4, Z, c5, aN, aO, c6, c7, c8 int64
	var c9, aP, da, db, aQ, aa, dc, dd, aR, l, aS, aT, aU, aV, aW, de int64
	var df, dg, dh, di, dj, ab, dk, aX, aY, dl, dm, dn, do, aZ, dp, dq int64
	var a0, ac, dr, ds, dt, du, dv, dw, dx, dy, a1, dz, dA, a2, dB, dC int64
	var dD, ad, a3, a4, dE, dF, dG, dH, dI, dJ int64
	var dK, b, dL, dM, E, a5, dN, dO, ae, dP, dQ, o, a6, af, h, a7 int32
	var a8, a9, d, ag, F, ah, ba, bb, p, q, c, dR, bc, ai, dS, dT int32
	var dU, dV, bd, be, bf, bg, bh, dW, bi, G, dX, H, I, bj, r, bk int32
	var bl, s, bm, aj, dY, bn, ak, t, bo, bp, bq, dZ, d0, d1, br, d2 int32
	var d3, d4, bs, e, bt, bu, al, d5, d6, d7, d8, bv, bw, bx, by, d9 int32
	var bz, J, ea, K, L, bA, u, bB, bC, v, bD, am, eb, bE, an, w int32
	var bF, bG, bH, ec, ed, ee, bI, ef, eg, eh, bJ, ao, bK, x, bL, bM int32
	var ei, bN, N, ej, O, P, bO, y, bP, bQ, z, bR, ap, ek, bS, aq int32
	var A, bT, bU, bV, f, bW, bX, ar, el, em, en, eo, bY, bZ, ep, b0 int32
	var Q, eq, R, S, b1, B, b2, b3, C, b4, as, er, b5, at, D, b6 int32
	var b7, b8, es, et, eu, b9, ev, ca, ew, ex, ey, ez, eA, eB, eC, au int32
	var eD, eE, eF, cb, cc, cd, ce, cf, cg, eG, eH int32
	var eI, eJ, eK, eL, T, ch, ci, cj, eM, eN, eO, U, ck, cl, cm, eP float64
	var eQ, V, eR, W, cn, co, cp, cq, cr, cs, ct, eS, eT, i, cu, av float64
	var cv, n float64
	g = 0
	dK = m.G0
	b = dK - 800
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dL != 4 {
		goto O
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cx
g:
	m.G0 = b + 800
	return
P:
	Fn10017(m, 44, 50680)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aw
	ax = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ax
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aw
	Fn9293(m, b+768, b+560, b+544)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	E = base.I32_wrap_i64(cA)
	if E != 4 {
		goto Q
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cC
	goto g
a:
	return
Q:
	if E&-129 != 67 {
		goto R
	}
	a5 = E & 255
	if a5 == 195 {
		goto S
	}
	if a5 != 67 {
		goto T
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cE
	Fn9619(m, b+752, b+480)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
U:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ay
	cL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cL
	c = base.I32_wrap_i64(ay)
	if 80 < c {
		goto V
	}
	if c == 67 {
		goto x
	}
	if c != 72 {
		goto y
	}
	dR = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ai = bc + base.I32_trunc_sat_f64_u(eJ)
	dS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dS == dR {
		goto W
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if dT != 0 {
		goto X
	}
W:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = az
c:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aD
h:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aH
	cX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cY
	aI = 4663697316467703808
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	ci = *(*float64)(unsafe.Add(a, uint32(b)+752))
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(b)+760)))
	br = Fn10151(m, b+384, b+368)
	a = m.M
	if br != 2 {
		bs = br
		goto Y
	}
	if base.B2i32(Y != 2)&base.B2i32(Y != 1) != 0 {
		goto z
	}
	if Y == 2 {
		goto Z
	}
	cj = ci
aa:
	if base.F64_ne(cj, float64(0)) != 0 {
		goto z
	}
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[1]))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[59])))
	bs = base.B2i32(d4 == d2)
Y:
	if bs != 0 {
		goto ab
	}
z:
	if 80 < c {
		goto ac
	}
	if c == 67 {
		goto A
	}
	if c != 72 {
		goto B
	}
	e = b + 720
	eM = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	al = bu + base.I32_trunc_sat_f64_u(eM)
	d5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(d5) <= uint32(bt) {
		goto ad
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(bt) < uint32(d6) {
		goto ae
	}
ad:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(e))) = aJ
d:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c0
i:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aP
	da = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = db
	aQ = 4663706112560726016
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	cl = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+744)))
	bI = Fn10151(m, b+272, b+256)
	a = m.M
	if bI != 2 {
		bJ = bI
		goto af
	}
	if base.B2i32(aa != 2)&base.B2i32(aa != 1) != 0 {
		goto b
	}
	if aa == 2 {
		goto ag
	}
	cm = cl
ah:
	if base.F64_ne(cm, float64(0)) != 0 {
		goto b
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[1]))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[60])))
	bJ = base.B2i32(eh == ef)
af:
	if bJ == 0 {
		goto b
	}
ab:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	eP = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bK = base.I32_trunc_sat_f64_u(eP)
	x = ao + bK
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if bL != -1 {
		bV = bL
		goto ai
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dd
	bM = b + 240
	ei = 0
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	eQ = *(*float64)(unsafe.Add(a, uint32(bM)))
	N = bN + base.I32_trunc_sat_f64_u(eQ)
	ej = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	P = *(*int32)(unsafe.Add(a, uint32(bN+(ej-O)+-4)))
	if ei <= P {
		goto aj
	}
	A = -1
j:
	bT = 0
	if bT < A {
		goto ak
	}
	bU = bT
al:
	bV = bU
ai:
	if bV < 3 {
		goto b
	}
	if 80 < c {
		goto am
	}
	if c == 67 {
		goto C
	}
	if c != 72 {
		goto D
	}
	f = b + 784
	bW = 1
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = bX + bK
	el = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(el) <= uint32(bW) {
		goto an
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(bW) < uint32(em) {
		goto ao
	}
an:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(f))) = aR
e:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aT
k:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aZ
	dp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dq
	a0 = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	co = *(*float64)(unsafe.Add(a, uint32(b)+736))
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(b)+744)))
	b9 = Fn10151(m, b+144, b+128)
	a = m.M
	if b9 != 2 {
		ca = b9
		goto ap
	}
	if base.B2i32(ac != 2)&base.B2i32(ac != 1) != 0 {
		goto b
	}
	if ac == 2 {
		goto aq
	}
	cp = co
ar:
	if base.F64_ne(cp, float64(0)) != 0 {
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ao)+3016))
	ca = base.B2i32(ev == 0)
ap:
	if ca == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4611686018427387904
	if c == 67 {
		goto as
	}
	if c != 195 {
		goto at
	}
	ew = *(*int32)(unsafe.Add(a, uint32(x)))
	if ew < 3 {
		goto au
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(x)+6)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	cq = base.F64_convert_i32_u(ex)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cq
	i = cq
E:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
aw:
	n = base.F64_convert_i32_s(cc | 32)
ax:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto F
	}
	cf = base.I32_trunc_sat_f64_s(n)
ay:
	cg = cf + -98
	if 22 < uint32(cg) {
		goto b
	}
	if int32(1)<<(uint(cg)%32)&4202497 != 0 {
		goto P
	}
b:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = dJ
	Fn9085(m, l0, b)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto g
G:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+792))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ad
	if base.I32_wrap_i64(ad) != 4 {
		goto az
	}
	a3 = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a4
	dE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	Fn9070(m, b+784, 7, b+32, b+16)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+784))
	n = eS
	goto ax
R:
	if E != 2 {
		goto aA
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(a1+-1) {
		goto aB
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+768))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) == 1 {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 4658850669212467200
	au = b + 576
aC:
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a2
	dB = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dB
	Fn9085(m, b+752, b+512)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dD
	goto g
S:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cG
	ae = b + 496
	dP = 0
	dQ = m.G0
	o = dQ - 16
	m.G0 = o
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	eI = *(*float64)(unsafe.Add(a, uint32(ae)))
	af = base.I32_trunc_sat_f64_u(eI)
	h = *(*int32)(unsafe.Add(a, uint32(a6+af)))
	if h < 1 {
		p = dP
		q = h
		goto f
	}
	a7 = 2147483647
	if uint32(af) < uint32(a7) {
		goto aD
	}
	a8 = a7
aE:
	a9 = a8 + a6
	d = 0
aF:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(a9+4+d))))
	if uint32(ag+-9) < 5 {
		goto l
	}
	if ag == 32 {
		goto l
	}
	if ag == 160 {
		goto l
	}
	if h <= d {
		p = d
		q = h
		goto f
	}
	F = h
aG:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(a9+3+F))))
	if uint32(ah+-9) < 5 {
		goto J
	}
	if ah == 160 {
		goto J
	}
	if ah != 32 {
		p = d
		q = F
		goto f
	}
J:
	ba = F + -1
	if d < ba {
		F = ba
		goto aG
	}
	p = d
	q = d
f:
	cH = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(o))) = cI
	Fn9529(m, b+784, o, p, q)
	a = m.M
	m.G0 = o + 16
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cK
	goto U
T:
	Fn10017(m, 42, 50536)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	a8 = af
	goto aE
aH:
	p = h
	q = h
	goto f
l:
	bb = d + 1
	if h != bb {
		d = bb
		goto aF
	}
	goto aH
y:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aF
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aG
	cT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aG
	Fn9290(m, b+784, b+416, b+400)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cW
	goto h
aI:
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	eK = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bf = be + base.I32_trunc_sat_f64_u(eK)
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg != -1 {
		bq = bg
		goto aJ
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cR
	bh = b + 464
	dW = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	eL = *(*float64)(unsafe.Add(a, uint32(bh)))
	G = bi + base.I32_trunc_sat_f64_u(eL)
	dX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	I = *(*int32)(unsafe.Add(a, uint32(bi+(dX-H)+-4)))
	if dW <= I {
		goto aK
	}
	t = -1
m:
	bo = 0
	if bo < t {
		goto aL
	}
	bp = bo
aM:
	bq = bp
aJ:
	if bq != 0 {
		goto aN
	}
	X = 0
	ch = float64(0)
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	cS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cS
	goto h
X:
	dV = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	j = *(*int64)(unsafe.Add(a, uint32(bc+dV)))
	if j != 0 {
		goto aP
	}
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aC
	goto c
x:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aB
	cM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	Fn9060(m, b+784, b+448, b+432)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cP
	goto h
V:
	if c == 81 {
		goto aI
	}
	if c != 195 {
		goto y
	}
	goto x
aP:
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = j
		goto c
	}
	if j&4398046511104 != 0 {
		bd = b + 784
		*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto c
aK:
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if -1 < bj {
		ak = bj
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if 83 <= r {
		goto aQ
	}
	s = 1
o:
	bm = -1
	aj = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if bm < aj {
		goto aR
	}
	if I < H {
		ak = bm
		goto n
	}
	T = base.F64_floor(base.F64_div(base.F64_convert_i32_s(I-H), base.F64_convert_i32_u(s)))
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto K
	}
	t = base.I32_trunc_sat_f64_s(T)
	goto m
n:
	t = ak
	goto m
aQ:
	if !(85 <= uint32(r)) {
		s = 2
		goto o
	}
	if !(87 <= uint32(r)) {
		s = 4
		goto o
	}
	if r == 90 {
		goto aS
	}
	bk = 8
aT:
	if r == 89 {
		goto aU
	}
	bl = bk
aV:
	s = bl
	goto o
aS:
	bk = 4
	goto aT
aU:
	bl = 2
	goto aV
aR:
	if I < aj*s+H {
		goto aW
	}
	bn = aj
aX:
	ak = bn
	goto n
K:
	dY = Fn10005(m, T)
	a = m.M
	t = dY
	goto m
aW:
	bn = -1
	goto aX
aL:
	bp = t
	goto aM
aN:
	dZ = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(be+dZ)+4)))
	X = 1
	ch = base.F64_convert_i32_u(d0)
	goto aO
Z:
	cj = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ci))
	goto aa
B:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aN
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aO
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	Fn9290(m, b+784, b+304, b+288)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c9
	goto i
aY:
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	eN = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bw = bv + base.I32_trunc_sat_f64_u(eN)
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx != -1 {
		bH = bx
		goto aZ
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c4
	by = b + 352
	d9 = 0
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	eO = *(*float64)(unsafe.Add(a, uint32(by)))
	J = bz + base.I32_trunc_sat_f64_u(eO)
	ea = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	L = *(*int32)(unsafe.Add(a, uint32(bz+(ea-K)+-4)))
	if d9 <= L {
		goto a0
	}
	w = -1
p:
	bF = 0
	if bF < w {
		goto a1
	}
	bG = bF
a2:
	bH = bG
aZ:
	if bH != 0 {
		goto a3
	}
	Z = 0
	ck = float64(0)
a4:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Z
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c5
	goto i
A:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aL
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c2
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	Fn9060(m, b+736, b+336, b+320)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto i
ac:
	if c == 81 {
		goto aY
	}
	if c != 195 {
		goto B
	}
	goto A
ae:
	d7 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	k = *(*int64)(unsafe.Add(a, uint32(bu+d7+0)))
	if k == 0 {
		aK = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = aK
		*(*int64)(unsafe.Add(a, uint32(e))) = aK
		goto d
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = k
		goto d
	}
	if k&4398046511104 != 0 {
		Fn9998(m, e, k)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
a0:
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if -1 < bA {
		an = bA
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if 83 <= u {
		goto a5
	}
	v = 1
r:
	bD = -1
	am = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bD < am {
		goto a6
	}
	if L < K {
		an = bD
		goto q
	}
	U = base.F64_floor(base.F64_div(base.F64_convert_i32_s(L-K), base.F64_convert_i32_u(v)))
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto L
	}
	w = base.I32_trunc_sat_f64_s(U)
	goto p
q:
	w = an
	goto p
a5:
	if !(85 <= uint32(u)) {
		v = 2
		goto r
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto r
	}
	if u == 90 {
		goto a7
	}
	bB = 8
a8:
	if u == 89 {
		goto a9
	}
	bC = bB
ba:
	v = bC
	goto r
a7:
	bB = 4
	goto a8
a9:
	bC = 2
	goto ba
a6:
	if L < am*v+K {
		goto bb
	}
	bE = am
bc:
	an = bE
	goto q
L:
	eb = Fn10005(m, U)
	a = m.M
	w = eb
	goto p
bb:
	bE = -1
	goto bc
a1:
	bG = w
	goto a2
a3:
	ec = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bv+ec)+4)))
	Z = 1
	ck = base.F64_convert_i32_u(ed)
	goto a4
ag:
	cm = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cl))
	goto ah
aj:
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if -1 < bO {
		aq = bO
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if 83 <= y {
		goto bd
	}
	z = 1
t:
	bR = -1
	ap = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bR < ap {
		goto be
	}
	if P < O {
		aq = bR
		goto s
	}
	V = base.F64_floor(base.F64_div(base.F64_convert_i32_s(P-O), base.F64_convert_i32_u(z)))
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto M
	}
	A = base.I32_trunc_sat_f64_s(V)
	goto j
s:
	A = aq
	goto j
bd:
	if !(85 <= uint32(y)) {
		z = 2
		goto t
	}
	if !(87 <= uint32(y)) {
		z = 4
		goto t
	}
	if y == 90 {
		goto bf
	}
	bP = 8
bg:
	if y == 89 {
		goto bh
	}
	bQ = bP
bi:
	z = bQ
	goto t
bf:
	bP = 4
	goto bg
bh:
	bQ = 2
	goto bi
be:
	if P < ap*z+O {
		goto bj
	}
	bS = ap
bk:
	aq = bS
	goto s
M:
	ek = Fn10005(m, V)
	a = m.M
	A = ek
	goto j
bj:
	bS = -1
	goto bk
ak:
	bU = A
	goto al
D:
	aX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aY
	dl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	Fn9290(m, b+784, b+176, b+160)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = do
	goto k
bl:
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if bY != -1 {
		b8 = bY
		goto bm
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dj
	bZ = b + 224
	ep = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	eR = *(*float64)(unsafe.Add(a, uint32(bZ)))
	Q = b0 + base.I32_trunc_sat_f64_u(eR)
	eq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b0+(eq-R)+-4)))
	if ep <= S {
		goto bn
	}
	D = -1
u:
	b6 = 0
	if b6 < D {
		goto bo
	}
	b7 = b6
bp:
	b8 = b7
bm:
	if 2 <= uint32(b8) {
		goto bq
	}
	ab = 0
	cn = float64(0)
br:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	dk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dk
	goto k
C:
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aW
	de = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	Fn9060(m, b+784, b+208, b+192)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dh
	goto k
am:
	if c == 81 {
		goto bl
	}
	if c != 195 {
		goto D
	}
	goto C
ao:
	en = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	l = *(*int64)(unsafe.Add(a, uint32(bX+en+8)))
	if l == 0 {
		aS = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = aS
		*(*int64)(unsafe.Add(a, uint32(f))) = aS
		goto e
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(f))) = l
		goto e
	}
	if l&4398046511104 != 0 {
		Fn9998(m, f, l)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
bn:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if -1 < b1 {
		at = b1
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if 83 <= B {
		goto bs
	}
	C = 1
w:
	b4 = -1
	as = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if b4 < as {
		goto bt
	}
	if S < R {
		at = b4
		goto v
	}
	W = base.F64_floor(base.F64_div(base.F64_convert_i32_s(S-R), base.F64_convert_i32_u(C)))
	if base.F64_gt(W, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(W, float64(2.147483648e+09)) == 0 {
		goto N
	}
	D = base.I32_trunc_sat_f64_s(W)
	goto u
v:
	D = at
	goto u
bs:
	if !(85 <= uint32(B)) {
		C = 2
		goto w
	}
	if !(87 <= uint32(B)) {
		C = 4
		goto w
	}
	if B == 90 {
		goto bu
	}
	b2 = 8
bv:
	if B == 89 {
		goto bw
	}
	b3 = b2
bx:
	C = b3
	goto w
bu:
	b2 = 4
	goto bv
bw:
	b3 = 2
	goto bx
bt:
	if S < as*C+R {
		goto by
	}
	b5 = as
bz:
	at = b5
	goto v
N:
	er = Fn10005(m, W)
	a = m.M
	D = er
	goto u
by:
	b5 = -1
	goto bz
bo:
	b7 = D
	goto bp
bq:
	es = *(*int32)(unsafe.Add(a, uint32(x)+4))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ao+es)+5)))
	ab = 1
	cn = base.F64_convert_i32_u(et)
	goto br
aq:
	cp = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(co))
	goto ar
at:
	Fn10017(m, 42, 50608)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dy
	Fn8876(m, b+784, b+80, b+64)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto G
as:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = du
	Fn8877(m, b+784, b+112, b+96)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto G
aA:
	Fn10017(m, 42, 50728)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 4677203717303304192
	au = b + 592
	goto aC
aB:
	if a1 == 0 {
		goto I
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dA
	eB = Fn10003(m, b+528)
	a = m.M
	if eB == 0 {
		goto I
	}
	goto H
az:
	if ad == 1 {
		i = ct
		goto E
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dH
	Fn9067(m, b+784, b+48)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+784))
	i = eT
	goto E
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		cb = 0
		goto bA
	}
	cu = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cu)), i)
	if base.F64_lt(av, float64(0)) != 0 {
		goto bB
	}
	cv = av
bC:
	cb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cv))
bA:
	cc = cb
	goto aw
bB:
	cv = base.F64_add(av, cu)
	goto bC
F:
	if base.F64_lt(n, float64(0)) != 0 {
		goto bD
	}
	cd = 2147483647
bE:
	if base.F64_ne(n, n) != 0 {
		goto bF
	}
	ce = cd
bG:
	cf = ce
	goto ay
bD:
	cd = -2147483648
	goto bE
bF:
	ce = 0
	goto bG
}
func Fn9302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, ae, af, bH, bI, bJ, bK, bL, bM, bN, F, ag, ah, bO, bP, bQ int64
	var v, bR, G, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ai, aj, b1, b2 int64
	var ak, al, b3, b4, b5, b6, am, an, b7, b8, ao, ap, b9, ca, aq, cb int64
	var ar, as, cc, cd, at, ce, cf, cg, ch, ci, au, av, cj, ck, aw, ax int64
	var cl, cm, cn, co, cp, cq, cr, cs, ay, ct, cu, cv, cw, cx, az, aA int64
	var aB, aC, cy, aD, aE, aF, cz, aG, aH, cA, cB int64
	var cC, b, k, aI, c, f, aJ, n, w, cD, e, aK, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, aL, H, g, cM, aM, aN, aO, aP, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, I, h, cV, aQ, aR, aS, aT, cW, cX, cY, aU, J int32
	var aV, x, aW, cZ, aX, aY, K, L, c0, aZ, N, a0, a1, a2, a3, O int32
	var a4, P, c1, c2, o, y, i, Q, a5, c3, c4, c5, c6, c7, c8, a6 int32
	var c9, R, a7, S, z, A, da, a8, db, a9, dc, dd, ba, de, bb, bc int32
	var df, bd, be, dg, dh, di, bf, p, T, q, bg, bh, r, U, dj, bi int32
	var dk, bj, V, W, B, bk, bl, bm, C, X, D, dl, bn, s, bo, bp int32
	var dm, bq, br, dn, bs, Y, do, dp, bt, Z, bu, bv, t, bw, dq, dr int32
	var aa, ab, ac, ds, bx, dt, u, by, du, dv, dw, dx int32
	var dy, bz, dz, bA, dA, dB, dC, dD, bB, dE, dF, dG, dH, l, ad, bC float64
	var bD, E, bE, bF, bG, dI, j float64
	_, _ = cK, c4
	d = 0
	cC = m.G0
	b = cC - 768
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	k = Fn10114(m, 0, 4)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aI == 6 {
		goto k
	}
	if aI != 33 {
		goto l
	}
k:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = c + k
	dy = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = dy
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto m
	}
	Fn10056(m, k)
	a = m.M
m:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(af)
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bz
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto n
	}
	Fn10056(m, k)
	a = m.M
n:
	aJ = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aJ)
	dz = *(*float64)(unsafe.Add(a, uint32(l1)))
	bA = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dz))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bA
	Fn10056(m, k)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	n = b + 752
	w = b + 480
	cD = m.G0
	e = cD - 48
	m.G0 = e
	aK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aK == aJ {
		goto o
	}
	if aK != 33 {
		goto p
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bK
	Fn8721(m, e+32, e+16)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bM
	Fn8779(m, n, e)
	a = m.M
f:
	m.G0 = e + 48
	cH = *(*int32)(unsafe.Add(a, _consts[61]))
	dB = *(*float64)(unsafe.Add(a, uint32(b)+752))
	cI = Fn10113(m, cH+base.F64_eq(dB, float64(0)), k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(cI)
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	F = 6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(F)
	dC = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = dC
	Fn10056(m, k)
	a = m.M
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ag
	ah = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	Fn9303(m, b+688, b+464, b+448, -2059810993)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bQ
	v = *(*int64)(unsafe.Add(a, uint32(b)+696))
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4677123452954476544
	cK = base.B2i32(v&4294967167 == 67)
	if v&4294967167 == 67 {
		goto q
	}
	bB = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bB
	if v&4294967167 == 67 {
		goto s
	}
	G = 195
t:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	if G&4294967167 == 67 {
		goto u
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bT
	Fn9072(m, b+752, b+432)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bV
u:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bZ
	Fn9234(m, b+752, b+416, b+400)
	a = m.M
	dE = *(*float64)(unsafe.Add(a, uint32(b)+752))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	H = Fn10049(m, aL, 7)
	a = m.M
	g = c + H
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 281474976841730
	cM = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cM)
	aM = H + 16
	aN = 2147483647
	if uint32(aM) < uint32(aN) {
		goto v
	}
	aO = aN
w:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aO
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = dE
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(H)
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if aP != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = -536561674351640
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = -536561674351536
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = 9009398277996546
	ai = 4701759076126687232
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ai
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	Fn9394(m, b+752, b+384, 2097504, b+368)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
y:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ak
	al = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = al
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b6
	Fn9304(m, b+752, b+352, b+336, b+320)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = am
	an = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = an
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	Fn9305(m, b+656, b+304, b+288)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if cQ != 0 {
		goto z
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(dF) == 0 {
		goto g
	}
z:
	ao = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ap
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	Fn9303(m, b+752, b+272, b+256, 344506837)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	cb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cb
	if base.I32_wrap_i64(aq) != 1 {
		goto g
	}
	ar = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	cc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	Fn9303(m, b+752, b+240, b+224, 344506837)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	ce = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ce
	if base.I32_wrap_i64(at) != 1 {
		goto A
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+688))
	l = dG
B:
	ad = float64(0)
	if base.F64_gt(l, ad)|base.F64_lt(l, ad) != 1 {
		E = ad
		goto e
	}
	if base.F64_ne(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto C
	}
	E = l
e:
	cU = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bz))))
	bE = base.F64_sub(E, base.F64_convert_i32_u(cU))
	if base.F64_lt(bE, float64(0)) == 0 {
		bF = bE
		goto D
	}
g:
	bF = float64(0)
D:
	ch = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ci
	I = Fn10049(m, aL, 7)
	a = m.M
	h = c + I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976841730
	cV = 513
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(cV)
	aQ = I + 16
	aR = 2147483647
	if uint32(aQ) < uint32(aR) {
		goto E
	}
	aS = aR
F:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aS
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(I)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	if aT != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = -536561674351640
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = -536561674351536
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = 9009535716950018
	au = 4701759144846163968
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = au
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	cj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ck
	Fn9394(m, b+752, b+192, 2097576, b+176)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
H:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aw
	ax = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ax
	cl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	cn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = co
	Fn9304(m, b+752, b+160, b+144, b+128)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	Fn9295(m, b+640, b+112)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cs
	aU = 376
	J = *(*int32)(unsafe.Add(a, uint32(c)+376))
	aV = J + aU
	if J < 4 {
		K = aU
		L = 374761393
		goto I
	}
	x = 380
	aW = 374761393
J:
	cZ = *(*int32)(unsafe.Add(a, uint32(c+x)))
	aX = base.I32_rotl(cZ*-1028477379+aW, int32(17)) * 668265263
	aY = x + 4
	if aY <= aV {
		x = aY
		aW = aX
		goto J
	}
	K = x + 0
	L = aX
I:
	if K == aV {
		N = L
		goto K
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+K)+4))
	aZ = -1
	N = base.I32_rotl(c0&int32(int64(aZ<<(uint(J<<3)%32))^int64(aZ))*-1028477379+L, int32(17)) * 668265263
K:
	bG = *(*float64)(unsafe.Add(a, uint32(b)+688))
	a0 = base.I32_trunc_sat_f64_u(bG)
	if a0 == 0 {
		goto b
	}
	a1 = (int32(uint32(N)>>15) ^ N) * -2048144777
	a2 = (int32(uint32(a1)>>13) ^ a1) * -1028477379
	a3 = 16
	O = int32(uint32(a2)>>(uint(a3)%32)) ^ a2
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	ct = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	a4 = b + 752
	P = b + 96
	c1 = 0
	c2 = m.G0
	o = c2 - a3
	m.G0 = o
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	dI = *(*float64)(unsafe.Add(a, uint32(P)))
	i = base.I32_trunc_sat_f64_u(dI)
	Q = y + i
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+6)))
	if a5 == c1 {
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if c3&16 == 0 {
		goto L
	}
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = c5 + 1
L:
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[73]))
	c8 = *(*int32)(unsafe.Add(a, uint32(y+c7+a5*24)+8))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	cu = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(o))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cv
	c9 = Fn9161(m, o)
	a = m.M
	if a6 == c6 {
		goto M
	}
	R = c8
	a7 = a6
	S = c9
N:
	z = y + S
	A = y + R
	da = *(*int32)(unsafe.Add(a, uint32(A+8)))
	*(*int32)(unsafe.Add(a, uint32(z))) = da
	a8 = 12
	db = *(*int32)(unsafe.Add(a, uint32(A+a8)))
	*(*int32)(unsafe.Add(a, uint32(z+4))) = db
	a9 = 16
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(A+a9))))
	*(*uint8)(unsafe.Add(a, uint32(z+a9))) = uint8(dc)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(A+17))))
	*(*uint8)(unsafe.Add(a, uint32(z+18))) = uint8(dd)
	ba = a7 + -1
	if ba != 0 {
		R = R + a8
		a7 = ba
		S = S + 20
		goto N
	}
M:
	if i == 0 {
		goto c
	}
	de = 0
	bb = *(*int32)(unsafe.Add(a, _consts[74]))
	if bb == de {
		goto c
	}
	bc = int32(uint32(i) >> 4)
	if uint32(i) < uint32(bb) {
		goto O
	}
	df = *(*int32)(unsafe.Add(a, _consts[75]))
	bd = int32(uint32(i) >> 5)
	be = df + bd&134217472 + bd&224
	cw = *(*int64)(unsafe.Add(a, uint32(be)))
	cx = *(*int64)(unsafe.Add(a, uint32(be)+16))
	if cw&(int64(1)<<(uint(base.I64_extend_i32_u(bc))%64))&(cx^-1) == 0 {
		goto P
	}
O:
	dg = *(*int32)(unsafe.Add(a, _consts[76]))
	dh = 1
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(i)>>9)))) = uint8(dh)
P:
	di = *(*int32)(unsafe.Add(a, _consts[6]))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(di+bc))))
	if bf == 7 {
		goto c
	}
	if bf == 246 {
		goto c
	}
	Fn10053(m, i, 7)
	a = m.M
c:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(a4))) = az
	m.G0 = o + 16
	p = c + a0
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bg&8 != 0 {
		goto Q
	}
	bh = T * 20
	if bh < 1 {
		goto b
	}
	r = q
R:
	U = c + r
	dj = *(*int32)(unsafe.Add(a, uint32(U)))
	if dj != O {
		goto S
	}
	bi = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if bi == 376 {
		u = r
		goto d
	}
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(U+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bi)
	aB = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aA
	cy = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	dk = Fn10130(m, b+48, b+32)
	a = m.M
	if dk != 0 {
		u = r
		goto d
	}
S:
	bj = r + 20
	if bj < bh+q {
		r = bj
		goto R
	}
b:
	m.G0 = b + 768
	return
l:
	Fn10017(m, 42, 49928)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	dA = *(*float64)(unsafe.Add(a, uint32(w)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+base.I32_trunc_sat_f64_u(dA))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[77]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(cG)>>4) & 1)
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto f
a:
	return
q:
	bB = dD
	goto r
s:
	G = v
	goto t
v:
	aO = aM
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aP)
	goto y
A:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cg
	Fn9062(m, b+752, b+208)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+752))
	l = dH
	goto B
C:
	bC = float64(0)
	bD = base.F64_trunc(l)
	if base.F64_eq(bD, bC) != 0 {
		E = bC
		goto e
	}
	E = bD
	goto e
E:
	aS = aQ
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aT)
	goto H
d:
	if u == 0 {
		goto b
	}
	by = c + u
	du = int32(*(*uint8)(unsafe.Add(a, uint32(by)+16)))
	dv = du | 2
	*(*uint8)(unsafe.Add(a, uint32(by)+16)) = uint8(dv)
	aG = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	cA = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	Fn9300(m, b+752, b+16, b)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
Q:
	if bg&32 == 0 {
		goto T
	}
	V = c + q
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+19)))
	B = W & 31
	bk = int32(1) << (uint(W) % 32)
	if bk < 16 {
		C = 0
		goto h
	}
	if 15 < uint32(B) {
		goto U
	}
	j = base.F64_convert_i32_u(int32(5) << (uint(B) % 32))
V:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto i
	}
	C = base.I32_trunc_sat_f64_s(j)
h:
	X = int32(int64(V) + int64(int32(20)<<(uint(W)%32)))
	if C == 0 {
		goto W
	}
	base.MemoryFill(m, X, int32(0), C)
W:
	if T < 1 {
		goto X
	}
	D = 0
Y:
	dl = *(*int32)(unsafe.Add(a, uint32(V+D*20)))
	bn = dl
Z:
	s = bn & int32(int64(int32(2)<<(uint(B)%32))+int64(int32(-1)))
	if bk < 32769 {
		goto aa
	}
	bo = 2
	bp = X + int32(uint32(s)>>(uint(bo)%32))*20 + s<<(uint(bo)%32)&12
	dm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if dm != 0 {
		goto j
	}
	bq = D + 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	Y = bq
ab:
	if Y != T {
		D = Y
		goto Y
	}
X:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	dp = do & 223
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(dp)
T:
	bt = c + q
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+19)))
	bu = int32(int64(bt) + int64(int32(20)<<(uint(Z)%32)))
	bv = O
ac:
	t = bv & int32(int64(int32(2)<<(uint(Z)%32))+int64(int32(-1)))
	if int32(1)<<(uint(Z)%32) < 32769 {
		goto ad
	}
	bw = 2
	dq = *(*int32)(unsafe.Add(a, uint32(bu+int32(uint32(t)>>(uint(bw)%32))*20+t<<(uint(bw)%32)&12)))
	aa = dq
ae:
	if aa == 0 {
		goto b
	}
	ab = q + -20 + aa*20
	ac = c + ab
	ds = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ds != O {
		goto af
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if bx == 376 {
		u = ab
		goto d
	}
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bx)
	aE = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aD
	cz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	dt = Fn10130(m, b+80, b+64)
	a = m.M
	if dt != 0 {
		u = ab
		goto d
	}
af:
	bv = t + 1
	goto ac
i:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ag
	}
	bl = 2147483647
ah:
	if base.F64_ne(j, j) != 0 {
		goto ai
	}
	bm = bl
aj:
	C = bm
	goto h
U:
	j = base.F64_convert_i32_s(int32(10) << (uint(B) % 32))
	goto V
ag:
	bl = -2147483648
	goto ah
ai:
	bm = 0
	goto aj
ak:
	bs = D + 1
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(bs)
	Y = bs
	goto ab
j:
	bn = s + 1
	goto Z
aa:
	br = X + s>>3*20 + s<<1&14
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	if dn == 0 {
		goto ak
	}
	goto j
ad:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(bu+t>>3*20+t<<1&14))))
	aa = dr
	goto ae
}
func Fn9669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var au, b, av, aw, E, F, p, r, G, H, ax, ay, az, aA, aB, aC int32
	var aD, y, g, aE, I, h, aF, aG, aH, J, aI, aJ, K, i, aK, aL int32
	var aM, L, aN, aO, N, z, aP, aQ, s, O, t, aR, aS, aT, aU, aV int32
	var P, j, aW, aX, aY, Q, aZ, a0, a1, a2, a3, a4, R, S, A, u int32
	var a5, a6, a7, a8, k, T, a9, v, ba, bb int32
	var c, bc, bd, U, V, be, bf, bg, bh, bi, bj, bk, bl, W, X, Y int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu, Z, aa, ab, bv, bw, bx, by int64
	var bz, l, bA, bB, bC, bD, ac, ad, bE, ae, bF, bG, bH, bI, bJ, n int64
	var bK, bL, bM, bN, bO, bP, af, ag, bQ, ah, bR, bS, bT, bU, bV, ai int64
	var aj, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, o, cd, B, ak, ce, cf, C, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu, cv, al, am, cw, cx, an, cy, cz int64
	var cA, cB, cC, cD, ao, cE, cF, cG, cH, cI, cJ, cK, ap, cL, cM, cN int64
	var d, aq, w, cO, f, q, ar, as, x, cP, e, cQ, cR, at, cS, D float64
	var cT float64
	_ = aR
	au = m.G0
	b = au - 2928
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+848)) < 131073 {
		goto k
	}
	Fn8678(m, b+848)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
k:
	c = 0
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
	E = 0
	F = Fn10106(m, E, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(F)
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F+p))) = E
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = r & -129
	H = 67
	d = float64(0)
w:
	if r == 72 {
		goto x
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bd
	Fn9872(m, b+2912, b+640)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	U = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = aq
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = V
	if U != V {
		goto y
	}
	if base.F64_lt(d, aq) != 0 {
		goto l
	}
m:
	m.G0 = b + 2928
	return
a:
	return
b:
	ar = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+840))
	as = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if aj != 1 {
		goto z
	}
	s = base.B2i32(ai == 1) & base.F64_eq(ar, as)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(s)
	if s == 0 {
		x = q
		goto n
	}
	x = base.F64_add(q, float64(1))
n:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = x
	cP = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = base.I32_trunc_sat_f64_u(cP)
	t = p + O
	e = x
A:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = e
	aR = base.B2i32(r != 72)
	if r != 72 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aS)
C:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if b8 != 1 {
		goto D
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_lt(e, cQ) != 0 {
		goto o
	}
e:
	cy = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cz
	a4 = 3
	R = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	A = R * 12
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(a5) <= uint32(u) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = u + S
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	a7 = 72
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(u)>>4)))) = uint8(a7)
	k = u
F:
	T = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	v = a9 + k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	cA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cB
	Fn10109(m, k, 0, b+112)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	Fn10109(m, k, 1, b+96)
	a = m.M
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = e
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn9874(m, b+656, b+80, b+64, b+48)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cK
	Fn10112(m, k, 2, b+32)
	a = m.M
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(k)
	cL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn9643(m, b+2912, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = e
	goto w
G:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	h = base.I32_trunc_sat_f64_u(d)
H:
	if 2147483646 < uint32(h) {
		goto q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aF) <= uint32(h) {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aG) <= uint32(h) {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = *(*int64)(unsafe.Add(a, uint32(p+aH+h<<3)))
	if l == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(l) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = l
g:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bE
	if base.I32_wrap_i64(ad) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(y)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	bF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bF
	Fn9424(m, b+784, b+432, h)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
J:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bH
K:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	f = base.F64_add(d, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto r
	}
	i = base.I32_trunc_sat_f64_u(f)
L:
	if 2147483646 < uint32(i) {
		goto s
	}
	if base.F64_ne(f, base.F64_convert_i32_u(i)) != 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aK) <= uint32(i) {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aL) <= uint32(i) {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = *(*int64)(unsafe.Add(a, uint32(p+aM+i<<3)))
	if n == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(n) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = n
i:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ag
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bQ
	if base.I32_wrap_i64(ag) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(y)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	bR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bR
	Fn9424(m, b+2912, b+384, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bT
N:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bV
	q = f
	goto b
x:
	cO = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = base.I32_trunc_sat_f64_u(cO)
	g = p + y
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(d, base.F64_convert_i32_u(aE)) != 0 {
		goto G
	}
	goto m
l:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = d
	w = base.F64_add(d, float64(1))
	if base.B2i32(G == H) == 0 {
		goto O
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bl
	Fn9060(m, b+2912, b+528, b+512)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = w
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = W
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Fn9060(m, b+2912, b+496, b+480)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bq
	q = w
	goto b
y:
	be = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bh
	ay = Fn10149(m, b+624, b+608)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != -1 {
		goto m
	}
	goto l
O:
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bu
	Fn9878(m, b+2912, b+592, b+576)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = w
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Z
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ab
	Fn9878(m, b+2912, b+560, b+544)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bz
	q = w
	goto b
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto P
	}
	I = 0
Q:
	h = I
	goto H
P:
	I = -1
	goto Q
f:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ac
	goto g
q:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bD
	Fn9878(m, b+800, b+464, b+448)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto K
I:
	if l&4398046511104 != 0 {
		J = b + 2912
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto g
r:
	if base.F64_gt(f, float64(0)) != 0 {
		goto R
	}
	K = 0
S:
	i = K
	goto L
R:
	K = -1
	goto S
h:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = af
	goto i
s:
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bN
	Fn9878(m, b+2912, b+416, b+400)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bP
	q = f
	goto b
M:
	if n&4398046511104 != 0 {
		L = b + 2912
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto i
z:
	N = base.I32_wrap_i64(ai)
	z = base.I32_wrap_i64(aj)
	if z&-129 != 67 {
		goto T
	}
	if N&-129 == 67 {
		bW = *(*int64)(unsafe.Add(a, uint32(b)+808))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = bW
		bX = *(*int64)(unsafe.Add(a, uint32(b)+800))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = bX
		bY = *(*int64)(unsafe.Add(a, uint32(b)+832))
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = bY
		bZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = bZ
		aP = Fn10130(m, b+336, b+320)
		a = m.M
		s = aP
		goto d
	}
T:
	if z != N {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
		x = q
		goto n
	}
	if z == 4 {
		b0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
		b1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = b1
		b2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = b2
		b3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = b3
		aQ = Fn10146(m, b+368, b+352)
		a = m.M
		s = base.B2i32(aQ == 0)
		goto d
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(ar) == base.I32_trunc_sat_f64_u(as))
	goto d
B:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	Fn9872(m, b+2912, b+304)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b7
	goto C
o:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = e
	if r != 72 {
		goto U
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto t
	}
	j = base.I32_trunc_sat_f64_u(e)
V:
	if 2147483646 < uint32(j) {
		goto u
	}
	if base.F64_ne(e, base.F64_convert_i32_u(j)) != 0 {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aW) <= uint32(j) {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aX) <= uint32(j) {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o = *(*int64)(unsafe.Add(a, uint32(p+aY+j<<3)))
	if o == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(o) {
		goto W
	}
	D = base.F64_reinterpret_i64(o)
	C = 1
v:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = D
j:
	al = 4697933153619148800
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	cw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cx
	Fn9674(m, b+2912, b+144, b+128)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if an == 1 {
		goto X
	}
	if base.I32_wrap_i64(an) != 1 {
		goto e
	}
Y:
	e = base.F64_add(e, float64(1))
	goto A
D:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	aU = Fn10149(m, b+288, b+272)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != -1 {
		goto e
	}
	goto o
U:
	if G != H {
		goto Z
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	Fn9060(m, b+2912, b+224, b+208)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cp
	goto j
t:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aa
	}
	P = 0
ab:
	j = P
	goto V
aa:
	P = -1
	goto ab
u:
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cj
	Fn9878(m, b+736, b+192, b+176)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
c:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(O)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	ce = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ce
	Fn9424(m, b+2912, b+160, j)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	D = cS
	C = cf
	goto v
W:
	if o&4398046511104 == 0 {
		goto ac
	}
	Q = b + 2912
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	cR = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	at = cR
	B = cd
ad:
	if base.I32_wrap_i64(B) != 0 {
		D = at
		C = B
		goto v
	}
	goto c
ac:
	at = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	B = int64(uint64(o)>>43) & 255
	goto ad
Z:
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ct
	Fn9878(m, b+2912, b+256, b+240)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cv
	goto j
X:
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	if base.F64_ne(cT, float64(-1)) != 0 {
		goto e
	}
	goto Y
E:
	a8 = Fn10019(m, S, 72)
	a = m.M
	k = a8
	goto F
}

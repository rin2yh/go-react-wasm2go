package p135

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p134"
	"unsafe"
)

func Fn423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ac, a, ad, ae, af, w, o, h, j, ag, ah, ai, aj, ak, al, x int32
	var p, d, y, am, an, z, ao, ap, q, aq, ar, as, A, at, e, au int32
	var av, aw, ax, k, l, B, C, ay, az, aA, aB, aC, aD, aE, aF int32
	var c, D, E, F, aG, aH, G, aI, aJ, H, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, I, aS, J, K, aT, aU, aV, aW, f, aX, r, L, aY, aZ int64
	var s, a0, a1, t, g, N, O, a2, a3, i, a4, P, a5, a6, Q, a7 int64
	var a8, a9, ba, bb, bc, bd, be, R, bf, bg, bh, bi, bj, S, bk, bl int64
	var T, U, bm, bn, V, W, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, X, bH, u, v, bI, Y, Z, n, bJ, aa, ab, bK float64
	ac = m.G0
	a = ac - 2896
	m.G0 = a
	if 33030144 <= uint32(a+848) {
		goto h
	}
	ad = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ad-(a+848)) < 131073 {
		goto h
	}
	Fn8678(m, a+848)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
h:
	c = 0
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
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = D
	E = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = E
	F = 7
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	Fn8869(m, a+832, a+544, a+528, a+512)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 0
	o = Fn10106(m, w, 2)
	b = m.M
	aG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aH
	Fn10109(m, o, w, a+496)
	b = m.M
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	j = o + h
	*(*int32)(unsafe.Add(b, uint32(j))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_convert_i32_u(o)
	ag = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
l:
	ah = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if ah == 0 {
		goto m
	}
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = G
	aI = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aJ
	H = 4686542969069633536
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = G
	Fn9303(m, a+784, a+480, a+464, 394662465)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aN
	Fn9881(m, a+800, a+448, a+432)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
n:
	I = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = I
	aS = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aS
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = J
	K = I & 4294967295
	if K == 72 {
		goto o
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aU
	Fn9115(m, a+768, a+400)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aW
	Fn10116(m, a+384)
	b = m.M
o:
	bF = *(*float64)(unsafe.Add(b, uint32(a)+784))
	x = base.I32_trunc_sat_f64_u(bF)
	p = h + x
	d = 0
b:
	if K != 72 {
		goto p
	}
	y = *(*int32)(unsafe.Add(b, uint32(p)))
	if y <= d {
		goto d
	}
	if uint32(y) <= uint32(d) {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(am) <= uint32(d) {
		goto c
	}
	an = *(*int32)(unsafe.Add(b, uint32(p)+4))
	f = *(*int64)(unsafe.Add(b, uint32(h+an+d<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto q
	}
	s = 1
	u = base.F64_reinterpret_i64(f)
i:
	e = d + 1
	i = s
	n = u
e:
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a4
	Fn8719(m, a+656, a+272)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+656))
	if base.F64_eq(bJ, float64(0)) != 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if av == 0 {
		goto s
	}
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = P
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a6
	Q = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = P
	Fn9303(m, a+736, a+112, a+96, -378767545)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bc
	Fn9870(m, a+656, a+80, a+64, a+48)
	b = m.M
	ax = m.ExcPending
	if ax == 0 {
		d = e
		goto b
	}
a:
	return
t:
	aF = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aF == 0 {
		goto u
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bC
	Fn10004(m, l0, a+320, a+304)
	b = m.M
v:
	m.G0 = a + 2896
	return
m:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aP
	Fn8734(m, a+656, a+416)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aR
	goto n
d:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if bw != 0 {
		goto w
	}
	bK = *(*float64)(unsafe.Add(b, uint32(a)+768))
	if base.I32_trunc_sat_f64_u(bK) == 0 {
		goto x
	}
w:
	Fn10117(m)
	b = m.M
	bx = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = by
	Fn9116(m, a+656, a+336)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
x:
	aE = *(*int32)(unsafe.Add(b, uint32(j)))
	if aE != 0 {
		goto l
	}
	goto t
p:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a1
	Fn9207(m, a+656, a+368)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+664))
	v = *(*float64)(unsafe.Add(b, uint32(a)+656))
	bI = *(*float64)(unsafe.Add(b, uint32(a)+768))
	q = h + base.I32_trunc_sat_f64_u(bI)
	aq = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(aq) < 3 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(ar) <= 2 {
		goto f
	}
	as = *(*int32)(unsafe.Add(b, uint32(q)+4))
	g = *(*int64)(unsafe.Add(b, uint32(h+as)+16))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = g
g:
	O = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if 1 < uint64(O+-1) {
		goto z
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+624))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		e = d
		i = t
		n = v
		goto e
	}
	goto d
c:
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_u(x)
	L = 72
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = L
	aY = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aY
	Fn9424(m, a+656, a+288, d)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+664))
	bH = *(*float64)(unsafe.Add(b, uint32(a)+656))
	s = aZ
	u = bH
	goto i
q:
	if f&4398046511104 == 0 {
		goto A
	}
	z = a + 656
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aX = *(*int64)(unsafe.Add(b, uint32(a)+664))
	bG = *(*float64)(unsafe.Add(b, uint32(a)+656))
	r = aX
	X = bG
B:
	if base.I32_wrap_i64(r) != 0 {
		s = r
		u = X
		goto i
	}
	goto c
A:
	r = int64(uint64(f)>>43) & 255
	X = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto B
f:
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = N
	goto g
y:
	if g&4398046511104 != 0 {
		A = a + 624
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
z:
	if O == 0 {
		e = d
		i = t
		n = v
		goto e
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a3
	at = Fn10003(m, a+352)
	b = m.M
	if at != 0 {
		goto d
	}
	e = d
	i = t
	n = v
	goto e
r:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bj
	Fn8778(m, a+576, a+256)
	b = m.M
	S = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if 1 < uint64(S+-1) {
		goto C
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+576))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto j
	}
k:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bv
	Fn8871(m, a+656, a+144, a+128)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = e
	goto b
s:
	k = Fn10049(m, ag, 72)
	b = m.M
	l = h + k
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = 2
	B = 16
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = k + B
	C = 0
	*(*int32)(unsafe.Add(b, uint32(l))) = C
	bd = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = be
	Fn10109(m, k, C, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(l))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(k)
	R = 72
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	bf = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a))) = bh
	Fn9301(m, a+656, a+B, a)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = e
	goto b
j:
	T = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = U
	bm = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = U
	Fn9303(m, a+656, a+224, a+208, -130334799)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = V
	bo = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = br
	Fn9870(m, a+656, a+192, a+176, a+160)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = e
	goto b
C:
	if S == 0 {
		goto k
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bl
	az = Fn10003(m, a+240)
	b = m.M
	if az == 0 {
		goto k
	}
	goto j
u:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bE
	goto v
}
func Fn1978(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bP, a, bQ, bR, I, d, J, g, bS, bT, bU, K, bV, h, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, L, b5, b6, N, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, O, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, v, cs, ct, w, cu, cv, cw, cx, e, cy, cz, cA, cB, cC, cD int32
	var i, cE, P, cF, j, cG, Q, cH, k, l, R, cI, cJ, cK, S, T int32
	var cL, cM, cN, U, V, cO, cP, cQ, cR, cS, W, cT, cU, cV, X, cW int32
	var cX, cY, n, o, Y, cZ, c0, c1, c2, c3 int32
	var c, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var Z, aa, dj, dk, dl, dm, dn, do, dp, dq, x, dr, ds, dt, ab, du int64
	var dv, dw, dx, dy, ac, ad, ae, af, ag, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, y, dR, dS, dT, f int64
	var ah, ai, aj, ak, al, dU, dV, dW, dX, p, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, am, d8, d9, an, ao, z, A, ea, eb, ec, ed, ee int64
	var ef, ap, aq, ar, as, eg, eh, ei, ej, q, ek, el, em, en, eo, ep int64
	var eq, er, at, au, av, aw, ax, ay, es, et, az, aA, eu, ev, ew, ex int64
	var ey, ez, eA, eB, aB, eC, eD, aC, aD, B, C, aE, aF, eE, eF, eG int64
	var eH, aG, aH, aI, aJ, eI, eJ, eK, eL, eM, eN, aK, aL, eO, eP, eQ int64
	var eR, eS, eT, aM, aN, eU, eV, eW, eX, eY, eZ, aO, aP, e0, e1, aQ int64
	var e2, aR, aS, e3, e4, e5, e6, e7, e8, aT, aU, e9, fa, D, fb, aV int64
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, aW, aX, fp int64
	var fq, fr, fs, aY, aZ, ft, fu, fv, fw, fx, fy, fz, fA, fB, a0, fC int64
	var fD, fE, fF, fG, fH, a1, a2, a3, E, fI, a4, fJ, fK, fL, fM, fN int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, a5, a6, a7, a8, fX, fY, F int64
	var fZ, f0, f1, f2, f3, f4, f5, a9, f6, f7, ba, f8, f9, ga, gb, gc int64
	var bb, bc, bd, be, gd, ge, gf, gg, bf, bg, bh, gh, r, bi, gi, gj int64
	var gk, gl, gm, gn, gp, bj, bk, bl, gq, s, bm, gr, gs, gt, gu, gv int64
	var gw, gx, bn, bo, bp, bq, gy, gz, gA, br, bs, t, gB, gC, bt, bu int64
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, bv, bw, u, gM, gN, gO, gP int64
	var gQ, gR, bx, gS, gT, gU, gV, gW, by, bz, G, H, bA, bB, gX, gY int64
	var gZ, g0, bC, bD, g1, g2, g3, g4, g5, g6 int64
	var g7, g8, g9, ha, hb, bE, bF, bG, hc, bH, bI, hd, bJ, bK, he, hf float64
	var hg, hh, hi, hj, bL, bM, bN, bO, hk, hl, hm float64
	bP = m.G0
	a = bP - 4832
	m.G0 = a
	if 33030144 <= uint32(a+2784) {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bQ-(a+2784)) < 131073 {
		goto k
	}
	Fn8678(m, a+2784)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = c
	I = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	J = Fn10106(m, I, 2)
	b = m.M
	g = d + J
	*(*int32)(unsafe.Add(b, uint32(g))) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = base.F64_convert_i32_u(J)
	c4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c5
	Fn10157(m, l0, a+1968, 111736, 4665408)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if bT != 7 {
		goto w
	}
	g7 = *(*float64)(unsafe.Add(b, uint32(l0)))
	if base.I32_trunc_sat_f64_u(g7) == 0 {
		goto x
	}
w:
	c6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c7
	Fn10157(m, a+2736, a+1952, 111736, 4665480)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	if c8&4294967167 != 67 {
		goto y
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = dc
	K = a + 2720
	Fn10122(m, K, a+1904, a+1888)
	b = m.M
	h = K
l:
	dn = *(*int64)(unsafe.Add(b, uint32(h)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = dq
	Fn10157(m, a+2560, a+1840, 470784, 4665552)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = x
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dr
	if x == 0 {
		goto m
	}
	if x != 7 {
		goto z
	}
	g8 = *(*float64)(unsafe.Add(b, uint32(l0)))
	if base.I32_trunc_sat_f64_u(g8) == 0 {
		goto m
	}
z:
	ds = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = dt
	Fn10157(m, a+2560, a+1824, 470784, 4665624)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = ab
	du = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = du
	if ab&4294967167 != 67 {
		goto A
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = dw
B:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = 0
	Fn10143(m, a+2704, 3, a+2496)
	b = m.M
	af = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if ag&4294967167 != 67 {
		goto C
	}
	if af&4294967167 != 67 {
		goto c
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dC
	Fn10122(m, a+2688, a+1760, a+1744)
	b = m.M
n:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = dK
m:
	dL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dM
	Fn10157(m, a+2560, a+1728, 135176, 4665696)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dO
	b1 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if b1 != 72 {
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 1
	hb = *(*float64)(unsafe.Add(b, uint32(l0)))
	b2 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hb))))
	bE = base.F64_convert_i32_u(b2)
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = bE
	bG = bE
E:
	if base.F64_ne(bG, float64(0)) != 0 {
		goto d
	}
F:
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if fo&4294967167 != 67 {
		goto G
	}
	aW = 4693603689145827328
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aW
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aX
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aX
	Fn10122(m, a+2560, a+848, a+832)
	b = m.M
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = fs
	e = a + 2720
b:
	fx = *(*int64)(unsafe.Add(b, uint32(e)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = fA
	Fn10157(m, a+2560, a+816, 621896, 4666272)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fB
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = a0
	fC = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fC
	Fn1976(m, a+2736, l1, a+800)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	if fD&4294967167 != 67 {
		goto H
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = fF
I:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = 4691705451039948800
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = 0
	Fn10143(m, a+2560, 3, a+2208)
	b = m.M
	E = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = E
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = fI
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if a4&4294967167 != 67 {
		goto J
	}
	if E&4294967167 != 67 {
		goto e
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fM
	Fn10122(m, a+2560, a+736, a+720)
	b = m.M
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = fO
o:
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = fW
	cC = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if cC == 0 {
		goto K
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = a6
	a7 = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = a8
	Fn9303(m, a+2560, a+704, a+688, -378767545)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = fY
	bL = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	F = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if F&-129 != 67 {
		goto L
	}
	i = -32
M:
	cE = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[3])))
	if cE != base.I32_trunc_sat_f64_u(bL) {
		goto N
	}
	*(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[4]))) = 0
N:
	P = i + 4
	if P != 0 {
		i = P
		goto M
	}
L:
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = F
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = f2
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = F
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = f3
	Fn9870(m, a+2560, a+672, a+656, a+640)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(l0))) = f5
O:
	cJ = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if cJ == 0 {
		goto P
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bc
	bd = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bd
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = be
	Fn9303(m, a+2560, a+576, a+560, -378767545)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = ge
	S = 0
	T = Fn10106(m, S, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+T))) = S
	gf = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = gg
	Fn10157(m, a+2560, a+544, 132024, 4666344)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bN = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = bN
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bg
	bh = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bf
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gh
	Fn9212(m, a+2560, a+528, a+512)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = bN
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = r
	bi = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bi
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gm
	Fn9894(m, a+2560, a+496, a+480, a+464, a+448)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
Q:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gx
	hk = *(*float64)(unsafe.Add(b, uint32(l0)))
	cR = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hk))+12))
	if cR == 0 {
		goto R
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bn
	Fn10157(m, a+2560, a+320, 111680, 4666488)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bq
	W = d + l1
	gy = int64(*(*uint8)(unsafe.Add(b, uint32(W)+1440)))
	hl = *(*float64)(unsafe.Add(b, uint32(W)+1432))
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = hl
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gA
	Fn10157(m, a+2560, a+304, 127048, 4688232)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bs
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = t
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gC
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bs
	Fn9870(m, a+2560, a+288, a+272, a+256)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bu
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = gG
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bt
	Fn9870(m, a+2560, a+240, a+224, a+208)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = gI
S:
	c0 = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if c0 == 0 {
		goto T
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = by
	Fn10157(m, a+2560, a+80, 97264, 4688376)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = G
	bA = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bA
	bB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = G
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = gY
	Fn9870(m, a+2560, a+64, a+48, a+32)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = g0
U:
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(l0))) = g6
	m.G0 = a + 4832
	return
a:
	return
x:
	Z = 4693603482987397120
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aa
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aa
	Fn10122(m, a+2560, a+1872, a+1856)
	b = m.M
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = dm
	h = a + 2736
	goto l
y:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dg
	Fn9559(m, a+2560, a+1936, a+1920)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = di
	h = a + 2720
	goto l
A:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dy
	Fn9072(m, a+2560, a+1808)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto B
c:
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dG
	Fn9559(m, a+2560, a+1792, a+1776)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = dI
	goto n
C:
	if ag != 1 {
		goto c
	}
	if af != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = 1
	g9 = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	ha = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = base.F64_add(g9, ha)
	goto n
d:
	dS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dT
	Fn10157(m, a+2560, a+1696, 135176, 4665768)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = f
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = ah
	if f == 0 {
		goto p
	}
	hc = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	L = base.I32_trunc_sat_f64_u(hc)
	if f != 7 {
		goto V
	}
	if L == 0 {
		goto p
	}
V:
	b5 = *(*int32)(unsafe.Add(b, _consts[5]))
	b6 = Fn10113(m, b5+7305, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = base.F64_convert_i32_u(b6)
	N = base.I32_wrap_i64(f)
	if N == 81 {
		goto W
	}
	if N != 72 {
		goto X
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(d+L)+12))
	if b7 == 0 {
		goto Y
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ai
	Fn10157(m, a+2624, a+1536, 97256, 4665984)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ak
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dX
	Fn9870(m, a+2656, a+1520, a+1504, a+1488)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
Z:
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = d5
q:
	O = *(*int32)(unsafe.Add(b, uint32(a)+2680))
	if O == 81 {
		goto aa
	}
	if O != 72 {
		goto ab
	}
	hd = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	ci = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hd))+12))
	if ci == 0 {
		goto ac
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = at
	Fn10157(m, a+2608, a+1232, 97264, 4666128)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	av = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ax
	es = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = et
	Fn9870(m, a+2640, a+1216, a+1200, a+1184)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
ad:
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = ez
r:
	v = *(*int32)(unsafe.Add(b, uint32(a)+2664))
	if v < 6 {
		goto f
	}
	he = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(he) == 0) != 0 {
		goto f
	}
	if v|128 == 195 {
		goto f
	}
	aM = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aN
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = eV
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aN
	Fn9293(m, a+2560, a+1072, a+1056)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eX
ae:
	aO = 4687710100662517760
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = aO
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aP
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = e1
	Fn9233(m, a+2560, a+1040, a+1024)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = aQ
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = e2
	w = base.I32_wrap_i64(aQ)
	if w < 6 {
		goto g
	}
	hf = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hf) == 0) != 0 {
		goto g
	}
	if w|128 == 195 {
		goto g
	}
	aR = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aR
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aS
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aS
	Fn9293(m, a+2560, a+1008, a+992)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = e6
af:
	aT = 4662254757212061696
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aU
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fa
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aU
	Fn9233(m, a+2560, a+976, a+960)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = D
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = fb
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if aV&4294967167 != 67 {
		goto ag
	}
	if D&4294967167 != 67 {
		goto h
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ff
	Fn10122(m, a+2560, a+912, a+896)
	b = m.M
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = fh
	e = a + 2576
	goto b
ah:
	if base.I32_wrap_i64(y) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bF) == 0 {
		goto F
	}
	goto d
D:
	dP = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = dQ
	Fn9872(m, a+2560, a+1712)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = y
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = dR
	bF = *(*float64)(unsafe.Add(b, uint32(a)+2736))
	if y != 1 {
		goto ah
	}
	bG = bF
	goto E
s:
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = er
	goto q
i:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = q
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = q
	Fn9106(m, a+2560, a+1584, a+1568, a+1552)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = ep
	goto s
p:
	Fn10017(m, 42, 97192)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ap
	Fn10157(m, a+2592, a+1424, 97256, 6268128)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ar
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ej
	Fn9870(m, a+2672, a+1408, a+1392, a+1376)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto q
W:
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = d7
	Fn8778(m, a+2464, a+1680)
	b = m.M
	am = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	if 1 < uint64(am+-1) {
		goto ai
	}
	bH = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto t
	}
	goto i
Y:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = p
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = p
	Fn8733(m, a+2560, a+1472, a+1456, a+1440)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = d3
	goto Z
t:
	an = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = an
	Fn10157(m, a+2560, a+1648, 97256, 4666056)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = z
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ed
	Fn9870(m, a+2560, a+1632, a+1616, a+1600)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = ef
	goto s
ai:
	if am == 0 {
		goto i
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = d9
	cb = Fn10003(m, a+1664)
	b = m.M
	if cb == 0 {
		goto i
	}
	goto t
u:
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = eT
	goto r
j:
	aK = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aL
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aL
	Fn9179(m, a+2560, a+1264, a+1248)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eR
	goto u
ab:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aG
	Fn10157(m, a+2576, a+1136, 97264, 6268200)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aI = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aJ
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = eL
	Fn9870(m, a+2560, a+1120, a+1104, a+1088)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = eN
	goto r
aa:
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = eB
	Fn8778(m, a+2400, a+1360)
	b = m.M
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if 1 < uint64(aB+-1) {
		goto aj
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto v
	}
	goto j
ac:
	az = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aA
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aA
	Fn9192(m, a+2560, a+1168, a+1152)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = ex
	goto ad
v:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aC
	Fn10157(m, a+2560, a+1328, 97264, 4666200)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = B
	aE = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aE
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = B
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = eF
	Fn9870(m, a+2560, a+1312, a+1296, a+1280)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eH
	goto u
aj:
	if aB == 0 {
		goto j
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = eD
	cm = Fn10003(m, a+1344)
	b = m.M
	if cm == 0 {
		goto j
	}
	goto v
f:
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eZ
	goto ae
g:
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = e8
	goto af
h:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fl
	Fn9559(m, a+2560, a+944, a+928)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = fn
	e = a + 2576
	goto b
ag:
	if aV != 1 {
		goto h
	}
	if D != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 1
	hg = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	hh = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_add(hg, hh)
	e = a + 2576
	goto b
G:
	aY = 4693603689145827328
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aZ
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aZ
	Fn9559(m, a+2560, a+880, a+864)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = fw
	e = a + 2720
	goto b
H:
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fH
	Fn9072(m, a+2560, a+784)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto I
e:
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fS
	Fn9559(m, a+2560, a+768, a+752)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = fU
	goto o
J:
	if a4 != 1 {
		goto e
	}
	if E != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = 1
	hi = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	hj = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = base.F64_add(hi, hj)
	goto o
K:
	bM = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if a9&-129 != 67 {
		goto ak
	}
	j = -32
al:
	cG = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[3])))
	if cG != base.I32_trunc_sat_f64_u(bM) {
		goto am
	}
	*(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[4]))) = 0
am:
	Q = j + 4
	if Q != 0 {
		j = Q
		goto al
	}
ak:
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = a9
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = bM
	cH = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	k = Fn10049(m, cH, 72)
	b = m.M
	l = d + k
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = k + 16
	R = 0
	*(*int32)(unsafe.Add(b, uint32(l))) = R
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = f7
	Fn10109(m, k, R, a+624)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(l))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(k)
	ba = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ba
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ga
	Fn9301(m, a+2560, a+608, a+592)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gc
	goto O
P:
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = 4680794722279620608
	U = 0
	V = Fn10106(m, U, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+V))) = U
	gn = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gp
	Fn10157(m, a+2560, a+432, 132024, 4666416)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bO = base.F64_convert_i32_u(V)
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = bO
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bk
	bl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bj
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gq
	Fn9212(m, a+2560, a+416, a+400)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = bO
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = s
	bm = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bm
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gv
	Fn9894(m, a+2560, a+384, a+368, a+352, a+336)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto Q
R:
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_u(l1)
	X = d + l1
	gJ = int64(*(*uint8)(unsafe.Add(b, uint32(X)+1440)))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = gJ
	hm = *(*float64)(unsafe.Add(b, uint32(X)+1432))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = hm
	gK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = gL
	Fn10157(m, a+2560, a+192, 127048, 4688304)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bw
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = u
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = gN
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bw
	Fn9870(m, a+2560, a+176, a+160, a+144)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = gP
	cY = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	n = Fn10049(m, cY, 72)
	b = m.M
	o = d + n
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = n + 16
	Y = 0
	*(*int32)(unsafe.Add(b, uint32(o))) = Y
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = gR
	Fn10109(m, n, Y, a+128)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(o))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = base.F64_convert_i32_u(n)
	bx = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bx
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = gU
	Fn9301(m, a+2560, a+112, a+96)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = gW
	goto S
T:
	bC = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bC
	bD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bD
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g2
	*(*int64)(unsafe.Add(b, uint32(a))) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bD
	Fn9192(m, a+2560, a+16, a)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = g4
	goto U
}
func Fn2556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bf, b, bg, bh, bi, f, e, bj, g, d, bk, B, i, bl, C, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, D, h, bM, E, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, F, G, cq, H, I, cr, J, K, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var c, cY, cZ, L, c0, c1, c2, N, O, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, dc, dd, P, de, df, dg, Q, dh, di, dj, dk, dl, R, dm int64
	var dn, do, dp, dq, S, dr, ds, dt, du, dv, T, dw, dx, dy, j, k int64
	var U, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, dS, dT, V, dU, dV, dW, W, X, dX, dY, dZ, d0 int64
	var Y, d1, d2, d3, d4, d5, Z, d6, d7, d8, d9, ea, aa, eb, ec, ed int64
	var ee, ef, ab, eg, eh, ei, ej, ek, ac, el, em, en, eo, ep, ad, eq int64
	var er, es, et, eu, ae, ev, ew, ex, ey, ez, af, eA, eB, eC, eD, eE int64
	var ag, eF, eG, eH, eI, eJ, ah, eK, eL, eM, eN, eO, ai, eP, eQ, eR int64
	var eS, eT, aj, eU, eV, eW, eX, eY, ak, eZ, e0, e1, e2, e3, al, e4 int64
	var e5, e6, e7, e8, am, e9, fa, fb, fc, fd, an, fe, ff, fg, fh, fi int64
	var ao, fj, fk, fl, fm, fn, ap, fo, fp, fq, fr, fs, aq, l, ft, ar int64
	var n, fu, as, at, o, fv, au, t, fw, fx, fy, u, fz, fA, fB, v int64
	var fC, fD, fE, w, fF, fG, fH, av, fI, fJ, x, fK, fL, fM, y, fN int64
	var fO, fP, z, fQ, fR, fS, A, fT, fU, fV, aw, ax, fW, fX, ay, fY int64
	var fZ, az, f0, f1, aA, f2, f3, aB, f4, f5, aC, f6, f7, aD, f8, f9 int64
	var aE, ga, gb, aF, gc, gd, aG, aH, aI, aJ, aK, ge, gf, aL, aM, aN int64
	var aO, gg, gh, aP, aQ, aR, aS, gi, gj, aT, aU, p, aV, aW, aX, aY int64
	var aZ, q, a0, a1, a2, a3, a4, r, a5, a6, a7, a8, a9, s, ba, bb int64
	var bc, bd int64
	var gk, gl, be, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz float64
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO float64
	_ = bi
	bf = m.G0
	b = bf - 4784
	m.G0 = b
	if 33030144 <= uint32(b+2736) {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bg-(b+2736)) < 131073 {
		goto b
	}
	Fn8678(m, b+2736)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c
	bi = 0
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	e = Fn10114(m, l1, 24)
	a = m.M
	bj = Fn10113(m, f+3478, e)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + g
	bk = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(bk)
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = base.F64_convert_i32_u(bj)
	Fn10056(m, e)
	a = m.M
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cZ
	B = 2
	Fn9120(m, b+2704, B)
	a = m.M
	gk = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	i = g + base.I32_trunc_sat_f64_u(gk)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bl)
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	if C != 0 {
		goto d
	}
	bm = Fn10115(m, 454024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(bm)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = L
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c2
	Fn9394(m, b+2128, b+1792, 2268960, b+1776)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
e:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = N
	O = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = O
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = N
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c6
	Fn9304(m, b+2128, b+1760, b+1744, b+1728)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c7
	gl = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = gl
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp == 0 {
		goto f
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = db
	Fn9166(m, b+2128, b+1712, 97696, b+1696, 4041672, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dd
	br = Fn10113(m, f+3470, 0)
	a = m.M
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(br)
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = P
	Fn9166(m, b+2720, b+1680, 97912, b+1664, 4041816, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn10113(m, f+3465, e)
	a = m.M
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(bt)
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = Q
	Fn9166(m, b+2128, b+1648, 98096, b+1632, 4042248, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dl
	bv = Fn10113(m, f+3474, e)
	a = m.M
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(bv)
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = R
	Fn9166(m, b+2128, b+1616, 98672, b+1600, 4042320, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dq
	bx = Fn10113(m, f+3481, e)
	a = m.M
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(bx)
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = S
	Fn9166(m, b+2128, b+1584, 98904, b+1568, 4043256, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dv
	bz = Fn10113(m, f+3467, e)
	a = m.M
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(bz)
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = T
	Fn9166(m, b+2128, b+1552, 99456, b+1536, 4043544, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = k
	bB = Fn10113(m, f+3480, e)
	a = m.M
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(bB)
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = U
	Fn9166(m, b+2560, b+1520, 98552, b+1504, 4043616, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+2600))
	if bD == 0 {
		goto g
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dF
	Fn9166(m, b+2544, b+1488, 97848, b+1472, 4043688, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+2616))
	if bF == 0 {
		goto h
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dJ
	Fn9166(m, b+2528, b+1456, 98528, b+1440, 4043760, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+2712))
	if bH == 0 {
		goto i
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dN
	Fn9166(m, b+2512, b+1424, 98968, b+1408, 4043832, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+2728))
	if bJ == 0 {
		goto j
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dR
	Fn9166(m, b+2496, b+1392, 98992, b+1376, 4043904, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dT
	bL = Fn10113(m, f+3457, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 6
	be = base.F64_convert_i32_u(bL)
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = be
	D = 2
	Fn9120(m, b+2608, D)
	a = m.M
	gm = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	h = g + base.I32_trunc_sat_f64_u(gm)
	bM = 1538
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(bM)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = be
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if E != 0 {
		goto k
	}
	bN = Fn10115(m, 454088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(bN)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = V
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dW
	Fn9394(m, b+2128, b+1360, 2269104, b+1344)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
l:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = W
	X = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = X
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = W
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d0
	Fn9304(m, b+2128, b+1328, b+1312, b+1296)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn10113(m, f+3466, e)
	a = m.M
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(bQ)
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Y
	Fn9166(m, b+2128, b+1280, 98120, b+1264, 4044264, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d5
	bS = Fn10113(m, f+3462, e)
	a = m.M
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(bS)
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Z
	Fn9166(m, b+2128, b+1248, 102288, b+1232, 4044552, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ea
	bU = Fn10113(m, f+3475, e)
	a = m.M
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(bU)
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aa
	Fn9166(m, b+2128, b+1216, 102312, b+1200, 4044624, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ef
	bW = Fn10113(m, f+3473, e)
	a = m.M
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(bW)
	eg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ab
	Fn9166(m, b+2128, b+1184, 102032, b+1168, 4044696, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ek
	bY = Fn10113(m, f+3477, e)
	a = m.M
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(bY)
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ac
	Fn9166(m, b+2128, b+1152, 101912, b+1136, 4044768, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ep
	b0 = Fn10113(m, f+3469, 0)
	a = m.M
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(b0)
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ad
	Fn9166(m, b+2128, b+1120, 102344, b+1104, 4044912, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eu
	b2 = Fn10113(m, f+3476, e)
	a = m.M
	ae = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(b2)
	ev = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ae
	Fn9166(m, b+2128, b+1088, 102264, b+1072, 4044984, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ez
	b4 = Fn10113(m, f+3479, e)
	a = m.M
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(b4)
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = af
	Fn9166(m, b+2128, b+1056, 104008, b+1040, 4045056, 1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eE
	b6 = Fn10113(m, f+3468, 0)
	a = m.M
	ag = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(b6)
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ag
	Fn9166(m, b+2128, b+1024, 102160, b+1008, 4045272, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eJ
	b8 = Fn10113(m, f+3472, e)
	a = m.M
	ah = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(b8)
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ah
	Fn9166(m, b+2128, b+992, 102240, b+976, 4045344, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eO
	ca = Fn10113(m, f+3460, 0)
	a = m.M
	ai = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(ca)
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ai
	Fn9166(m, b+2128, b+960, 102104, b+944, 4045488, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eT
	cc = Fn10113(m, f+3461, 0)
	a = m.M
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(cc)
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aj
	Fn9166(m, b+2128, b+928, 102624, b+912, 4045632, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eY
	ce = Fn10113(m, f+3482, e)
	a = m.M
	ak = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(ce)
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ak
	Fn9166(m, b+2128, b+896, 102440, b+880, 4045704, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = e3
	cg = Fn10113(m, f+3463, e)
	a = m.M
	al = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(cg)
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = al
	Fn9166(m, b+2128, b+864, 101768, b+848, 4045776, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = e8
	ci = Fn10113(m, f+3459, 0)
	a = m.M
	am = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(ci)
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	Fn9166(m, b+2128, b+832, 102184, b+816, 4045920, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fd
	ck = Fn10113(m, f+3464, e)
	a = m.M
	an = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(ck)
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = an
	Fn9166(m, b+2128, b+800, 101744, b+784, 4046064, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fi
	cm = Fn10113(m, f+3471, e)
	a = m.M
	ao = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(cm)
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ao
	Fn9166(m, b+2128, b+768, 101936, b+752, 4046208, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fn
	co = Fn10113(m, f+3458, 0)
	a = m.M
	ap = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(co)
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	Fn9166(m, b+2128, b+736, 107264, b+720, 4046424, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 37
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(F)
	G = g + F
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(G)+576)))
	gn = *(*float64)(unsafe.Add(a, uint32(G)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = gn
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aq
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	Fn9881(m, b+2192, b+704, b+688)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 37
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(H)
	I = g + H
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(I)+2368)))
	gp = *(*float64)(unsafe.Add(a, uint32(I)+2360))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ar
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fu
	Fn9881(m, b+2128, b+672, b+656)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	gq = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	as = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = gq
	if uint32(base.I32_wrap_i64(as)) < 3 {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 37
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(J)
	K = g + J
	at = int64(*(*uint8)(unsafe.Add(a, uint32(K)+2352)))
	gr = *(*float64)(unsafe.Add(a, uint32(K)+2344))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = at
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fv
	Fn9881(m, b+2128, b+640, b+624)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	gs = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	au = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = gs
	if uint32(base.I32_wrap_i64(au)) < 3 {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	t = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = t
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fw
	if t == 0 {
		goto c
	}
	if t != 7 {
		goto o
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.I32_trunc_sat_f64_u(gt) == 0 {
		goto c
	}
o:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fy
	Fn10157(m, b+2128, b+608, 126952, 4046496)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = u
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fz
	gu = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = gu
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto p
	}
	Fn10056(m, e)
	a = m.M
p:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fB
	Fn10157(m, b+2128, b+592, 126880, 4046568)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = v
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fC
	gv = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = gv
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto q
	}
	Fn10056(m, e)
	a = m.M
q:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fE
	Fn10157(m, b+2128, b+576, 126680, 4046640)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = w
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fF
	gw = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = gw
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto r
	}
	Fn10056(m, e)
	a = m.M
r:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fH
	Fn10157(m, b+2592, b+560, 126648, 4046712)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	gx = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	av = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = gx
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto s
	}
	Fn10056(m, e)
	a = m.M
s:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fJ
	Fn10157(m, b+2128, b+544, 126584, 4046784)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = x
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fK
	gy = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = gy
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto t
	}
	Fn10056(m, e)
	a = m.M
t:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fM
	Fn10157(m, b+2128, b+528, 178504, 4046856)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = y
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fN
	gz = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(d)+344)) = gz
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto u
	}
	Fn10056(m, e)
	a = m.M
u:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fP
	Fn10157(m, b+2128, b+512, 178704, 4046928)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = z
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fQ
	gA = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(d)+280)) = gA
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto v
	}
	Fn10056(m, e)
	a = m.M
v:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fS
	Fn10157(m, b+2128, b+496, 179416, 4047000)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = A
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fT
	gB = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = gB
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto w
	}
	Fn10056(m, e)
	a = m.M
w:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fV
	Fn10157(m, b+2128, b+480, 217872, 4047072)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aw
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fX
	Fn10157(m, b+2128, b+464, 183464, 4047144)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	gC = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = gC
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto x
	}
	Fn10056(m, e)
	a = m.M
x:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fZ
	Fn10157(m, b+2128, b+448, 183536, 4047216)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	gD = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	az = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = gD
	if uint32(base.I32_wrap_i64(az)) < 3 {
		goto y
	}
	Fn10056(m, e)
	a = m.M
y:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f1
	Fn10157(m, b+2128, b+432, 186240, 4047288)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	gE = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(d)+216)) = gE
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto z
	}
	Fn10056(m, e)
	a = m.M
z:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f3
	Fn10157(m, b+2128, b+416, 186504, 4047360)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	gF = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = gF
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto A
	}
	Fn10056(m, e)
	a = m.M
A:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f5
	Fn10157(m, b+2128, b+400, 188752, 4047432)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	gG = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = gG
	if uint32(base.I32_wrap_i64(aC)) < 3 {
		goto B
	}
	Fn10056(m, e)
	a = m.M
B:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f7
	Fn10157(m, b+2128, b+384, 195256, 4047504)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	gH = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+384)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(d)+376)) = gH
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto C
	}
	Fn10056(m, e)
	a = m.M
C:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f9
	Fn10157(m, b+2128, b+368, 195784, 4047576)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	gI = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = gI
	if uint32(base.I32_wrap_i64(aE)) < 3 {
		goto D
	}
	Fn10056(m, e)
	a = m.M
D:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gb
	Fn10157(m, b+2128, b+352, 196176, 4047648)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = gJ
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto E
	}
	Fn10056(m, e)
	a = m.M
E:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gd
	Fn10157(m, b+2128, b+336, 104176, 4047720)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	gK = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = gK
	if uint32(base.I32_wrap_i64(aG)) < 3 {
		goto F
	}
	Fn10056(m, e)
	a = m.M
F:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aH
	aI = 4691545334659153920
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aI
	aJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aJ
	aK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aK
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	Fn9183(m, b+2128, b+320, b+304, b+288, 1111795169)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aL = 4691545334659153920
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aM
	aN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aN
	aO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gh
	Fn9183(m, b+2128, b+272, b+256, b+240, 1111795169)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aP = 4691545334659153920
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aQ
	aR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aR
	aS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gj
	Fn9183(m, b+2128, b+224, b+208, b+192, 1111795169)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aU
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = p
	aV = 4691545609537060864
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	Fn9870(m, b+2128, b+176, b+160, b+144)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	gL = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(aX)
	*(*float64)(unsafe.Add(a, uint32(d)+296)) = gL
	if uint32(base.I32_wrap_i64(aX)) < 3 {
		goto G
	}
	Fn10056(m, e)
	a = m.M
G:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aZ
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = q
	a0 = 4691545884414967808
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	Fn9870(m, b+2128, b+128, b+112, b+96)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	gM = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(d)+264)) = gM
	if uint32(base.I32_wrap_i64(a2)) < 3 {
		goto H
	}
	Fn10056(m, e)
	a = m.M
H:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a4
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = r
	a5 = 4691546159292874752
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	Fn9870(m, b+2128, b+80, b+64, b+48)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	gN = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(a7)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = gN
	if uint32(base.I32_wrap_i64(a7)) < 3 {
		goto I
	}
	Fn10056(m, e)
	a = m.M
I:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a9
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = s
	ba = 4691546571609735168
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	Fn9870(m, b+2128, b+32, b+16, b)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(bc)
	*(*float64)(unsafe.Add(a, uint32(d)+360)) = gO
	if uint32(base.I32_wrap_i64(bc)) < 3 {
		goto J
	}
	Fn10056(m, e)
	a = m.M
J:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	m.G0 = b + 4784
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(C)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(E)
	goto l
}
func Fn2748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var cg, a, ch, ci, d, g, c, h, cj, ck, cl, cm, i, cn, co, cp int32
	var cq, f, cr, e, j, cs, ct, cu, cv, cw, k, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg int32
	var l, n, eh, o, ei, ej, p, q, ek, el, em, en, eo, ep, eq, er int64
	var r, es, et, eu, ev, ew, ex, s, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, t, u, eI, eJ, eK, eL, v, w, x, eM, eN, eO, y, z int64
	var A, eP, eQ, eR, B, C, D, eS, eT, eU, E, F, G, eV, eW, eX int64
	var H, I, J, eY, eZ, e0, K, L, N, e1, e2, e3, O, P, Q, e4 int64
	var e5, e6, R, S, T, e7, e8, e9, U, V, W, fa, fb, fc, X, Y int64
	var Z, fd, fe, ff, aa, ab, ac, fg, fh, fi, ad, ae, af, fj, fk, fl int64
	var ag, ah, ai, fm, fn, fo, aj, ak, al, fp, fq, fr, am, an, ao, fs int64
	var ft, fu, ap, aq, ar, fv, fw, fx, as, at, au, fy, fz, fA, av, aw int64
	var ax, fB, fC, fD, ay, az, aA, fE, fF, fG, aB, aC, aD, fH, fI, fJ int64
	var aE, aF, aG, fK, fL, fM, aH, aI, aJ, fN, fO, fP, aK, aL, aM, fQ int64
	var fR, fS, aN, aO, aP, fT, fU, fV, aQ, aR, aS, fW, fX, fY, aT, aU int64
	var aV, fZ, f0, f1, aW, aX, aY, f2, f3, f4, aZ, a0, a1, f5, f6, f7 int64
	var a2, a3, a4, f8, f9, ga, a5, a6, a7, gb, gc, gd, a8, a9, ba, ge int64
	var gf, gg, bb, bc, bd, gh, gi, gj, be, bf, bg, gk, gl, gm, bh, bi int64
	var bj, gn, gp, gq, bk, bl, bm, gr, gs, gt, bn, bo, bp, gu, gv, gw int64
	var bq, br, bs, gx, gy, gz, bt, bu, bv, gA, gB, gC, bw, bx, by, gD int64
	var gE, gF, bz, bA, bB, gG, gH, gI, bC, bD, bE, gJ, gK, gL, bF, bG int64
	var bH, gM, gN, gO, bI, bJ, bK, gP, gQ, gR, bL, bM, bN, gS, gT, gU int64
	var bO, bP, bQ, gV, gW, gX, bR, bS, bT, gY, gZ, g0, bU, bV, bW, g1 int64
	var g2, g3, bX, bY, bZ, g4, g5, g6, b0, b1, b2, g7, g8, g9, b3, b4 int64
	var b5, ha, hb, hc, b6, b7, b8, hd, he, hf int64
	var b9, ca, cb, hg, cc, cd, ce, cf float64
	_ = cj
	cg = m.G0
	a = cg - 6496
	m.G0 = a
	if 33030144 <= uint32(a+4448) {
		goto e
	}
	ch = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ch-(a+4448)) < 131073 {
		goto e
	}
	Fn8678(m, a+4448)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
e:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = l
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = l
	d = Fn10114(m, l1, 1)
	b = m.M
	g = 0
	c = *(*int32)(unsafe.Add(b, _consts[5]))
	h = c + 8618
	cj = Fn10113(m, h, g)
	b = m.M
	ck = Fn10113(m, h, g)
	b = m.M
	n = 6
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	b9 = base.F64_convert_i32_u(ck)
	*(*float64)(unsafe.Add(b, uint32(l0))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = n
	eh = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = eh
	Fn10157(m, a+4432, a+2688, 376, 2959080)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(b, _consts[1]))
	i = d + cm
	cn = 6
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(cn)
	*(*float64)(unsafe.Add(b, uint32(i)+8)) = b9
	Fn10056(m, d)
	b = m.M
	co = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if co != 7 {
		goto f
	}
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(o+-1) {
		goto k
	}
	ca = *(*float64)(unsafe.Add(b, uint32(l2)))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) != 1 {
		goto b
	}
f:
	em = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = em
	en = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = en
	f = a + 2656
	cr = m.G0
	e = cr - 48
	m.G0 = e
	j = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if j == 6 {
		goto l
	}
	if j != 33 {
		goto m
	}
	eo = *(*int64)(unsafe.Add(b, uint32(f)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = ep
	Fn8721(m, e+32, e+16)
	b = m.M
	eq = *(*int64)(unsafe.Add(b, uint32(e)+40))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(e)+32))
	*(*int64)(unsafe.Add(b, uint32(e))) = er
	Fn8779(m, a+4368, e)
	b = m.M
g:
	m.G0 = e + 48
	r = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if 1 < uint64(r+-1) {
		goto n
	}
	cc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243928)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	Fn10017(m, 42, 243984)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = t
	u = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = u
	eI = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = t
	eK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = eL
	Fn9136(m, a+4384, a+2480, a+2464, a+2448, 0)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn10113(m, c+1346, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = base.F64_convert_i32_u(cB)
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = v
	w = 4687625163389272064
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = x
	eM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = eO
	Fn9430(m, a+4384, a+2432, a+2416, a+2400)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = Fn10113(m, c+1347, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = base.F64_convert_i32_u(cD)
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = y
	z = 4687626262900899840
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = z
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = A
	eP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = eR
	Fn9430(m, a+4384, a+2384, a+2368, a+2352)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = Fn10113(m, c+1348, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = base.F64_convert_i32_u(cF)
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = B
	C = 4687629561435783168
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = D
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = eU
	Fn9430(m, a+4384, a+2336, a+2320, a+2304)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn10113(m, c+1349, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = base.F64_convert_i32_u(cH)
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = E
	F = 4687630386069504000
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = G
	eV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = eX
	Fn9430(m, a+4384, a+2288, a+2272, a+2256)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = Fn10113(m, c+1350, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_convert_i32_u(cJ)
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = H
	I = 4687627087534620672
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = J
	eY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = e0
	Fn9430(m, a+4384, a+2240, a+2224, a+2208)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = Fn10113(m, c+1351, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = base.F64_convert_i32_u(cL)
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = K
	L = 4687632310214852608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = L
	N = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = N
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = e3
	Fn9430(m, a+4384, a+2192, a+2176, a+2160)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = Fn10113(m, c+1352, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = base.F64_convert_i32_u(cN)
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = O
	P = 4687633134848573440
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = Q
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = e6
	Fn9430(m, a+4384, a+2144, a+2128, a+2112)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn10113(m, c+1353, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = base.F64_convert_i32_u(cP)
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = R
	S = 4687633959482294272
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = T
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = e9
	Fn9430(m, a+4384, a+2096, a+2080, a+2064)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = Fn10113(m, c+1354, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+4048)) = base.F64_convert_i32_u(cR)
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = U
	V = 4687634784116015104
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = W
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fc
	Fn9430(m, a+4384, a+2048, a+2032, a+2016)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn10113(m, c+1355, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+4016)) = base.F64_convert_i32_u(cT)
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = X
	Y = 4687635608749735936
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = Y
	Z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = Z
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ff
	Fn9430(m, a+4384, a+2000, a+1984, a+1968)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = Fn10113(m, c+1356, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = base.F64_convert_i32_u(cV)
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = aa
	ab = 4687638907284619264
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ac
	fg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fi
	Fn9430(m, a+4384, a+1952, a+1936, a+1920)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = Fn10113(m, c+1357, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(cX)
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = ad
	ae = 4687641106307874816
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = ae
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = af
	fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fl
	Fn9430(m, a+4384, a+1904, a+1888, a+1872)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = Fn10113(m, c+1358, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = base.F64_convert_i32_u(cZ)
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = ag
	ah = 4687642480697409536
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ai
	fm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fo
	Fn9430(m, a+4384, a+1856, a+1840, a+1824)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = Fn10113(m, c+1359, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3888)) = base.F64_convert_i32_u(c1)
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = aj
	ak = 4687644129964851200
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = ak
	al = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = al
	fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = fr
	Fn9430(m, a+4384, a+1808, a+1792, a+1776)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = Fn10113(m, c+1360, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3856)) = base.F64_convert_i32_u(c3)
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = am
	an = 4687644679720665088
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = an
	ao = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ao
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fu
	Fn9430(m, a+4384, a+1760, a+1744, a+1728)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = Fn10113(m, c+1361, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3824)) = base.F64_convert_i32_u(c5)
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = ap
	aq = 4687645504354385920
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = aq
	ar = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ar
	fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = fx
	Fn9430(m, a+4384, a+1712, a+1696, a+1680)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = Fn10113(m, c+1362, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_convert_i32_u(c7)
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = as
	at = 4687646603866013696
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = au
	fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = fA
	Fn9430(m, a+4384, a+1664, a+1648, a+1632)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = Fn10113(m, c+1363, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3760)) = base.F64_convert_i32_u(c9)
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = av
	aw = 4687648253133455360
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = aw
	ax = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ax
	fB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fD
	Fn9430(m, a+4384, a+1616, a+1600, a+1584)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = Fn10113(m, c+1365, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = base.F64_convert_i32_u(db)
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = ay
	az = 4687649077767176192
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = az
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aA
	fE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = fG
	Fn9430(m, a+4384, a+1568, a+1552, a+1536)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = Fn10113(m, c+1366, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = base.F64_convert_i32_u(dd)
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = aB
	aC = 4687652101424152576
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = aC
	aD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aD
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = fJ
	Fn9430(m, a+4384, a+1520, a+1504, a+1488)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = Fn10113(m, c+1367, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = base.F64_convert_i32_u(df)
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aE
	aF = 4682074553814351872
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aG
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = fM
	Fn9430(m, a+4384, a+1472, a+1456, a+1440)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = Fn10113(m, c+1368, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = base.F64_convert_i32_u(dh)
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = aH
	aI = 4687653750691594240
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = aI
	aJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aJ
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = fP
	Fn9430(m, a+4384, a+1424, a+1408, a+1392)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = Fn10113(m, c+1369, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = base.F64_convert_i32_u(dj)
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = aK
	aL = 4687631760459038720
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = aL
	aM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aM
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fS
	Fn9430(m, a+4384, a+1376, a+1360, a+1344)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = Fn10113(m, c+1370, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = base.F64_convert_i32_u(dl)
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = aN
	aO = 4687655399959035904
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = aO
	aP = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aP
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = fV
	Fn9430(m, a+4384, a+1328, a+1312, a+1296)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = Fn10113(m, c+1371, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3536)) = base.F64_convert_i32_u(dn)
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = aQ
	aR = 4687656224592756736
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = aR
	aS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aS
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fY
	Fn9430(m, a+4384, a+1280, a+1264, a+1248)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = Fn10113(m, c+1372, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = base.F64_convert_i32_u(dp)
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = aT
	aU = 4687659798005547008
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = aU
	aV = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aV
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = f1
	Fn9430(m, a+4384, a+1232, a+1216, a+1200)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = Fn10113(m, c+1373, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3472)) = base.F64_convert_i32_u(dr)
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = aW
	aX = 4687660622639267840
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = aX
	aY = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aY
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = f4
	Fn9430(m, a+4384, a+1184, a+1168, a+1152)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = Fn10113(m, c+1374, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3440)) = base.F64_convert_i32_u(dt)
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = aZ
	a0 = 4687662271906709504
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = a1
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = f7
	Fn9430(m, a+4384, a+1136, a+1120, a+1104)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = Fn10113(m, c+1375, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = base.F64_convert_i32_u(dv)
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = a2
	a3 = 4687663371418337280
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = a3
	a4 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = a4
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ga
	Fn9430(m, a+4384, a+1088, a+1072, a+1056)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = Fn10113(m, c+1376, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3376)) = base.F64_convert_i32_u(dx)
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = a5
	a6 = 4687667494586941440
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = a6
	a7 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = a7
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = gd
	Fn9430(m, a+4384, a+1040, a+1024, a+1008)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = Fn10113(m, c+1377, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3344)) = base.F64_convert_i32_u(dz)
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = a8
	a9 = 4687668319220662272
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = a9
	ba = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ba
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = gg
	Fn9430(m, a+4384, a+992, a+976, a+960)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = Fn10113(m, c+1378, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3312)) = base.F64_convert_i32_u(dB)
	bb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = bb
	bc = 4687669143854383104
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = bc
	bd = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bd
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = gj
	Fn9430(m, a+4384, a+944, a+928, a+912)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = Fn10113(m, c+1379, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = base.F64_convert_i32_u(dD)
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = be
	bf = 4687669693610196992
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = bf
	bg = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bg
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = gm
	Fn9430(m, a+4384, a+896, a+880, a+864)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = Fn10113(m, c+1380, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = base.F64_convert_i32_u(dF)
	bh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = bh
	bi = 4687670243366010880
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = bi
	bj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bj
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = gq
	Fn9430(m, a+4384, a+848, a+832, a+816)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = Fn10113(m, c+1381, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_convert_i32_u(dH)
	bk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = bk
	bl = 4687672167511359488
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = bl
	bm = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bm
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = gt
	Fn9430(m, a+4384, a+800, a+784, a+768)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = Fn10113(m, c+1382, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = base.F64_convert_i32_u(dJ)
	bn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bn
	bo = 4687674091656708096
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = bo
	bp = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bp
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = gw
	Fn9430(m, a+4384, a+752, a+736, a+720)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = Fn10113(m, c+1383, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = base.F64_convert_i32_u(dL)
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bq
	br = 4687674916290428928
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = br
	bs = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bs
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gz
	Fn9430(m, a+4384, a+704, a+688, a+672)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = Fn10113(m, c+1384, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = base.F64_convert_i32_u(dN)
	bt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bt
	bu = 4687676015802056704
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bu
	bv = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bv
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = gC
	Fn9430(m, a+4384, a+656, a+640, a+624)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = Fn10113(m, c+1385, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = base.F64_convert_i32_u(dP)
	bw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = bw
	bx = 4687678764581126144
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bx
	by = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = by
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gF
	Fn9430(m, a+4384, a+608, a+592, a+576)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = Fn10113(m, c+1386, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = base.F64_convert_i32_u(dR)
	bz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bz
	bA = 4687680413848567808
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bA
	bB = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bB
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gI
	Fn9430(m, a+4384, a+560, a+544, a+528)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = Fn10113(m, c+1387, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = base.F64_convert_i32_u(dT)
	bC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bC
	bD = 4682056411872493568
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = bD
	bE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bE
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gL
	Fn9430(m, a+4384, a+512, a+496, a+480)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = Fn10113(m, c+1388, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = base.F64_convert_i32_u(dV)
	bF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bF
	bG = 4687680963604381696
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bG
	bH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bH
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gO
	Fn9430(m, a+4384, a+464, a+448, a+432)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = Fn10113(m, c+1389, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = base.F64_convert_i32_u(dX)
	bI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bI
	bJ = 4682037170419007488
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bJ
	bK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bK
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gR
	Fn9430(m, a+4384, a+416, a+400, a+384)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = Fn10113(m, c+1390, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = base.F64_convert_i32_u(dZ)
	bL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bL
	bM = 4682033871884124160
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bM
	bN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bN
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gU
	Fn9430(m, a+4384, a+368, a+352, a+336)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = Fn10113(m, c+1391, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = base.F64_convert_i32_u(d1)
	bO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bO
	bP = 4687639731918340096
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bP
	bQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bQ
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gX
	Fn9430(m, a+4384, a+320, a+304, a+288)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = Fn10113(m, c+1392, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = base.F64_convert_i32_u(d3)
	bR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bR
	bS = 4687682063116009472
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bS
	bT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bT
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g0
	Fn9430(m, a+4384, a+272, a+256, a+240)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = Fn10113(m, c+1393, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = base.F64_convert_i32_u(d5)
	bU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bU
	bV = 4687682887749730304
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bV
	bW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bW
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g3
	Fn9430(m, a+4384, a+224, a+208, a+192)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = Fn10113(m, c+1394, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = base.F64_convert_i32_u(d7)
	bX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bX
	bY = 4687637532895084544
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bY
	bZ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bZ
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = g6
	Fn9430(m, a+4384, a+176, a+160, a+144)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = Fn10113(m, c+1395, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = base.F64_convert_i32_u(d9)
	b0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = b0
	b1 = 4687658423616012288
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = b1
	b2 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = b2
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g9
	Fn9430(m, a+4384, a+128, a+112, a+96)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = Fn10113(m, c+1396, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = base.F64_convert_i32_u(eb)
	b3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = b3
	b4 = 4687677939947405312
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = b4
	b5 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = b5
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hc
	Fn9430(m, a+4384, a+80, a+64, a+48)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = Fn10113(m, c+1397, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_convert_i32_u(ed)
	b6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = b6
	b7 = 4687683712383451136
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = b7
	b8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b8
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a))) = hf
	Fn9430(m, a+4384, a+32, a+16, a)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.G0 = a + 6496
	return
b:
	p = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = p
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = q
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = p
	Fn9306(m, a+4384, a+2512, a+2496)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto j
k:
	if o == 0 {
		goto b
	}
	ei = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = ej
	cp = Fn10003(m, a+2672)
	b = m.M
	if cp != 0 {
		goto f
	}
	goto b
l:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = 2
	cs = *(*int32)(unsafe.Add(b, _consts[1]))
	hg = *(*float64)(unsafe.Add(b, uint32(f)))
	ct = *(*int32)(unsafe.Add(b, uint32(cs+base.I32_trunc_sat_f64_u(hg))))
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ct)+uint32(_consts[11]))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = base.F64_convert_i32_u(int32(uint32(cu)>>4) & 1)
	goto g
m:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = 0
	goto g
h:
	eu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = ev
	Fn10157(m, a+4416, a+2624, 376, 2959152)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = 2
	k = *(*int32)(unsafe.Add(b, uint32(a+2608)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = base.F64_convert_i32_u(base.B2i32(5 < k) & base.B2i32(k&-129 != 67))
	s = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	if 1 < uint64(s+-1) {
		goto o
	}
	ce = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto d
	}
	goto c
n:
	if r == 0 {
		goto i
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = et
	cv = Fn10003(m, a+2640)
	b = m.M
	if cv == 0 {
		goto i
	}
	goto h
d:
	eA = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = eD
	Fn9306(m, a+4384, a+2576, a+2560)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = eH
	Fn9306(m, a+4384, a+2544, a+2528)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto j
o:
	if s == 0 {
		goto c
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ez
	cx = Fn10003(m, a+2592)
	b = m.M
	if cx == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn2809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cy, b, cz, cA, at, c, e, cB, f, K, cC, au, av, aw, cD, cE int32
	var cF, cG, cH, ax, g, cI, h, L, cJ, ay, az, aA, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, aB, i, cS, j, N, cT, aC, aD, aE, cU, cV, k int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var aF, l, dc, n, O, dd, aG, aH, aI, de, df, aJ, o, dg, p, P int32
	var dh, aK, aL, aM, di, dj, dk, aN, q, dl, r, Q, dm, aO, aP, aQ int32
	var dn, do, aR, s, dp, t, R, dq, aS, aT, aU, dr, ds, dt, du, dv int32
	var aV, u, dw, v, S, dx, aW, aX, aY, dy, dz, dA, dB, aZ, w, dC int32
	var x, T, dD, a0, a1, a2, dE, dF, a3, y, dG, z, U, dH, a4, a5 int32
	var a6, dI, dJ, dK, dL, dM, a7, A, dN, B, V, dO, a8, a9, ba, dP int32
	var dQ, bb, C, dR, D, W, dS, bc, bd, be, dT, dU, bf, E, dV, F int32
	var X, dW, bg, bh, bi, dX, dY, bj, G, dZ, H, Y, d0, bk, bl, bm int32
	var d1, d2, d3, bn, I, d4, J, Z, d5, bo, bp, bq, d6, d7, d8 int32
	var d, d9, ea, eb, ec, ed, ee, br, bs, ef, eg, eh, ei, ej, ek, el int64
	var em, en, eo, bt, ep, eq, er, es, et, eu, bu, bv, bw, ev, ew, ex int64
	var ey, ez, eA, aa, eB, eC, eD, ab, eE, bx, eF, eG, eH, eI, ac, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, ad, ae, eS, eT, eU, eV, by, eW int64
	var bz, eX, eY, eZ, bA, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, bB, fA, bC, fB, fC, fD, bD int64
	var fE, fF, fG, fH, bE, bF, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var bG, bH, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, ga, gb, af, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var ag, ah, bI, bJ, gl, gm, gn, gp, gq, gr, gs, gt, bK, bL, gu, gv int64
	var bM, bN, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, ai, aj, bO, bP int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, bQ, bR, gO, gP, bS, bT, gQ, gR int64
	var gS, gT, gU, gV, ak, gW, gX, gY, gZ, g0, g1, g2, g3, g4, al, am int64
	var bU, bV, g5, g6, g7, g8, an, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var ao, ap, bW, bX, hi, hj, hk, hl, hm, hn, ho, hp, bY, bZ, hq, hr int64
	var b0, b1, hs, ht, hu, hv, hw, hx, aq, hy, hz, hA, hB, hC, hD, hE int64
	var b2, b3, hF, hG, hH, hI, hJ, hK, hL, hM, ar, as, b4, b5, hN, hO int64
	var hP, hQ, hR, hS, b6, b7, hT, hU, hV, hW, hX, hY, hZ, h0, b8, b9 int64
	var h1, h2, ca, cb, h3, h4, h5, h6, h7, h8, h9, ia, cc, cd, ib, ic int64
	var id, ie, ce int64
	var ig, ih, cf, cg, ii, ij, ch, ci, ik, il, cj, ck, im, in, cl, io float64
	var cm, cn, ip, co, cp, cq, cr, iq, ir, is, it, iu, iv, iw, ix, cs float64
	var ct, iy, iz, cu, cv, iA, iB, iC, iD, cw, cx, iE, iF, iG, iH, iI float64
	var iJ, iK, iL, iM, iN float64
	cy = m.G0
	b = cy - 4032
	m.G0 = b
	if 33030144 <= uint32(b+1984) {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cz-(b+1984)) < 131073 {
		goto i
	}
	Fn8678(m, b+1984)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ea
	at = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ig = *(*float64)(unsafe.Add(a, uint32(l3)))
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eb == 7 {
		goto J
	}
	e = at
K:
	if e == 0 {
		f = at
		goto L
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = cB
L:
	if f == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[51])))
	if int32(uint32(K)>>16) != f {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	au = c + cC
	av = K & 65535
	aw = av << 3
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ec
	ih = *(*float64)(unsafe.Add(a, uint32(au+aw+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = ih
M:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = br
	ef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eg
	Fn10157(m, b+1920, b+1696, 136208, 3963768)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	el = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ej
	Fn9870(m, b+1840, b+1680, b+1664, b+1648)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eo
	Fn10157(m, b+1968, b+1632, 124360, 3963840)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(bt+-1) {
		goto N
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) != 1 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 37
	cl = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = cl
	k = c + l1
	by = int64(*(*uint8)(unsafe.Add(a, uint32(k)+80)))
	io = *(*float64)(unsafe.Add(a, uint32(k)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = by
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eW
	Fn10157(m, b+1840, b+1408, 445456, 3964416)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bz
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eX
	if base.I32_wrap_i64(bz) != 6 {
		goto O
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eZ
	Fn8778(m, b+1824, b+1312)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(bA+-1) {
		goto P
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto k
	}
l:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fv
	Fn9870(m, b+1840, b+1200, b+1184, b+1168)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fx
Q:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fz
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = cl
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(k)+96)))
	ip = *(*float64)(unsafe.Add(a, uint32(k)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bB
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fA
	Fn10157(m, b+1840, b+1152, 448152, 3964560)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bC
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fB
	if base.I32_wrap_i64(bC) != 6 {
		goto S
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fD
	Fn8778(m, b+1808, b+1056)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(bD+-1) {
		goto T
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto m
	}
n:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f5
	Fn9870(m, b+1840, b+944, b+928, b+912)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f7
U:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f9
V:
	ga = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gb
	Fn10157(m, b+1840, b+896, 130528, 3964704)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = af
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gc
	if 1 < uint64(af+-1) {
		goto W
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto o
	}
p:
	gI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gJ
	aR = 0
	iw = *(*float64)(unsafe.Add(a, uint32(l3)))
	gK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gK == 7 {
		goto X
	}
	s = aR
Y:
	if s == 0 {
		t = aR
		goto Z
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = dp
Z:
	if t == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[52])))
	if int32(uint32(R)>>16) != t {
		goto q
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aS = c + dq
	aT = R & 65535
	aU = aT << 3
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gL
	ix = *(*float64)(unsafe.Add(a, uint32(aS+aU+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = ix
aa:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bQ
	gO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gP
	Fn10157(m, b+1840, b+640, 130592, 3965136)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bT
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gS
	Fn9870(m, b+1840, b+624, b+608, b+592)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
ab:
	gU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gV
	Fn10157(m, b+1840, b+576, 128088, 3965208)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ak
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gW
	if 1 < uint64(ak+-1) {
		goto ac
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto r
	}
d:
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g8
	Fn10157(m, b+1840, b+480, 143928, 3965352)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = an
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g9
	if 1 < uint64(an+-1) {
		goto ad
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto s
	}
e:
	hk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hl
	a3 = 0
	iC = *(*float64)(unsafe.Add(a, uint32(l3)))
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hm == 7 {
		goto ae
	}
	y = a3
af:
	if y == 0 {
		z = a3
		goto ag
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dG
ag:
	if z == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[53])))
	if int32(uint32(U)>>16) != z {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	a4 = c + dH
	a5 = U & 65535
	a6 = a5 << 3
	hn = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hn
	iD = *(*float64)(unsafe.Add(a, uint32(a4+a6+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = iD
ah:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bY
	hq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hr
	Fn10157(m, b+1840, b+368, 127912, 3965568)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = b1
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hu
	Fn9870(m, b+1840, b+352, b+336, b+320)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hx
	Fn10157(m, b+1840, b+304, 3152, 3965640)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aq
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hy
	if 1 < uint64(aq+-1) {
		goto ai
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) == 1 {
		goto u
	}
f:
	bn = 0
	iM = *(*float64)(unsafe.Add(a, uint32(l3)))
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if h7 == 7 {
		goto aj
	}
	I = bn
ak:
	if I == 0 {
		J = bn
		goto al
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = d4
al:
	if J == 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[54])))
	if int32(uint32(Z)>>16) != J {
		goto v
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bo = c + d5
	bp = Z & 65535
	bq = bp << 3
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = h8
	iN = *(*float64)(unsafe.Add(a, uint32(bo+bq+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = iN
am:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cc
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ic
	Fn9881(m, b+1840, b+16, b)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d8 == 0 {
		goto an
	}
	id = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ie
ao:
	m.G0 = b + 4032
	return
a:
	return
J:
	e = base.I32_trunc_sat_f64_u(ig)
	goto K
j:
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ee
	Fn9162(m, b+1840, b+1712, 444960, 3963696)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto M
c:
	ax = 0
	ii = *(*float64)(unsafe.Add(a, uint32(l3)))
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if er == 7 {
		goto ap
	}
	g = ax
aq:
	if g == 0 {
		h = ax
		goto ar
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = cI
ar:
	if h == 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[55])))
	if int32(uint32(L)>>16) != h {
		goto w
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ay = c + cJ
	az = L & 65535
	aA = az << 3
	es = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = es
	ij = *(*float64)(unsafe.Add(a, uint32(ay+aA+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = ij
as:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bu
	Fn10157(m, b+1936, b+1584, 445024, 3963984)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(bw+-1) {
		goto at
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	ci = float64(0)
	if base.F64_gt(ch, ci)|base.F64_lt(ch, ci) != 1 {
		goto g
	}
	goto b
N:
	if bt == 0 {
		goto c
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eq
	cH = Fn10003(m, b+1616)
	a = m.M
	if cH != 0 {
		goto b
	}
	goto c
ap:
	g = base.I32_trunc_sat_f64_u(ii)
	goto aq
w:
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eu
	Fn9162(m, b+1840, b+1600, 444352, 3963912)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto as
g:
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ey
	Fn10157(m, b+1952, b+1552, 130592, 3964056)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eA
	Fn10157(m, b+1840, b+1536, 128032, 3964128)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aa
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eB
	if aa == 0 {
		goto h
	}
	if aa != 7 {
		goto au
	}
	ik = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(ik) == 0 {
		goto h
	}
au:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eD
	Fn10157(m, b+1840, b+1520, 128040, 3964200)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ab
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eE
	if ab == 0 {
		goto h
	}
	if ab != 7 {
		goto x
	}
	il = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if base.I32_trunc_sat_f64_u(il) != 0 {
		goto x
	}
h:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bx
av:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ac
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eJ
	if 1 < uint64(ac+-1) {
		goto aw
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto y
	}
	goto b
at:
	if bw == 0 {
		goto g
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ew
	cM = Fn10003(m, b+1568)
	a = m.M
	if cM != 0 {
		goto b
	}
	goto g
x:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eG
	Fn10157(m, b+1888, b+1504, 222232, 3964272)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eI
	goto av
y:
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eN
	aB = 0
	im = *(*float64)(unsafe.Add(a, uint32(l3)))
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eO == 7 {
		goto ax
	}
	i = aB
ay:
	if i == 0 {
		j = aB
		goto az
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = cS
az:
	if j == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[56])))
	if int32(uint32(N)>>16) != j {
		goto z
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aC = c + cT
	aD = N & 65535
	aE = aD << 3
	eP = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eP
	in = *(*float64)(unsafe.Add(a, uint32(aC+aE+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = in
aA:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ad
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eV
	Fn9870(m, b+1840, b+1456, b+1440, b+1424)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
aw:
	if ac == 0 {
		goto b
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eL
	cR = Fn10003(m, b+1488)
	a = m.M
	if cR == 0 {
		goto b
	}
	goto y
ax:
	i = base.I32_trunc_sat_f64_u(im)
	goto ay
z:
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eR
	Fn9162(m, b+1840, b+1472, 448272, 3964344)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto aA
O:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ff
	Fn10157(m, b+1856, b+1392, 96720, 6225432)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fn
	Fn9876(m, b+1840, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fp
	goto R
k:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e3
	Fn10157(m, b+1872, b+1280, 96720, 3964488)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fb
	Fn9876(m, b+1840, b+1264, b+1248, b+1232, b+1216)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fd
	goto Q
P:
	if bA == 0 {
		goto l
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e1
	cX = Fn10003(m, b+1296)
	a = m.M
	if cX == 0 {
		goto l
	}
	goto k
S:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fR
	Fn10157(m, b+1840, b+1136, 96720, 6225504)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bH
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bG
	fU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fX
	Fn9876(m, b+1840, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fZ
	goto V
m:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fH
	Fn10157(m, b+1840, b+1024, 96720, 3964632)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bF
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bE
	fK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fN
	Fn9876(m, b+1840, b+1008, b+992, b+976, b+960)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fP
	goto U
T:
	if bD == 0 {
		goto n
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fF
	c4 = Fn10003(m, b+1040)
	a = m.M
	if c4 == 0 {
		goto n
	}
	goto m
o:
	gf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gg
	aF = 0
	iq = *(*float64)(unsafe.Add(a, uint32(l3)))
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gh == 7 {
		goto aB
	}
	l = aF
aC:
	if l == 0 {
		n = aF
		goto aD
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = dc
aD:
	if n == 0 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[57])))
	if int32(uint32(O)>>16) != n {
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aG = c + dd
	aH = O & 65535
	aI = aH << 3
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gi
	ir = *(*float64)(unsafe.Add(a, uint32(aG+aI+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = ir
aE:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ag
	bI = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bI
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ah
	gl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bI
	Fn9870(m, b+1840, b+848, b+832, b+816)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gp
	aJ = 0
	is = *(*float64)(unsafe.Add(a, uint32(l3)))
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gq == 7 {
		goto aF
	}
	o = aJ
aG:
	if o == 0 {
		p = aJ
		goto aH
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = dg
aH:
	if p == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[58])))
	if int32(uint32(P)>>16) != p {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aK = c + dh
	aL = P & 65535
	aM = aL << 3
	gr = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gr
	it = *(*float64)(unsafe.Add(a, uint32(aK+aM+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = it
aI:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bK
	gu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gv
	Fn10157(m, b+1840, b+784, 130592, 3964920)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bN
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gy
	Fn9870(m, b+1840, b+768, b+752, b+736)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gB
	aN = 0
	iu = *(*float64)(unsafe.Add(a, uint32(l3)))
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gC == 7 {
		goto aJ
	}
	q = aN
aK:
	if q == 0 {
		r = aN
		goto aL
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = dl
aL:
	if r == 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[59])))
	if int32(uint32(Q)>>16) != r {
		goto C
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aO = c + dm
	aP = Q & 65535
	aQ = aP << 3
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gD
	iv = *(*float64)(unsafe.Add(a, uint32(aO+aQ+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = iv
aM:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ai
	bO = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bO
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aj
	gG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bO
	Fn9870(m, b+1840, b+704, b+688, b+672)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto ab
W:
	if af == 0 {
		goto p
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ge
	db = Fn10003(m, b+880)
	a = m.M
	if db == 0 {
		goto p
	}
	goto o
aB:
	l = base.I32_trunc_sat_f64_u(iq)
	goto aC
A:
	gj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gk
	Fn9162(m, b+1840, b+864, 444056, 3964776)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto aE
aF:
	o = base.I32_trunc_sat_f64_u(is)
	goto aG
B:
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gt
	Fn9162(m, b+1840, b+800, 443768, 3964848)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aI
aJ:
	q = base.I32_trunc_sat_f64_u(iu)
	goto aK
C:
	gE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gF
	Fn9162(m, b+1840, b+720, 444056, 3964992)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto aM
X:
	s = base.I32_trunc_sat_f64_u(iw)
	goto Y
q:
	gM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gN
	Fn9162(m, b+1840, b+656, 443768, 3965064)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aa
r:
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = g0
	aV = 0
	iy = *(*float64)(unsafe.Add(a, uint32(l3)))
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g1 == 7 {
		goto aN
	}
	u = aV
aO:
	if u == 0 {
		v = aV
		goto aP
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = dw
aP:
	if v == 0 {
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[60])))
	if int32(uint32(S)>>16) != v {
		goto D
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aW = c + dx
	aX = S & 65535
	aY = aX << 3
	g2 = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g2
	iz = *(*float64)(unsafe.Add(a, uint32(aW+aY+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = iz
aQ:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = al
	bU = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bU
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bU
	Fn9870(m, b+1840, b+528, b+512, b+496)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto d
ac:
	if ak == 0 {
		goto d
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gY
	dv = Fn10003(m, b+560)
	a = m.M
	if dv == 0 {
		goto d
	}
	goto r
aN:
	u = base.I32_trunc_sat_f64_u(iy)
	goto aO
D:
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g4
	Fn9162(m, b+1840, b+544, 444056, 3965280)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto aQ
s:
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hd
	aZ = 0
	iA = *(*float64)(unsafe.Add(a, uint32(l3)))
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if he == 7 {
		goto aR
	}
	w = aZ
aS:
	if w == 0 {
		x = aZ
		goto aT
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = dC
aT:
	if x == 0 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[61])))
	if int32(uint32(T)>>16) != x {
		goto E
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	a0 = c + dD
	a1 = T & 65535
	a2 = a1 << 3
	hf = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hf
	iB = *(*float64)(unsafe.Add(a, uint32(a0+a2+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = iB
aU:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ao
	bW = 4629841154425225216
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bW
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ap
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bW
	Fn9870(m, b+1840, b+432, b+416, b+400)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto e
ad:
	if an == 0 {
		goto e
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hb
	dB = Fn10003(m, b+464)
	a = m.M
	if dB == 0 {
		goto e
	}
	goto s
aR:
	w = base.I32_trunc_sat_f64_u(iA)
	goto aS
E:
	hg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hh
	Fn9162(m, b+1840, b+448, 444056, 3965424)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto aU
ae:
	y = base.I32_trunc_sat_f64_u(iC)
	goto af
t:
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hp
	Fn9162(m, b+1840, b+384, 443768, 3965496)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto ah
u:
	a7 = 0
	iE = *(*float64)(unsafe.Add(a, uint32(l3)))
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hB == 7 {
		goto aV
	}
	A = a7
aW:
	if A == 0 {
		B = a7
		goto aX
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dN
aX:
	if B == 0 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[62])))
	if int32(uint32(V)>>16) != B {
		goto F
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a8 = c + dO
	a9 = V & 65535
	ba = a9 << 3
	hC = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hC
	iF = *(*float64)(unsafe.Add(a, uint32(a8+ba+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = iF
aY:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b2
	hF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hG
	Fn9881(m, b+1840, b+256, b+240)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hI
	bb = 0
	iG = *(*float64)(unsafe.Add(a, uint32(l3)))
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hJ == 7 {
		goto aZ
	}
	C = bb
a0:
	if C == 0 {
		D = bb
		goto a1
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = dR
a1:
	if D == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[63])))
	if int32(uint32(W)>>16) != D {
		goto G
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bc = c + dS
	bd = W & 65535
	be = bd << 3
	hK = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hK
	iH = *(*float64)(unsafe.Add(a, uint32(bc+be+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = iH
a2:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ar
	b4 = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = b4
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	hN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b4
	Fn9870(m, b+1840, b+208, b+192, b+176)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bf = 0
	iI = *(*float64)(unsafe.Add(a, uint32(l3)))
	hP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hP == 7 {
		goto a3
	}
	E = bf
a4:
	if E == 0 {
		F = bf
		goto a5
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = dV
a5:
	if F == 0 {
		goto H
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[64])))
	if int32(uint32(X)>>16) != F {
		goto H
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bg = c + dW
	bh = X & 65535
	bi = bh << 3
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hQ
	iJ = *(*float64)(unsafe.Add(a, uint32(bg+bi+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = iJ
a6:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	hT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hU
	Fn9881(m, b+1840, b+144, b+128)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hW
	bj = 0
	iK = *(*float64)(unsafe.Add(a, uint32(l3)))
	hX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hX == 7 {
		goto a7
	}
	G = bj
a8:
	if G == 0 {
		H = bj
		goto a9
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = dZ
a9:
	if H == 0 {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[65])))
	if int32(uint32(Y)>>16) != H {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bk = c + d0
	bl = Y & 65535
	bm = bl << 3
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hY
	iL = *(*float64)(unsafe.Add(a, uint32(bk+bm+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = iL
ba:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b8
	h1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h2
	Fn10157(m, b+1840, b+96, 3152, 3966000)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cb
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	Fn9870(m, b+1840, b+80, b+64, b+48)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto f
ai:
	if aq == 0 {
		goto f
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hA
	dM = Fn10003(m, b+288)
	a = m.M
	if dM == 0 {
		goto f
	}
	goto u
aV:
	A = base.I32_trunc_sat_f64_u(iE)
	goto aW
F:
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hE
	Fn9162(m, b+1840, b+272, 444040, 3965712)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto aY
aZ:
	C = base.I32_trunc_sat_f64_u(iG)
	goto a0
G:
	hL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hM
	Fn9162(m, b+1840, b+224, 444056, 3965784)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto a2
a3:
	E = base.I32_trunc_sat_f64_u(iI)
	goto a4
H:
	hR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hS
	Fn9162(m, b+1840, b+160, 444040, 3965856)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto a6
a7:
	G = base.I32_trunc_sat_f64_u(iK)
	goto a8
I:
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h0
	Fn9162(m, b+1840, b+112, 443768, 3965928)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto ba
aj:
	I = base.I32_trunc_sat_f64_u(iM)
	goto ak
v:
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ia
	Fn9162(m, b+1840, b+32, 268064, 3966072)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto am
an:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	goto ao
}
func Fn5602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cG, b, cH, cI, d, c, E, cJ, ak, h, cK, i, F, cL, al, am int32
	var an, cM, cN, cO, ao, j, cP, k, G, cQ, ap, aq, ar, cR, cS, cT int32
	var cU, cV, cW, as, l, cX, n, H, cY, at, au, av, cZ, c0, c1, I int32
	var c2, c3, c4, aw, o, c5, p, J, c6, ax, ay, az, c7, c8, c9, aA int32
	var q, da, r, K, db, aB, aC, aD, dc, dd, de, df, dg, aE, dh, di int32
	var dj, dk, dl, dm, dn, L, do, aF, s, dp, t, N, dq, aG, aH, aI int32
	var dr, ds, dt, aJ, u, du, v, O, dv, aK, aL, aM, dw, dx, dy, dz int32
	var aN, w, dA, x, P, dB, aO, aP, aQ, dC, dD, dE, dF, aR, y, dG int32
	var z, Q, dH, aS, aT, aU, dI, dJ, dK, dL, dM, dN, dO, aV, A, dP int32
	var B, R, dQ, aW, aX, aY, dR, dS, dT, dU, dV, aZ, C, dW, D, S int32
	var dX, a0, a1, a2, dY, dZ, a3, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var e, ej, ek, a4, el, em, en, T, U, a5, eo, ep, eq, a6, er, es int64
	var a7, et, eu, ev, V, W, a8, ew, ex, ey, a9, ez, eA, ba, bb, eB int64
	var eC, bc, eD, eE, bd, eF, eG, eH, be, bf, eI, eJ, bg, eK, eL, bh int64
	var eM, eN, bi, bj, bk, eO, bl, eP, eQ, bm, eR, eS, eT, bn, bo, eU int64
	var eV, eW, eX, bp, bq, br, eY, eZ, e0, bs, bt, e1, e2, bu, e3, e4 int64
	var bv, e5, bw, e6, e7, e8, bx, by, e9, fa, fb, fc, bz, bA, bB, fd int64
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, bC, fs int64
	var ft, fu, X, Y, bD, bE, fv, fw, bF, fx, fy, bG, fz, fA, fB, Z int64
	var aa, bH, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, bI, fO int64
	var fP, fQ, bJ, bK, fR, fS, fT, fU, fV, fW, bL, fX, fY, fZ, f0, f1 int64
	var f2, f3, bM, bN, f4, f5, f6, f7, f8, f9, ga, gb, bO, gc, ab, gd int64
	var ge, gf, bP, gg, gh, gi, gj, gk, bQ, gl, gm, gn, gp, gq, gr, gs int64
	var bR, gt, gu, gv, gw, gx, gy, gz, gA, gB, bS, gC, gD, gE, bT, bU int64
	var g, gF, bV, gG, gH, bW, bX, gI, gJ, bY, bZ, gK, gL, b0, gM, gN int64
	var b1, gO, gP, b2, gQ, gR, gS, gT, gU, b3, gV, gW, b4, b5, gX, ac int64
	var ad, b6, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int64
	var b7, hc, ae, af, b8, b9, hd, he, hf, hg int64
	var ag, f, ca, cb, hh, hi, cc, cd, ce, hj, hk, cf, cg, hl, ch, hm float64
	var ci, cj, ah, ck, hn, cl, cm, cn, ho, hp, co, hq, cp, cq, hr, hs float64
	var ht, hu, hv, ai, cr, cs, hw, ct, cu, cv, hx, hy, hz, cw, hA, cx float64
	var hB, hC, cy, cz, hD, cA, hE, hF, cB, hG, aj, cC, cD, hH, cE, cF float64
	var hI, hJ, hK, hL float64
	_ = d0
	cG = m.G0
	b = cG - 4208
	m.G0 = b
	if 33030144 <= uint32(b+2144) {
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cH-(b+2144)) < 131073 {
		goto m
	}
	Fn8678(m, b+2144)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
m:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ag = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = base.I64_extend_i32_u(E) & 255
	f = base.F64_convert_i32_u(l1)
	if 1 < uint32((E+-1)&255) {
		goto E
	}
	ca = float64(0)
	if base.F64_gt(ag, ca)|base.F64_lt(ag, ca) != 1 {
		goto h
	}
c:
	cW = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(cW)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bd
	ch = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = ch
	as = 0
	if bd == 7 {
		goto F
	}
	l = as
G:
	if l == 0 {
		n = as
		goto H
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = cX
H:
	if n == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[66])))
	if int32(uint32(H)>>16) != n {
		goto n
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	at = d + cY
	au = H & 65535
	av = au << 3
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = eF
	hm = *(*float64)(unsafe.Add(a, uint32(at+av+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hm
I:
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = be
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eJ
	Fn9881(m, b+2016, b+1392, b+1376)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(bg+-1) {
		goto J
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) != 1 {
		goto i
	}
K:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	ah = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = base.I64_extend_i32_u(I) & 255
	if 1 < uint32((I+-1)&255) {
		goto L
	}
	ck = float64(0)
	if base.F64_gt(ah, ck)|base.F64_lt(ah, ck) == 1 {
		goto o
	}
f:
	br = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = br
	co = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = co
	aA = 0
	if br == 7 {
		goto M
	}
	q = aA
N:
	if q == 0 {
		r = aA
		goto O
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = da
O:
	if r == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[67])))
	if int32(uint32(K)>>16) != r {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	aB = d + db
	aC = K & 65535
	aD = aC << 3
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = eY
	hq = *(*float64)(unsafe.Add(a, uint32(aB+aD+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hq
P:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bs
	Fn10157(m, b+2096, b+1200, 97528, 3562008)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e2
	Fn5580(m, b+4192, b+1184)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if 1 < uint64(bu+-1) {
		goto Q
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) == 1 {
		goto q
	}
r:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ai = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = base.I64_extend_i32_u(L) & 255
	if 1 < uint32((L+-1)&255) {
		goto R
	}
	cr = float64(0)
	if base.F64_gt(ai, cr)|base.F64_lt(ai, cr) != 1 {
		goto j
	}
g:
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bS
	cB = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = cB
	aZ = 0
	if bS == 7 {
		goto S
	}
	C = aZ
T:
	if C == 0 {
		D = aZ
		goto U
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(d+C)+6)))
	D = dW
U:
	if D == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+D<<2&28)+uint32(_consts[68])))
	if int32(uint32(S)>>16) != D {
		goto s
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d+C)+12))
	a0 = d + dX
	a1 = S & 65535
	a2 = a1 << 3
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gC
	hG = *(*float64)(unsafe.Add(a, uint32(a0+a2+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hG
V:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bT
	Fn10157(m, b+4192, b+400, 97528, 3563160)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = g
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gF
	aj = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if g != 1 {
		goto W
	}
	if base.F64_eq(aj, float64(48)) != 0 {
		goto d
	}
	if base.F64_ne(aj, float64(52)) != 0 {
		goto k
	}
d:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
e:
	m.G0 = b + 4208
	return
a:
	return
X:
	Fn10017(m, 42, 96824)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = f
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a4
	cb = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = cb
	ak = 0
	if a4 == 7 {
		goto Y
	}
	h = ak
Z:
	if h == 0 {
		i = ak
		goto aa
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = cK
aa:
	if i == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[69])))
	if int32(uint32(F)>>16) != i {
		goto t
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	al = d + cL
	am = F & 65535
	an = am << 3
	el = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = el
	hh = *(*float64)(unsafe.Add(a, uint32(al+an+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hh
ab:
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = f
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a5
	hi = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a5
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eq
	Fn9870(m, b+1840, b+1584, b+1568, b+1552)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(a6+-1) {
		goto ac
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) != 1 {
		goto c
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = f
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a7
	ce = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = ce
	ao = 0
	if a7 == 7 {
		goto ae
	}
	j = ao
af:
	if j == 0 {
		k = ao
		goto ag
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = cP
ag:
	if k == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[70])))
	if int32(uint32(G)>>16) != k {
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	ap = d + cQ
	aq = G & 65535
	ar = aq << 3
	et = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = et
	hj = *(*float64)(unsafe.Add(a, uint32(ap+ar+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hj
ah:
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = f
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a8
	hk = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a8
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ey
	Fn9870(m, b+2032, b+1504, b+1488, b+1472)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(a9+-1) {
		goto ai
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) != 1 {
		goto c
	}
aj:
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ba
	hl = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hl
	if ba == 0 {
		goto ak
	}
	bb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bb
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eC
	bc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bb
	Fn9166(m, b+2096, b+1440, 211112, b+1424, 3561648, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eE
	goto e
E:
	if E&255 == 0 {
		goto h
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ek
	cJ = Fn10003(m, b+1616)
	a = m.M
	if cJ != 0 {
		goto c
	}
	goto h
Y:
	h = base.I32_trunc_sat_f64_u(cb)
	goto Z
t:
	em = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = en
	Fn9162(m, b+4192, b+1600, 281152, 3561504)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto ab
ac:
	if a6 == 0 {
		goto c
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = es
	cO = Fn10003(m, b+1536)
	a = m.M
	if cO == 0 {
		goto c
	}
	goto ad
ae:
	j = base.I32_trunc_sat_f64_u(ce)
	goto af
u:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ev
	Fn9162(m, b+4192, b+1520, 308520, 3561576)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto ah
ai:
	if a9 == 0 {
		goto c
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eA
	cT = Fn10003(m, b+1456)
	a = m.M
	if cT == 0 {
		goto c
	}
	goto aj
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	l = base.I32_trunc_sat_f64_u(ch)
	goto G
n:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eH
	Fn9162(m, b+4192, b+1408, 308680, 3561720)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto I
i:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	goto e
J:
	if bg == 0 {
		goto i
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eL
	c1 = Fn10003(m, b+1360)
	a = m.M
	if c1 != 0 {
		goto K
	}
	goto i
o:
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	hn = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hn
	bj = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bj
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bk
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eO
	Fn9906(m, b+1808, b+1328, b+1312)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(bl+-1) {
		goto al
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto f
	}
v:
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bm
	cn = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = cn
	aw = 0
	if bm == 7 {
		goto am
	}
	o = aw
an:
	if o == 0 {
		p = aw
		goto ao
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = c5
ao:
	if p == 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[71])))
	if int32(uint32(J)>>16) != p {
		goto w
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	ax = d + c6
	ay = J & 65535
	az = ay << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = eR
	ho = *(*float64)(unsafe.Add(a, uint32(ax+az+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ho
ap:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bn
	Fn10157(m, b+2064, b+1264, 263688, 3561864)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eX
	Fn9881(m, b+2048, b+1248, b+1232)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	hp = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = hp
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(bp)
	if uint32(base.I32_wrap_i64(bp)) < 3 {
		goto aq
	}
	Fn10056(m, l1)
	a = m.M
aq:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	goto e
L:
	if I&255 == 0 {
		goto f
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eN
	c2 = Fn10003(m, b+1344)
	a = m.M
	if c2 == 0 {
		goto f
	}
	goto o
al:
	if bl == 0 {
		goto v
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eQ
	c4 = Fn10003(m, b+1296)
	a = m.M
	if c4 != 0 {
		goto f
	}
	goto v
am:
	o = base.I32_trunc_sat_f64_u(cn)
	goto an
w:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eT
	Fn9162(m, b+4192, b+1280, 245536, 3561792)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto ap
M:
	q = base.I32_trunc_sat_f64_u(co)
	goto N
p:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e0
	Fn9162(m, b+4192, b+1216, 245536, 3561936)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto P
q:
	bv = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = f
	e5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e5
	hr = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = hr
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = f
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = d + dg
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	hs = *(*float64)(unsafe.Add(a, uint32(aE)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bw
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e6
	Fn10157(m, b+1952, b+1152, 376, 3562080)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e8
	Fn8763(m, b+1776, b+1136)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bx
	by = 4688739518424023040
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bx
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fc
	Fn9218(m, b+1936, b+1120, b+1104, b+1088)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ht = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = ht
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bz
	hu = *(*float64)(unsafe.Add(a, uint32(c)+56))
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	hv = *(*float64)(unsafe.Add(a, uint32(c)+40))
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = hu
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bA
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fj
	Fn9933(m, b+2000, b+1072, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if dl == 0 {
		goto ar
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fn
	Fn9166(m, b+2080, b+992, 127936, b+976, 3562152, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fp
	goto e
Q:
	if bu == 0 {
		goto r
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e4
	df = Fn10003(m, b+1168)
	a = m.M
	if df == 0 {
		goto r
	}
	goto q
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = f
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bC
	cs = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = cs
	aF = 0
	if bC == 7 {
		goto as
	}
	s = aF
at:
	if s == 0 {
		t = aF
		goto au
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(d+s)+6)))
	t = dp
au:
	if t == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+t<<2&28)+uint32(_consts[72])))
	if int32(uint32(N)>>16) != t {
		goto x
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	aG = d + dq
	aH = N & 65535
	aI = aH << 3
	fs = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = fs
	hw = *(*float64)(unsafe.Add(a, uint32(aG+aI+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hw
av:
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = X
	bD = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bD
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = X
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bE
	Fn9870(m, b+1744, b+928, b+912, b+896)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(bF+-1) {
		goto aw
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) != 1 {
		goto g
	}
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = f
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bG
	cv = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = cv
	aJ = 0
	if bG == 7 {
		goto ay
	}
	u = aJ
az:
	if u == 0 {
		v = aJ
		goto aA
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(d+u)+6)))
	v = du
aA:
	if v == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+v<<2&28)+uint32(_consts[73])))
	if int32(uint32(O)>>16) != v {
		goto y
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d+u)+12))
	aK = d + dv
	aL = O & 65535
	aM = aL << 3
	fz = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = fz
	hx = *(*float64)(unsafe.Add(a, uint32(aK+aM+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hx
aB:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = f
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bH
	hy = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bH
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fE
	Fn9870(m, b+1872, b+848, b+832, b+816)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fF
	hz = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hz
	dy = *(*int32)(unsafe.Add(a, uint32(b)+1880))
	if dy == 0 {
		goto aC
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fJ
	Fn9166(m, b+4192, b+800, 129200, b+784, 3562368, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fN
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	cw = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bI
	aN = 0
	if bI == 7 {
		goto aD
	}
	w = aN
aE:
	if w == 0 {
		x = aN
		goto aF
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(d+w)+6)))
	x = dA
aF:
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+x<<2&28)+uint32(_consts[74])))
	if int32(uint32(P)>>16) != x {
		goto z
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d+w)+12))
	aO = d + dB
	aP = P & 65535
	aQ = aP << 3
	fO = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = fO
	hA = *(*float64)(unsafe.Add(a, uint32(aO+aQ+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hA
aG:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bJ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fS
	Fn9881(m, b+2064, b+752, b+736)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+2136))
	if dE == 0 {
		goto aH
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fW
	Fn9166(m, b+2048, b+720, 124488, b+704, 3562512, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = f
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bL
	cx = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = cx
	aR = 0
	if bL == 7 {
		goto aI
	}
	y = aR
aJ:
	if y == 0 {
		z = aR
		goto aK
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(d+y)+6)))
	z = dG
aK:
	if z == 0 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+z<<2&28)+uint32(_consts[75])))
	if int32(uint32(Q)>>16) != z {
		goto A
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d+y)+12))
	aS = d + dH
	aT = Q & 65535
	aU = aT << 3
	fX = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = fX
	hB = *(*float64)(unsafe.Add(a, uint32(aS+aU+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hB
aL:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f3
	Fn10157(m, b+4192, b+672, 124488, 3562656)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bN
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	Fn9870(m, b+4192, b+656, b+640, b+624)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gb
	Fn9166(m, b+2128, b+608, 127936, b+592, 3562728, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = f
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	hC = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bO
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gc
	Fn10157(m, b+4192, b+576, 245624, 3562800)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ab
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gd
	if 1 < uint64(ab+-1) {
		goto aM
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto B
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = f
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bQ
	cA = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = cA
	aV = 0
	if bQ == 7 {
		goto aN
	}
	A = aV
aO:
	if A == 0 {
		B = aV
		goto aP
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(d+A)+6)))
	B = dP
aP:
	if B == 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+B<<2&28)+uint32(_consts[76])))
	if int32(uint32(R)>>16) != B {
		goto C
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d+A)+12))
	aW = d + dQ
	aX = R & 65535
	aY = aX << 3
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gl
	hE = *(*float64)(unsafe.Add(a, uint32(aW+aY+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = hE
aQ:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gs
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	hF = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = hF
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bR
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gt
	Fn10157(m, b+1968, b+496, 245624, 3563016)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gB
	Fn9876(m, l0, b+480, b+464, b+448, b+432)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto e
R:
	if L&255 == 0 {
		goto j
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fr
	do = Fn10003(m, b+960)
	a = m.M
	if do != 0 {
		goto g
	}
	goto j
as:
	s = base.I32_trunc_sat_f64_u(cs)
	goto at
x:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fu
	Fn9162(m, b+4192, b+944, 264544, 3562224)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto av
aw:
	if bF == 0 {
		goto g
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fy
	dt = Fn10003(m, b+880)
	a = m.M
	if dt == 0 {
		goto g
	}
	goto ax
ay:
	u = base.I32_trunc_sat_f64_u(cv)
	goto az
y:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fB
	Fn9162(m, b+4192, b+864, 269176, 3562296)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto aB
aH:
	Fn10017(m, 42, 96824)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn10017(m, 42, 96824)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	w = base.I32_trunc_sat_f64_u(cw)
	goto aE
z:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fQ
	Fn9162(m, b+4192, b+768, 281120, 3562440)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto aG
aI:
	y = base.I32_trunc_sat_f64_u(cx)
	goto aJ
A:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fZ
	Fn9162(m, b+4192, b+688, 308856, 3562584)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto aL
B:
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	hD = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bP
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bP
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gi
	Fn9166(m, b+4192, b+544, 128088, b+528, 3562872, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gk
	goto l
aM:
	if ab == 0 {
		goto l
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gf
	dN = Fn10003(m, b+560)
	a = m.M
	if dN == 0 {
		goto l
	}
	goto B
aN:
	A = base.I32_trunc_sat_f64_u(cA)
	goto aO
C:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gn
	Fn9162(m, b+4192, b+512, 245464, 3562944)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto aQ
S:
	C = base.I32_trunc_sat_f64_u(cB)
	goto T
s:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gE
	Fn9162(m, b+4192, b+416, 245536, 3563088)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto V
b:
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	hI = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gX
	Fn10155(m, b+4192, b+192, 269176, 3563304, 1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ac
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	hJ = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b6
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g0
	Fn9870(m, b+1856, b+176, b+160, b+144)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	g1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = g1
	hK = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = hK
	ed = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if ed == 0 {
		goto X
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g5
	Fn9166(m, b+4192, b+128, 133880, b+112, 3563376, 1)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hb
	Fn9166(m, b+4192, b+96, 127936, b+80, 3563448, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	hL = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hc
	Fn10155(m, b+4192, b+64, 245008, 3563520, 1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = af
	b8 = 4681786481767874560
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b8
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto e
k:
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bV
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gH
	bW = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bV
	d1 = Fn10154(m, b+384, b+368)
	a = m.M
	if d1 != 0 {
		goto b
	}
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bX
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gJ
	bY = 4636315078889570304
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bX
	d2 = Fn10154(m, b+352, b+336)
	a = m.M
	if d2 != 0 {
		goto b
	}
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bZ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gL
	b0 = 4638215034982367232
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bZ
	d3 = Fn10154(m, b+320, b+304)
	a = m.M
	if d3 != 0 {
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d+d4)))
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gN
	Fn5577(m, b+1664, d5, b+288)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(b1+-1) {
		goto aR
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) == 1 {
		goto D
	}
	goto b
W:
	a3 = base.I32_trunc_sat_f64_u(aj)
	d0 = base.B2i32(base.I32_wrap_i64(g) != 1)
	if base.I32_wrap_i64(g) != 1 {
		goto aS
	}
	if a3 == 48 {
		goto d
	}
aS:
	if base.I32_wrap_i64(g) != 1 {
		goto k
	}
	if a3 == 52 {
		goto d
	}
	goto k
D:
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	hH = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b2
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gQ
	Fn10155(m, b+2112, b+256, 267976, 3563232, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gU
	Fn9881(m, b+1648, b+240, b+224)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(b3+-1) {
		goto aT
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) == 1 {
		goto b
	}
	goto d
aR:
	if b1 == 0 {
		goto b
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gP
	d7 = Fn10003(m, b+272)
	a = m.M
	if d7 == 0 {
		goto b
	}
	goto D
aT:
	if b3 == 0 {
		goto d
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gW
	ea = Fn10003(m, b+208)
	a = m.M
	if ea != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ca, b, cb, cc, cd, ce, cf, K, n, o, cg, p, x, ch, L, N int32
	var O, ci, cj, ck, cl, cm, P, q, r, cn, s, y, co, Q, R, S int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, T, f, U, z, A, V int32
	var d, W, cz, cA, X, cB, B, cC, cD, cE, Y, cF, cG, cH, t, cI int32
	var u, C, cJ, Z, aa, ab, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, ac, g int32
	var ad, D, E, ae, e, af, c8, c9, ag, da, F, db, dc, dd, ah, ai int32
	var de, df, dg, l, v, dh, di, dj, dk, dl, dm, aj, dn, do, dp, ak int32
	var dq, w, G, dr, al, am, an, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var c, dM, dN, dO, dP, dQ, dR, ao, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var ap, aq, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ar, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, as, at, ek, el, au, av, em, en, eo int64
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, aw, eA, eB, ax, ay int64
	var eC, eD, eE, eF, az, eG, eH, eI, eJ, aA, eK, aB, aC, eL, eM, aD int64
	var aE, eN, h, eO, eP, eQ, eR, i, aF, aG, eS, eT, eU, eV, eW, aH int64
	var aI, eX, aJ, eY, aK, aL, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, aM, aN, fm int64
	var fn, aO, fo, fp, fq, fr, aP, aQ, aR, fs, ft, fu, fv, aS, aT, aU int64
	var aV, fw, fx, fy, fz, fA, fB, aW, aX, fC, fD, aY, fE, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, aZ, a0, fU, fV int64
	var a1, a2, fW, a3, fX, fY, a4, a5, a6, fZ, j, f0, f1, k, a7, a8 int64
	var f2, f3, f4, f5, f6, a9, ba, f7, bb, f8, f9, ga, H, I, gb, gc int64
	var gd, ge, gf, gg, bc, bd, gh, gi, be, gj, gk, gl, gm, gn, gp, gq int64
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int64
	var bf, bg, bh, gH, gI, bi, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, bj int64
	var bk, gS, gT, bl, gU, gV, bm, bn, gW, gX, gY, gZ, bo, bp, g0, g1 int64
	var bq, g2, g3, g4, g5, br, bs, g6, g7, bt, g8, g9, ha, hb, bu, bv int64
	var hc, hd, bw, he, hf, hg, hh, bx, by, hi, hj, hk, hl, hm, hn, bz int64
	var bA, bB, bC, ho, hp, hq, hr, bD int64
	var bE, bF, hs, ht, bG, bH, hu, hv, bI, bJ, hw, hx, hy, hz, bK, bL float64
	var hA, hB, bM, bN, bO, bP, bQ, bR, J, bS, hC, hD, bT, hE, bU, bV float64
	var hF, bW, bX, bY, hG, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 float64
	ca = m.G0
	b = ca - 4592
	m.G0 = b
	if 33030144 <= uint32(b+2544) {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cb-(b+2544)) < 131073 {
		goto v
	}
	Fn8678(m, b+2544)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
v:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dN
	Fn10157(m, b+2528, b+1824, 105512, 3720408)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dR
	Fn9881(m, b+2160, b+1808, b+1792)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(ao+-1) {
		goto P
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto w
	}
x:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d5
	Fn10157(m, b+2512, b+1696, 103928, 3720552)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d9
	Fn9881(m, b+2128, b+1680, b+1664)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(ar+-1) {
		goto Q
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto y
	}
z:
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ev
	Fn10157(m, b+2496, b+1504, 111328, 3720696)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ez
	Fn9881(m, b+2080, b+1488, b+1472)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(aw+-1) {
		goto R
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto A
	}
B:
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fl
	Fn10157(m, b+2144, b+1168, 99080, 3720984)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aM
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fn
	Fn9881(m, b+2016, b+1152, b+1136)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(aO+-1) {
		goto S
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto C
	}
D:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fB
	Fn10157(m, b+2144, b+976, 104480, 3721272)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aW
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fD
	Fn9881(m, b+1984, b+960, b+944)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(aY+-1) {
		goto T
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto E
	}
F:
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gR
	Fn10157(m, b+2144, b+416, 101464, 3722064)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bj
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gT
	Fn9881(m, b+1920, b+400, b+384)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(bl+-1) {
		goto U
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto G
	}
H:
	hm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hn
	Fn10155(m, b+2144, b+64, 433048, 3722424, 1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bA
	bB = 4689017419987943424
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	ho = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ho
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hr
	Fn9876(m, b+2144, b+48, b+32, b+16, b)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
b:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	m.G0 = b + 4592
	return
a:
	return
w:
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dV
	K = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	hs = *(*float64)(unsafe.Add(a, uint32(l1)))
	dW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dW == 7 {
		goto V
	}
	o = K
W:
	if o == 0 {
		p = K
		goto X
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(n+o)+6)))
	p = cg
X:
	if p == 0 {
		goto I
	}
	x = *(*int32)(unsafe.Add(a, uint32(n+p<<2&28)+uint32(_consts[77])))
	if int32(uint32(x)>>16) != p {
		goto I
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n+o)+12))
	L = n + ch
	N = x & 65535
	O = N << 3
	dX = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dX
	ht = *(*float64)(unsafe.Add(a, uint32(L+O+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = ht
Y:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ap
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d3
	Fn9870(m, b+2144, b+1744, b+1728, b+1712)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
P:
	if ao == 0 {
		goto x
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dT
	cf = Fn10003(m, b+1776)
	a = m.M
	if cf == 0 {
		goto x
	}
	goto w
V:
	o = base.I32_trunc_sat_f64_u(hs)
	goto W
I:
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dZ
	Fn9162(m, b+2144, b+1760, 434296, 3720480)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto Y
y:
	ec = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ed
	P = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	hu = *(*float64)(unsafe.Add(a, uint32(l1)))
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ee == 7 {
		goto Z
	}
	r = P
aa:
	if r == 0 {
		s = P
		goto ab
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(q+r)+6)))
	s = cn
ab:
	if s == 0 {
		goto J
	}
	y = *(*int32)(unsafe.Add(a, uint32(q+s<<2&28)+uint32(_consts[78])))
	if int32(uint32(y)>>16) != s {
		goto J
	}
	co = *(*int32)(unsafe.Add(a, uint32(q+r)+12))
	Q = q + co
	R = y & 65535
	S = R << 3
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ef
	hv = *(*float64)(unsafe.Add(a, uint32(Q+S+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = hv
ac:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ej
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = as
	at = 4682414852663148544
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = at
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ek
	Fn9900(m, b+2448, b+1616, b+1600)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = au
	av = 4691152121813270528
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = av
	em = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eo
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = et
	Fn9933(m, b+2144, b+1584, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
Q:
	if ar == 0 {
		goto z
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eb
	cm = Fn10003(m, b+1648)
	a = m.M
	if cm == 0 {
		goto z
	}
	goto y
Z:
	r = base.I32_trunc_sat_f64_u(hu)
	goto aa
J:
	eg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eh
	Fn9162(m, b+2144, b+1632, 433048, 3720624)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto ac
A:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ax
	ay = 4684167749075730432
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ay
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ax
	Fn9900(m, b+2432, b+1440, b+1424)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eF
	Fn10157(m, b+2480, b+1408, 214592, 3720768)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if az == 0 {
		goto K
	}
	if az != 7 {
		goto ad
	}
	hw = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.I32_trunc_sat_f64_u(hw) == 0 {
		goto K
	}
ad:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eH
	Fn10157(m, b+2464, b+1392, 139696, 3720840)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eJ
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aA
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = eK
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aB
	aC = aA & 4294967295
	if aC == 72 {
		goto ae
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eM
	Fn9115(m, b+2144, b+1376)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aD
	Fn10116(m, b+1360)
	a = m.M
ae:
	T = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	hx = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	U = base.I32_trunc_sat_f64_u(hx)
	z = f + U
	hy = *(*float64)(unsafe.Add(a, uint32(l1)))
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eN == 7 {
		goto af
	}
	A = T
ag:
	V = f + A
	d = T
ah:
	if aC != 72 {
		goto ai
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if W <= d {
		goto d
	}
	if uint32(W) <= uint32(d) {
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(cz) <= uint32(d) {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+cA+d<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = h
f:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aI
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eX
	if base.I32_wrap_i64(aI) != 0 {
		goto ak
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(U)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aJ
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eY
	Fn9424(m, b+2384, b+1296, d)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
ak:
	t = d + 1
g:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aK
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e0
	if A != 0 {
		goto al
	}
	u = 0
am:
	if u == 0 {
		goto L
	}
	C = *(*int32)(unsafe.Add(a, uint32(f+3720912+u<<2&28)))
	if int32(uint32(C)>>16) != u {
		goto L
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Z = f + cJ
	aa = C & 65535
	ab = aa << 3
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e1
	hB = *(*float64)(unsafe.Add(a, uint32(Z+ab+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = hB
an:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e7
	cL = Fn10129(m, b+1264, 143552, 5)
	a = m.M
	if cL != 0 {
		goto ao
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e9
	cM = Fn10129(m, b+1248, 143568, 11)
	a = m.M
	if cM == 0 {
		goto ap
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4683242784918863872
aq:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ff = *(*int64)(unsafe.Add(a, uint32(l1)))
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fe
	Fn9876(m, b+2144, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	d = t
	goto ah
R:
	if aw == 0 {
		goto B
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eB
	cu = Fn10003(m, b+1456)
	a = m.M
	if cu == 0 {
		goto B
	}
	goto A
K:
	Fn10017(m, 42, 96968)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	A = base.I32_trunc_sat_f64_u(hy)
	goto ag
e:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aH
	goto f
d:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if eU != 0 {
		goto ar
	}
	hA = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.I32_trunc_sat_f64_u(hA) == 0 {
		goto b
	}
ar:
	Fn10117(m)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eW
	Fn9116(m, b+2144, b+1312)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
ai:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eP
	Fn9207(m, b+2144, b+1344)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eR
	hz = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	B = f + base.I32_trunc_sat_f64_u(hz)
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(cC) < 3 {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(cD) <= 2 {
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+cE)+16))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = i
i:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(aG+-1) {
		goto at
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) != 1 {
		t = d
		goto g
	}
	goto d
aj:
	if h&4398046511104 != 0 {
		X = b + 2144
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
h:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aF
	goto i
as:
	if i&4398046511104 != 0 {
		Y = b + 2032
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
at:
	if aG == 0 {
		t = d
		goto g
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eT
	cF = Fn10003(m, b+1328)
	a = m.M
	if cF == 0 {
		t = d
		goto g
	}
	goto d
al:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(V)+6)))
	u = cI
	goto am
L:
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e3
	Fn9162(m, b+2144, b+1280, 433048, 3720912)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto an
ap:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fb
	goto aq
C:
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fr
	Fn10157(m, b+2144, b+1104, 214592, 3721056)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aP
	Fn10157(m, b+2448, b+1088, 135424, 3721128)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(aR+-1) {
		goto au
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) != 1 {
		goto j
	}
	goto b
S:
	if aO == 0 {
		goto D
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fp
	cR = Fn10003(m, b+1120)
	a = m.M
	if cR == 0 {
		goto D
	}
	goto C
j:
	fu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fv
	Fn10155(m, b+2144, b+1056, 433048, 3721200, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aT
	aU = 4683277419535138816
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aT
	fw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fw
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fz
	Fn9876(m, b+2144, b+1040, b+1024, b+1008, b+992)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
au:
	if aR == 0 {
		goto j
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ft
	cU = Fn10003(m, b+1072)
	a = m.M
	if cU != 0 {
		goto b
	}
	goto j
E:
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fH
	Fn10157(m, b+2448, b+912, 214592, 3721344)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fJ
	Fn10157(m, b+2400, b+896, 148536, 3721416)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fL
	c2 = Fn10129(m, b+880, 97528, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	J = base.F64_convert_i32_s(c2)
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = J
	bS = float64(0)
	if base.F64_gt(J, bS)|base.F64_lt(J, bS) != 0 {
		goto av
	}
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fN
	Fn10157(m, b+2368, b+864, 214592, 3721488)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fP
	Fn10157(m, b+2352, b+848, 148536, 3721560)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fR
	c5 = Fn10129(m, b+832, 123920, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_s(c5)
av:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fT
	aZ = 4684288695354785792
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a0
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fU
	Fn9900(m, b+2304, b+816, b+800)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a2
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fW
	a3 = a2 & 4294967295
	if a3 == 72 {
		goto aw
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fY
	Fn9115(m, b+2144, b+784)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a4
	Fn10116(m, b+768)
	a = m.M
aw:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	ac = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	hC = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	ad = base.I32_trunc_sat_f64_u(hC)
	D = g + ad
	hD = *(*float64)(unsafe.Add(a, uint32(l1)))
	fZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fZ == 7 {
		goto ax
	}
	E = ac
ay:
	ae = g + E
	bT = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	e = ac
az:
	if a3 != 72 {
		goto aA
	}
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if af <= e {
		goto k
	}
	if uint32(af) <= uint32(e) {
		goto l
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(c8) <= uint32(e) {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+c9+e<<3)))
	if j == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(j) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = j
m:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ba
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = f7
	if base.I32_wrap_i64(ba) != 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(ad)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bb
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f8
	Fn9424(m, b+2144, b+704, e)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ga
aC:
	l = b + 2352
	v = e + 1
n:
	H = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = H
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gc
	if 1 < uint64(a6+-1) {
		goto aD
	}
	bW = float64(0)
	if base.F64_gt(bT, bW)|base.F64_lt(bT, bW) != 1 {
		goto o
	}
M:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gD
	if E != 0 {
		goto aE
	}
	w = 0
aF:
	if w == 0 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+3721992+w<<2&28)))
	if int32(uint32(G)>>16) != w {
		goto N
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	al = g + dr
	am = G & 65535
	an = am << 3
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gE
	hG = *(*float64)(unsafe.Add(a, uint32(al+an+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = hG
aG:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bf
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(bh+-1) {
		goto aH
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) != 1 {
		goto p
	}
aI:
	b1 = float64(306976)
aJ:
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = b1
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	gM = *(*int64)(unsafe.Add(a, uint32(l1)))
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bi
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gL
	Fn9876(m, b+2144, b+480, b+464, b+448, b+432)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	e = v
	goto az
T:
	if aY == 0 {
		goto F
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fF
	cZ = Fn10003(m, b+928)
	a = m.M
	if cZ == 0 {
		goto F
	}
	goto E
ax:
	E = base.I32_trunc_sat_f64_u(hD)
	goto ay
l:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = a9
	goto m
k:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if f4 != 0 {
		goto aK
	}
	hF = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.I32_trunc_sat_f64_u(hF) == 0 {
		goto b
	}
aK:
	Fn10117(m)
	a = m.M
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f6
	Fn9116(m, b+2144, b+720)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto b
aA:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f1
	Fn9207(m, b+2336, b+752)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	hE = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	F = g + base.I32_trunc_sat_f64_u(hE)
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(db) < 3 {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(dc) <= 2 {
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+dd)+16))
	if k == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(k) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = k
r:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(a8+-1) {
		goto aM
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) != 1 {
		l = b + 2336
		v = e
		goto n
	}
	goto k
aB:
	if j&4398046511104 != 0 {
		ag = b + 2144
		*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto m
q:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = a7
	goto r
aL:
	if k&4398046511104 != 0 {
		ah = b + 1936
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto r
aM:
	ai = b + 2336
	if a8 == 0 {
		l = ai
		v = e
		goto n
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f3
	de = Fn10003(m, b+736)
	a = m.M
	if de == 0 {
		l = ai
		v = e
		goto n
	}
	goto k
o:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gg
	Fn10157(m, b+2144, b+672, 104688, 3721632)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bc
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gi
	Fn9881(m, b+2256, b+656, b+640)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(be+-1) {
		goto aN
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) == 1 {
		goto O
	}
s:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gz
	goto M
aD:
	if a6 == 0 {
		goto o
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ge
	dh = Fn10003(m, b+688)
	a = m.M
	if dh != 0 {
		goto M
	}
	goto o
O:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gm
	Fn10157(m, b+2240, b+608, 214592, 3721704)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gp
	Fn10157(m, b+2224, b+592, 148536, 3721776)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gr
	aj = Fn10129(m, b+576, 97528, 4)
	a = m.M
	if aj != 0 {
		ak = aj
		goto aO
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gt
	Fn10157(m, b+2208, b+560, 214592, 3721848)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gv
	Fn10157(m, b+2192, b+544, 148536, 3721920)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gx
	dp = Fn10129(m, b+528, 123920, 6)
	a = m.M
	ak = dp
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_s(ak)
	goto s
aN:
	if be == 0 {
		goto s
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gk
	dk = Fn10003(m, b+624)
	a = m.M
	if dk == 0 {
		goto s
	}
	goto O
aE:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+6)))
	w = dq
	goto aF
N:
	gF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gG
	Fn9162(m, b+2144, b+512, 433048, 3721992)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto aG
p:
	b1 = float64(139328)
	goto aJ
aH:
	if bh == 0 {
		goto p
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gI
	dt = Fn10003(m, b+496)
	a = m.M
	if dt != 0 {
		goto aI
	}
	goto p
G:
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bm
	bn = 4684283197796646912
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bn
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	Fn9900(m, b+2176, b+352, b+336)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gZ
	Fn10157(m, b+2144, b+320, 99080, 3722136)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g1
	Fn9881(m, b+1888, b+304, b+288)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if 1 < uint64(bq+-1) {
		goto aP
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) != 1 {
		goto t
	}
c:
	hg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hh
	Fn10155(m, b+2144, b+128, 433072, 3722352, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	hi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hj = *(*int64)(unsafe.Add(a, uint32(l1)))
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hi
	Fn9870(m, b+2144, b+112, b+96, b+80)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto b
U:
	if bl == 0 {
		goto H
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gV
	dx = Fn10003(m, b+368)
	a = m.M
	if dx == 0 {
		goto H
	}
	goto G
t:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g5
	Fn10157(m, b+2144, b+256, 103928, 3722208)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g7
	Fn9881(m, b+1872, b+240, b+224)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(bt+-1) {
		goto aQ
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) != 1 {
		goto u
	}
	goto c
aP:
	if bq == 0 {
		goto t
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g3
	dB = Fn10003(m, b+272)
	a = m.M
	if dB != 0 {
		goto c
	}
	goto t
u:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hb
	Fn10157(m, b+2144, b+192, 111328, 3722280)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hd
	Fn9881(m, b+1856, b+176, b+160)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(bw+-1) {
		goto aR
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto c
	}
	goto b
aQ:
	if bt == 0 {
		goto u
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g9
	dE = Fn10003(m, b+208)
	a = m.M
	if dE != 0 {
		goto c
	}
	goto u
aR:
	if bw == 0 {
		goto b
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hf
	dH = Fn10003(m, b+144)
	a = m.M
	if dH == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bQ, b, bR, bS, d, ad, l, e, J, t, ae, bT, bU, K, af, ag int32
	var bV, bW, bX, bY, bZ, b0, b1, ah, b2, ai, h, b3, aj, b4, b5, b6 int32
	var b7, ak, b8, al, i, b9, am, ca, cb, cc, w, x, an, ao, cd, ce int32
	var ap, aq, cf, ar, j, cg, as, ch, ci, cj, ck, cl, at, au, av, aw int32
	var ax, cm, ay, az, cn, co, aA, L, cp, N, aB, O, cq, g, aC, cr int32
	var cs, ct, P, cu, cv, cw, aD, cx, cy, aE, aF, Q, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, y, cJ, aG, R, cK, aH, aI, cL, cM, cN int32
	var u, S, aJ, aK, n, aL, T, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var aM, o, cX, cY, cZ, c0, c1, c2, c3, aN, U, aO, v, c4, aP, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, V, aQ, dh, di, dj int32
	var dk, dl, W, aR, dm, dn, do, dp, z, A, aS, dq, aT, dr, ds, dt int32
	var du, dv int32
	var c, aU, aV, aW, dw, aX, dx, dy, dz, X, aY, B, dA, dB, dC, aZ int64
	var dD, dE, dF, dG, a0, a1, dH, dI, dJ, a2, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, a3, dW, dX, dY, dZ, d0, a4, d1, d2, d3 int64
	var d4, d5, d6, d7, d8, a5, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, ep, a6, eq, a7, a8, a9, er, Y, ba, bb int64
	var bc, es, et, eu, ev, p, ew, ex, ey, ez, q, bd, be, eA, eB, eC int64
	var eD, eE, eF, eG, bf, eH, eI, eJ, C, eK, D, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, bg, bh, eT, eU, eV, eW, eX, eY, bi, bj, bk, eZ, e0 int64
	var e1, e2, e3, e4, bl, e5, bm, bn, bo, e6, e7, e8, e9, fa, fb, fc int64
	var fd, fe, bp, bq, ff, br, fg, k, Z, r, fh, fi, fj, fk, fl, fm int64
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, bs, bt, fz, bu int64
	var fA, fB, fC, fD, fE, aa, ab, fF, fG, s, fH, fI, fJ, fK, fL, fM int64
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, bv, bw, fX, bx, fY, fZ int64
	var f0, f1, f2, f3, by, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int64
	var bz, gf, gg, gh, gi, gj, gk, gl, bA, bB, gm, gn, E, gp, F, gq int64
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, G, gM, H, gN, gO, gP, gQ, gR, gS, gT, gU int64
	var bC, bD, gV, gW, gX, gY, gZ, g0, g1, g2, bE, g3, g4, g5, g6, g7 int64
	var g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, I, bF, hh, hi, bG, hj, bH, bI, hk, hl, hm, hn, ho, hp, hq float64
	var hr, hs, ht, hu, hv, hw, hx, bJ, bK, hy, ac, bL, bM, hz, bN, hA float64
	var hB, f, hC, bO, hD, hE, bP, hF, hG, hH, hI float64
	bQ = m.G0
	b = bQ - 4304
	m.G0 = b
	if 33030144 <= uint32(b+2240) {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bR-(b+2240)) < 131073 {
		goto t
	}
	Fn8678(m, b+2240)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = 3
	l = Fn10114(m, l1, ad)
	a = m.M
	e = d + l
	hg = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = hg
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aU)
	if uint32(base.I32_wrap_i64(aU)) < uint32(ad) {
		goto F
	}
	Fn10056(m, l)
	a = m.M
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	I = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = I
	t = d + J
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(t)+48)))
	if ae == 0 {
		goto u
	}
	bF = *(*float64)(unsafe.Add(a, uint32(t)+40))
	if ae != 7 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(bF) == 0 {
		goto u
	}
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = bF
v:
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dy
	Fn10157(m, b+2224, b+1584, 3152, 5591688)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	X = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dz
	bG = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = X
	K = base.I32_wrap_i64(X)
	if uint32(K) < 3 {
		goto H
	}
	Fn10056(m, l)
	a = m.M
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(af)
	ag = d + af
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+80)))
	hj = *(*float64)(unsafe.Add(a, uint32(ag)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = hj
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = B
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dC
	Fn9870(m, b+1872, b+1568, b+1552, b+1536)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(aZ+-1) {
		goto I
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) != 1 {
		goto b
	}
J:
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = el
	Fn9120(m, b+2208, 2)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+2232))
	if ck == 0 {
		goto K
	}
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ep
	Fn9166(m, b+2192, b+1504, 3152, b+1488, 5591976, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	at = 0
	au = Fn10106(m, at, 2)
	a = m.M
	av = d + au
	*(*int32)(unsafe.Add(a, uint32(av))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(aw)
	ax = d + aw
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+48)))
	hu = *(*float64)(unsafe.Add(a, uint32(ax)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = hu
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(au)
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a6
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 72
	Fn10157(m, b+4288, b+1472, 710072, 5592048)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(ay)
	az = d + ay
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(az)+48)))
	hv = *(*float64)(unsafe.Add(a, uint32(az)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a9
	er = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = er
	Fn10157(m, b+4288, b+1456, 212688, 5592120)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = Y
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ba
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ba
	bc = Y & 4294967295
	if bc == 72 {
		goto L
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = et
	Fn9115(m, b+2160, b+1440)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ev
	Fn10116(m, b+1424)
	a = m.M
L:
	aA = base.I32_trunc_sat_f64_u(bG)
	L = d + aA
	cp = 0
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	hw = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	aB = base.I32_trunc_sat_f64_u(hw)
	O = d + aB
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	g = cp
c:
	if bc != 72 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if aC <= g {
		goto d
	}
	if uint32(aC) <= uint32(g) {
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(cr) <= uint32(g) {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(O)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+cs+g<<3)))
	if p == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(p) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = p
f:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bq
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ff
	if base.I32_wrap_i64(bq) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(aB)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = br
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fg
	Fn9424(m, b+2096, b+1088, g)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
O:
	u = g + 1
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = k
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = Z
	f = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = k
	S = base.I32_wrap_i64(k)
	if uint32(S) < 3 {
		goto P
	}
	Fn10056(m, l)
	a = m.M
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if aJ != 72 {
		goto Q
	}
	if k != 1 {
		goto h
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto w
	}
	n = base.I32_trunc_sat_f64_u(f)
R:
	if 2147483646 < uint32(n) {
		goto x
	}
	if base.F64_ne(f, base.F64_convert_i32_u(n)) != 0 {
		goto x
	}
	hC = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	aL = base.I32_trunc_sat_f64_u(hC)
	T = d + aL
	cO = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(cO) <= uint32(n) {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(cP) <= uint32(n) {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+cQ+n<<3)))
	if r == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(r) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
j:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bt
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fz
	if base.I32_wrap_i64(bt) != 0 {
		goto T
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(aL)
	bu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bu
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fA
	Fn9424(m, b+2080, b+976, n)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
T:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fC
k:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fE
	Fn10157(m, b+4288, b+960, 721928, 5592192)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aa
	Fn10157(m, b+2064, b+944, 455464, 5592264)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fG
	if K != 72 {
		goto U
	}
	if k != 1 {
		goto l
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto y
	}
	o = base.I32_trunc_sat_f64_u(f)
V:
	if 2147483646 < uint32(o) {
		goto z
	}
	if base.F64_ne(f, base.F64_convert_i32_u(o)) != 0 {
		goto z
	}
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(cX) <= uint32(o) {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(cY) <= uint32(o) {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+cZ+o<<3)))
	if s == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(s) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = s
n:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bw
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fX
	if base.I32_wrap_i64(bw) != 0 {
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(aA)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bx
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fY
	Fn9424(m, b+1952, b+832, o)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
X:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f0
o:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f2
	aN = 0
	U = 2
	aO = Fn10106(m, aN, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aO))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 72
	bO = base.F64_convert_i32_u(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = bO
	Fn9120(m, b+1920, U)
	a = m.M
	hD = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	v = d + base.I32_trunc_sat_f64_u(hD)
	hE = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = hE
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(f3)
	c4 = 72
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(c4)
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = bO
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(U)
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	if aP != 0 {
		goto Y
	}
	c5 = Fn10115(m, 754080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(c5)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = by
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f6
	Fn9394(m, b+4288, b+816, 2499576, b+800)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
Z:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ge
	Fn9876(m, b+1968, b+784, b+768, b+752, b+736)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if c8 != 33 {
		goto aa
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[80]))
	if c9 != 0 {
		bP = float64(87832)
		goto ab
	}
	da = Fn9365(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bP = base.F64_convert_i32_u(da)
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bP
	bz = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bz
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bz
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gh
	Fn9164(m, b+4288, b+704, b+688)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
ac:
	hF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if base.F64_eq(hF, float64(0)) != 0 {
		goto ad
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gl
	hG = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	df = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(hG))+12))
	if df == 0 {
		goto ae
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bA
	Fn10157(m, b+2048, b+608, 111680, 5592336)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gn
	E = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = E
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gp
	if E == 0 {
		goto A
	}
	if E != 7 {
		goto af
	}
	hH = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(hH) == 0 {
		goto A
	}
af:
	V = Fn10114(m, l, 1)
	a = m.M
	aQ = d + V
	*(*uint8)(unsafe.Add(a, uint32(aQ)+16)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(aQ)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(V)
	dh = Fn10113(m, N+6251, V)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(dh)
	if base.I32_wrap_i64(E) != 32 {
		goto ag
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = F
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	Fn8768(m, b+1904, b+528, b+512, b+496)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
ah:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gJ
	Fn9870(m, b+4288, b+480, b+464, b+448)
	a = m.M
	dl = m.ExcPending
	if dl == 0 {
		gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gK
		gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gL
		g = u
		goto c
	}
a:
	return
u:
	aV = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = I
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(t)+64)))
	hh = *(*float64)(unsafe.Add(a, uint32(t)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aW
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dw
	Fn10157(m, b+2144, b+1600, 3152, 5591616)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	hi = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	*(*float64)(unsafe.Add(a, uint32(t)+40)) = hi
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*uint8)(unsafe.Add(a, uint32(t)+48)) = uint8(aX)
	if uint32(base.I32_wrap_i64(aX)) < 3 {
		goto v
	}
	Fn10056(m, J)
	a = m.M
	goto v
p:
	m.G0 = b + 4304
	return
b:
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dG
	Fn10157(m, b+2192, b+272, 710344, 5591760)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	if bY != 72 {
		goto ai
	}
	hk = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	bZ = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(hk))+12))
	if bZ == 0 {
		goto aj
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	Fn10157(m, b+2112, b+160, 111680, 5591832)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dI
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = d + b1
	hl = *(*float64)(unsafe.Add(a, uint32(ah)+88))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+96)))
	ai = 4
	Fn9120(m, b+2032, ai)
	a = m.M
	hm = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	h = d + base.I32_trunc_sat_f64_u(hm)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4682409355105009664
	b3 = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(b3)
	hn = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = hn
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(dJ)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(b2)
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = hl
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	if aj != 0 {
		goto ak
	}
	b4 = Fn10115(m, 753984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(b4)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dM
	Fn9394(m, b+4288, b+144, 2499432, b+128)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
al:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dS
	Fn9870(m, b+2160, b+112, b+96, b+80)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
B:
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ej
	goto p
I:
	if aZ == 0 {
		goto b
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dE
	bW = Fn10003(m, b+1520)
	a = m.M
	if bW != 0 {
		goto J
	}
	goto b
ai:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d5
	Fn10157(m, b+2080, b+256, 111680, 6304560)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = d7
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(ap)
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 37
	aq = d + ap
	hr = *(*float64)(unsafe.Add(a, uint32(aq)+88))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+96)))
	ar = 4
	Fn9120(m, b+1936, ar)
	a = m.M
	hs = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	j = d + base.I32_trunc_sat_f64_u(hs)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4682409355105009664
	cg = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(cg)
	ht = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = ht
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(d8)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(cf)
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = hr
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	if as != 0 {
		goto am
	}
	ch = Fn10115(m, 908344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(ch)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eb
	Fn9394(m, b+4288, b+240, 5591904, b+224)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
an:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eh
	Fn9870(m, b+2176, b+208, b+192, b+176)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto B
aj:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dU
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = d + b7
	ho = *(*float64)(unsafe.Add(a, uint32(ak)+88))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+96)))
	al = 4
	Fn9120(m, b+2080, al)
	a = m.M
	hp = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	i = d + base.I32_trunc_sat_f64_u(hp)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4682409355105009664
	b9 = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(b9)
	hq = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = hq
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(dV)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(b8)
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = ho
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(al)
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	if am != 0 {
		goto ao
	}
	ca = Fn10115(m, 754032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(ca)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dY
	Fn9394(m, b+4288, b+64, 2499504, b+48)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
ap:
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	w = Fn10049(m, cc, 72)
	a = m.M
	x = d + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	an = 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + an
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d0
	Fn10109(m, w, ao, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(w)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	Fn9301(m, b+2160, b+an, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto B
ak:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aj)
	goto al
ao:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(am)
	goto ap
am:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(as)
	goto an
K:
	Fn10017(m, 42, 96824)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 97192)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn10017(m, 42, 97192)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bp
	goto f
d:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if eC != 0 {
		goto ar
	}
	hy = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	if base.I32_trunc_sat_f64_u(hy) == 0 {
		goto as
	}
ar:
	Fn10117(m)
	a = m.M
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eE
	Fn9116(m, b+4288, b+1376)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
as:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(aE)
	aF = d + aE
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+112)))
	ac = *(*float64)(unsafe.Add(a, uint32(aF)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.I64_extend_i32_u(Q) & 255
	if 1 < uint32((Q+-1)&255) {
		goto at
	}
	bL = float64(0)
	if base.F64_gt(ac, bL)|base.F64_lt(ac, bL) != 1 {
		goto q
	}
au:
	bk = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bk
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = e4
	bN = base.F64_convert_i32_u(aG)
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = bN
	R = d + aG
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(R)+64)))
	hA = *(*float64)(unsafe.Add(a, uint32(R)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bl
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e5
	Fn10157(m, b+4288, b+1344, 3152, 5593632)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(aH)
	aI = d + aH
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(aI)+96)))
	hB = *(*float64)(unsafe.Add(a, uint32(aI)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bo
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bo
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fe
	Fn8625(m, l0, cL, b+1328, b+1312, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto p
M:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ex
	Fn9207(m, b+4288, b+1408)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ez
	hx = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	P = d + base.I32_trunc_sat_f64_u(hx)
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(cu) < 3 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(cv) <= 2 {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+cw)+16))
	if q == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(q) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = q
s:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(be+-1) {
		goto aw
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) != 1 {
		u = g
		goto g
	}
	goto d
N:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto f
r:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bd
	goto s
av:
	if q&4398046511104 != 0 {
		aD = b + 1760
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto s
aw:
	if be == 0 {
		u = g
		goto g
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eB
	cx = Fn10003(m, b+1392)
	a = m.M
	if cx == 0 {
		u = g
		goto g
	}
	goto d
q:
	cA = *(*int32)(unsafe.Add(a, uint32(av)))
	if cA == 0 {
		y = l2
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, _consts[80]))
	if cB != 0 {
		bM = float64(87832)
		goto ax
	}
	cC = Fn9365(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bM = base.F64_convert_i32_u(cC)
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bM
	bf = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bf
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eJ
	Fn8940(m, b+4288, b+1232, b+1216)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = C
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = eK
	if C == 0 {
		goto E
	}
	if C != 7 {
		goto ay
	}
	hz = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if base.I32_trunc_sat_f64_u(hz) == 0 {
		goto E
	}
ay:
	cF = Fn10113(m, N+6253, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(cF)
	if base.I32_wrap_i64(C) != 32 {
		goto az
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = D
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = D
	Fn8768(m, b+4288, b+1136, b+1120, b+1104)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eQ
	y = b + 2160
D:
	bi = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bi
	goto p
at:
	if Q&255 == 0 {
		goto q
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eG
	cz = Fn10003(m, b+1360)
	a = m.M
	if cz != 0 {
		goto au
	}
	goto q
E:
	Fn10017(m, 42, 97192)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eS
	Fn10157(m, b+4288, b+1200, 54560, 6304776)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bg
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eW
	Fn9870(m, b+4288, b+1184, b+1168, b+1152)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eY
	y = b + 2160
	goto D
i:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bs
	goto j
h:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fw
	Fn9878(m, b+4288, b+1040, b+1024)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fy
	goto k
Q:
	if k != 1 {
		goto h
	}
	if aJ&-129 != 67 {
		goto h
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fq
	Fn9060(m, b+4288, b+1072, b+1056)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fs
	goto k
w:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aA
	}
	aK = 0
aB:
	n = aK
	goto R
aA:
	aK = -1
	goto aB
x:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fk
	Fn9878(m, b+4288, b+1008, b+992)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fm
	goto k
S:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto j
m:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bv
	goto n
l:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fU
	Fn9878(m, b+4288, b+896, b+880)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fW
	goto o
U:
	if k != 1 {
		goto l
	}
	if K&-129 != 67 {
		goto l
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fO
	Fn9060(m, b+4288, b+928, b+912)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fQ
	goto o
y:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aC
	}
	aM = 0
aD:
	o = aM
	goto V
aC:
	aM = -1
	goto aD
z:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fK
	Fn9878(m, b+2032, b+864, b+848)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto o
W:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto n
Y:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(aP)
	goto Z
aa:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gj
	dd = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn9034(m, b+4288, b+720, 32, dd)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto ac
A:
	goto aq
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(aT)
	dr = *(*int32)(unsafe.Add(a, uint32(d+aT)))
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hf
	Fn8624(m, b+4288, dr, b+672, b+656, b+640, b+624)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	g = u
	goto c
ae:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = G
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gM
	if G == 0 {
		goto C
	}
	if G != 7 {
		goto aE
	}
	hI = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.I32_trunc_sat_f64_u(hI) == 0 {
		goto C
	}
aE:
	W = Fn10114(m, l, 1)
	a = m.M
	aR = d + W
	*(*uint8)(unsafe.Add(a, uint32(aR)+16)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(aR)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(W)
	dm = Fn10113(m, N+6252, W)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(dm)
	if base.I32_wrap_i64(G) != 32 {
		goto aF
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = H
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	Fn8768(m, b+4288, b+368, b+352, b+336)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gS
aG:
	z = Fn10049(m, cq, 72)
	a = m.M
	A = d + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z + 16
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g2
	Fn10109(m, z, aS, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(z)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bE
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g5
	Fn9301(m, b+4288, b+304, b+288)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = g7
	g = u
	goto c
ag:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gv
	Fn10157(m, b+1888, b+592, 54560, 6304632)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gB
	Fn9870(m, b+4288, b+576, b+560, b+544)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gD
	goto ah
aF:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gU
	Fn10157(m, b+4288, b+432, 54560, 6304704)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bC
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gY
	Fn9870(m, b+4288, b+416, b+400, b+384)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = g0
	goto aG
}

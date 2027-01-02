package p234

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p233"
	"unsafe"
)

func Fn115(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, ap, c, e, aq, t, ar, as, at, au, av, h, aw int32
	var i, n, ax, u, v, w, ay, az, aA, x, y, z, aB, A, aC, aD int32
	var B, C, aE, D, E, aF, aG, aH, aI, F, aJ, aK, aL, G, aM, H int32
	var I, aN, aO, aP, aQ int32
	var d, J, aR, K, aS, aT, aU, L, N, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, j, a3, a4, a5, a6, a7, a8, a9, ba, o, bb, O, P, bc, bd int64
	var be, bf, bg, bh, bi, bj, Q, R, p, q, S, T, bk, bl, bm, bn int64
	var bo, U, V, k, bp, bq, br, bs, bt, bu, bv, bw, bx, W, by, bz int64
	var X, Y, Z, bA, bB, bC, bD, bE, aa, ab, ac, ad, ae, bF, bG, bH int64
	var af, l, ag, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var g, bR, bS, bT, bU, bV, f, ah, r, ai, s, aj, bW, bX, bY, ak float64
	var al, bZ, b0, b1 float64
	am = m.G0
	b = am - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+928)) < 131073 {
		goto d
	}
	Fn8678(m, b+928)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	J = 37
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = J
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = g
	ap = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	t = c + aq
	bR = *(*float64)(unsafe.Add(a, uint32(t)+120))
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(t)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bR
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bS = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = K
	aS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aS
	Fn10157(m, b+848, b+576, 376, 2959512)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aU
	Fn8763(m, b+704, b+560)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	N = 4687625163389272064
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	aV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	Fn9218(m, b+832, b+544, b+528, b+512)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	Fn9881(m, b+816, b+496, b+480)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	Fn9870(m, l0, b+464, b+448, b+432)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 7 {
		goto h
	}
	h = 0
i:
	if h == 0 {
		i = ap
		goto j
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aw
j:
	if i == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[2])))
	if int32(uint32(n)>>16) != i {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	u = c + ax
	v = n & 65535
	w = v << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a8
	bU = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bU
k:
	o = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = o
	bb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bb
	if base.I32_wrap_i64(o) != 4 {
		goto l
	}
	O = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = O
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	bc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	Fn9070(m, b+656, 6, b+384, b+368)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+656))
	s = bV
m:
	aj = float64(0)
	if base.F64_gt(s, aj)|base.F64_lt(s, aj) != 1 {
		goto n
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bj
	Fn10157(m, b+880, b+352, 134096, 2959656)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if A == 81 {
		goto o
	}
	if A != 72 {
		goto p
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aC = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bW))+12))
	if aC == 0 {
		goto q
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	Fn10157(m, b+656, b+192, 97256, 2959728)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(B)
	S = 37
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	C = c + B
	bX = *(*float64)(unsafe.Add(a, uint32(C)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bX
	T = int64(*(*uint8)(unsafe.Add(a, uint32(C)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	bk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	Fn9870(m, b+656, b+176, b+160, b+144)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bo
r:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bv
f:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if aO == 0 {
		goto s
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	Fn9166(m, b+656, b+16, 134096, b, 2959800, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
n:
	m.G0 = b + 2976
	return
a:
	return
h:
	h = base.I32_trunc_sat_f64_u(bT)
	goto i
e:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
	Fn9162(m, b+656, b+416, 244056, 2959584)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto k
l:
	if o == 1 {
		x = b + 912
		goto t
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	Fn9067(m, b+656, b+400)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	x = b + 656
t:
	f = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
v:
	s = base.F64_convert_i32_u(z & 256)
	goto m
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		y = 0
		goto w
	}
	ah = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ah)), f)
	if base.F64_lt(r, float64(0)) != 0 {
		goto x
	}
	ai = r
y:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ai))
w:
	z = y
	goto v
x:
	ai = base.F64_add(r, ah)
	goto y
s:
	Fn10017(m, 42, 96824)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bM
	goto f
b:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(H)
	af = 37
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = af
	I = c + H
	b1 = *(*float64)(unsafe.Add(a, uint32(I)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = b1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(I)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ag
	bI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	bK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	Fn9106(m, b+800, b+240, b+224, b+208)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto g
p:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn10157(m, b+784, b+80, 97256, 6196704)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ad
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	G = c + aL
	b0 = *(*float64)(unsafe.Add(a, uint32(G)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = b0
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(G)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	bF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ae
	bH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	Fn9870(m, b+864, b+64, b+48, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
o:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	Fn8778(m, b+608, b+336)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(W+-1) {
		goto z
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+608))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto c
	}
	goto b
q:
	U = 37
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = U
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(D)
	E = c + D
	V = int64(*(*uint8)(unsafe.Add(a, uint32(E)+128)))
	bY = *(*float64)(unsafe.Add(a, uint32(E)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	bp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	br = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	Fn8733(m, b+656, b+128, b+112, b+96)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bt
	goto r
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Fn10157(m, b+768, b+304, 97256, 6196632)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	F = c + aI
	bZ = *(*float64)(unsafe.Add(a, uint32(F)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bZ
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(F)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Z
	bA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bE
	Fn9870(m, b+800, b+288, b+272, b+256)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto g
z:
	if W == 0 {
		goto b
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bz
	aG = Fn10003(m, b+320)
	a = m.M
	if aG == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ar, b, as, at, D, c, e, au, f, r, av, E, F, G, aw, ax int32
	var ay, H, g, az, h, s, aA, I, J, K, aB, aC, aD, aE, L, i int32
	var aF, j, t, aG, N, O, P, aH, aI, aJ, aK, Q, k, aL, l, u int32
	var aM, R, S, T, aN, aO, U, n, aP, o, v, aQ, V, W, X, aR int32
	var aS, aT, aU, Y, p, aV, q, w, aW, Z, aa, ab, aX, aY, aZ, a0 int32
	var a1 int32
	var d, a2, a3, a4, a5, ac, ad, ae, af, a6, a7, ag, a8, a9, ba, bb int64
	var bc, bd, be, bf, x, y, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, ah, ai, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, z, A, aj, ak, bG, bH, bI, bJ, bK, bL, bM, bN, al, am int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, B, C int64
	var an, ao, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ap, aq, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj float64
	ar = m.G0
	b = ar - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(as-(b+640)) < 131073 {
		goto b
	}
	Fn8678(m, b+640)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	D = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 == 7 {
		goto l
	}
	e = D
m:
	if e == 0 {
		f = D
		goto n
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = au
n:
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[3])))
	if int32(uint32(r)>>16) != f {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	E = c + av
	F = r & 65535
	G = F << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a3
	b9 = *(*float64)(unsafe.Add(a, uint32(E+G+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b9
o:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae
	af = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	Fn9870(m, b+528, b+448, b+432, b+416)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(ag+-1) {
		goto p
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto d
	}
e:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
q:
	m.G0 = b + 2688
	return
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(b8)
	goto m
c:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a5
	Fn9162(m, b+544, b+464, 264544, 3286320)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto o
d:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bb
	H = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l1)))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bc == 7 {
		goto r
	}
	g = H
s:
	if g == 0 {
		h = H
		goto t
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = az
t:
	if h == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[4])))
	if int32(uint32(s)>>16) != h {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	I = c + aA
	J = s & 65535
	K = J << 3
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bd
	cb = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cb
u:
	x = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bj
	Fn9870(m, b+608, b+368, b+352, b+336)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if aD == 0 {
		goto v
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	Fn9166(m, b+592, b+320, 97168, b+304, 3286464, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bp
	L = 0
	cc = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bq == 7 {
		goto w
	}
	i = L
x:
	if i == 0 {
		j = L
		goto y
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aF
y:
	if j == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[5])))
	if int32(uint32(t)>>16) != j {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	N = c + aG
	O = t & 65535
	P = O << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = br
	cd = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cd
z:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bv
	Fn9881(m, b+560, b+272, b+256)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if aJ == 0 {
		goto A
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	Fn9166(m, b+544, b+240, 127032, b+224, 3286608, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bB
	Q = 0
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bC == 7 {
		goto B
	}
	k = Q
C:
	if k == 0 {
		l = Q
		goto D
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aL
D:
	if l == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[6])))
	if int32(uint32(u)>>16) != l {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	R = c + aM
	S = u & 65535
	T = S << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bD
	cf = *(*float64)(unsafe.Add(a, uint32(R+T+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cf
E:
	z = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	aj = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	Fn9870(m, b+544, b+192, b+176, b+160)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bJ
	U = 0
	cg = *(*float64)(unsafe.Add(a, uint32(l1)))
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bK == 7 {
		goto F
	}
	n = U
G:
	if n == 0 {
		o = U
		goto H
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aP
H:
	if o == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[7])))
	if int32(uint32(v)>>16) != o {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	V = c + aQ
	W = v & 65535
	X = W << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bL
	ch = *(*float64)(unsafe.Add(a, uint32(V+X+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ch
I:
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	Fn9881(m, b+544, b+128, b+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bR
	aT = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if aT == 0 {
		goto J
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	Fn9166(m, b+544, b+96, 127056, b+80, 3286824, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bX
	Y = 0
	ci = *(*float64)(unsafe.Add(a, uint32(l1)))
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bY == 7 {
		goto K
	}
	p = Y
L:
	if p == 0 {
		q = Y
		goto M
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aV
M:
	if q == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[8])))
	if int32(uint32(w)>>16) != q {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	Z = c + aW
	aa = w & 65535
	ab = aa << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bZ
	cj = *(*float64)(unsafe.Add(a, uint32(Z+ab+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cj
k:
	B = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	an = 4681570977488830464
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto q
p:
	if ag == 0 {
		goto e
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a9
	ay = Fn10003(m, b+400)
	a = m.M
	if ay == 0 {
		goto e
	}
	goto d
r:
	g = base.I32_trunc_sat_f64_u(ca)
	goto s
f:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	Fn9162(m, b+544, b+384, 269176, 3286392)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto u
J:
	Fn10017(m, 42, 96824)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	i = base.I32_trunc_sat_f64_u(cc)
	goto x
g:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	Fn9162(m, b+544, b+288, 269568, 3286536)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto z
B:
	k = base.I32_trunc_sat_f64_u(ce)
	goto C
h:
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bF
	Fn9162(m, b+544, b+208, 268080, 3286680)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto E
F:
	n = base.I32_trunc_sat_f64_u(cg)
	goto G
i:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	Fn9162(m, b+544, b+144, 279880, 3286752)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto I
K:
	p = base.I32_trunc_sat_f64_u(ci)
	goto L
j:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b1
	Fn9162(m, b+544, b+64, 245008, 3286896)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1379(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, b, an, ao, x, c, d, ap, e, q, aq, y, z, A, ar, as int32
	var B, at, C, f, au, g, r, av, D, E, F, aw, ax, ay, az, G int32
	var aA, H, h, aB, i, s, aC, I, J, K, aD, aE, L, j, aF, k int32
	var t, aG, N, O, P, aH, aI, aJ, aK, Q, aL, R, l, aM, n, u int32
	var aN, S, T, U, aO, aP, aQ, aR, aS int32
	var o, aT, aU, aV, aW, v, aX, aY, aZ, p, a0, a1, a2, a3, V, a4 int64
	var W, a5, a6, X, Y, Z, a7, a8, aa, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, ab, ac, bj, bk, bl, bm, bn, bo, ad, bp, ae, bq, br int64
	var af, ag, ah, bs, bt, ai, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var aj, ak, bE, bF, al int64
	var bG, bH, bI, w, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS float64
	_ = at
	am = m.G0
	b = am - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto n
	}
	d = x
o:
	if d == 0 {
		e = x
		goto p
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = ap
p:
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[9])))
	if int32(uint32(q)>>16) != e {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	y = c + aq
	z = q & 65535
	A = z << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	bH = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bH
q:
	v = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	if v == 0 {
		goto e
	}
	if v != 7 {
		goto r
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		goto e
	}
r:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	Fn10157(m, b+448, b+352, 97528, 3245856)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+448))
	p = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if p != 1 {
		goto s
	}
	if base.F64_eq(w, float64(47)) != 0 {
		goto f
	}
	if base.F64_eq(w, float64(48)) != 0 {
		goto g
	}
b:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 2560
	return
a:
	return
n:
	d = base.I32_trunc_sat_f64_u(bG)
	goto o
d:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	Fn9162(m, b+448, b+368, 245536, 3245784)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto q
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
e:
	Fn10017(m, 42, 96968)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bl == 7 {
		goto v
	}
	j = L
w:
	if j == 0 {
		k = L
		goto x
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aF
x:
	if k == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[10])))
	if int32(uint32(t)>>16) != k {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	N = c + aG
	O = t & 65535
	P = O << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	bP = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bP
y:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	bp = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	if base.I32_wrap_i64(ad) == 0 {
		goto t
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = br
	af = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	Fn9303(m, b+480, b+320, b+304, 1558171334)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if base.I32_wrap_i64(ag) != 4 {
		goto z
	}
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	bs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bt
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	Fn9070(m, b+464, 1, b+272, b+256)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
A:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	Fn9166(m, b+448, b+240, 125312, b+224, 3246216, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	R = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA == 7 {
		goto B
	}
	l = R
C:
	if l == 0 {
		n = R
		goto D
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aM
D:
	if n == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[11])))
	if int32(uint32(u)>>16) != n {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	S = c + aN
	T = u & 65535
	U = T << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bB
	bS = *(*float64)(unsafe.Add(a, uint32(S+U+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bS
j:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	Fn9881(m, b+448, b+192, b+176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
k:
	if base.I32_wrap_i64(p) != 1 {
		goto b
	}
	if B != 48 {
		goto b
	}
	goto g
f:
	C = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0 == 7 {
		goto E
	}
	f = C
F:
	if f == 0 {
		g = C
		goto G
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = au
G:
	if g == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[12])))
	if int32(uint32(r)>>16) != g {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	D = c + av
	E = r & 65535
	F = E << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	bK = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bK
H:
	V = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a4
	if base.I32_wrap_i64(V) == 0 {
		goto u
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	X = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	Fn9303(m, b+480, b+144, b+128, 1558171334)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if base.I32_wrap_i64(Y) != 4 {
		goto I
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	Fn9070(m, b+464, 1, b+96, b+80)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
J:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	Fn9166(m, b+448, b+64, 125312, b+48, 3246000, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	H = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto K
	}
	h = H
L:
	if h == 0 {
		i = H
		goto M
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aB
M:
	if i == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[13])))
	if int32(uint32(s)>>16) != i {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	I = c + aC
	J = s & 65535
	K = J << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	bN = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bN
N:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn9881(m, b+448, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
s:
	B = base.I32_trunc_sat_f64_u(w)
	at = base.B2i32(base.I32_wrap_i64(p) != 1)
	if base.I32_wrap_i64(p) != 1 {
		goto k
	}
	if B != 47 {
		goto k
	}
	goto f
E:
	f = base.I32_trunc_sat_f64_u(bJ)
	goto F
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	Fn9162(m, b+448, b+160, 245536, 3245928)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto H
I:
	if Y == 1 {
		G = b + 480
		goto O
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	Fn9067(m, b+448, b+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = b + 448
O:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	bL = *(*float64)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bL, float64(-1))
	goto J
K:
	h = base.I32_trunc_sat_f64_u(bM)
	goto L
m:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	Fn9162(m, b+448, b+32, 265728, 3246072)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto N
v:
	j = base.I32_trunc_sat_f64_u(bO)
	goto w
h:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	Fn9162(m, b+448, b+336, 245536, 3246144)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto y
z:
	if ag == 1 {
		Q = b + 480
		goto P
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	Fn9067(m, b+448, b+288)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Q = b + 448
P:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	bQ = *(*float64)(unsafe.Add(a, uint32(Q)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bQ, float64(-1))
	goto A
B:
	l = base.I32_trunc_sat_f64_u(bR)
	goto C
i:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	Fn9162(m, b+448, b+208, 265744, 3246288)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1438(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var aa, a, ab, ac, f, ad, ae, d, e, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD int32
	var c, aE, aF, g, aG, aH, aI, h, i, aJ, aK, j, k, aL, aM, l int64
	var n, aN, aO, o, p, aP, aQ, q, r, aR, aS, s, t, aT, aU, u int64
	var v, aV, aW, w, x, aX, aY, y, z, aZ, a0, A, B, a1, a2, C int64
	var D, a3, a4, E, F, G, a5, a6, a7, H, a8, a9, I, J, K, L int64
	var ba, bb, bc, bd, be, bf, bg, bh, N, O, bi, bj, bk, bl, bm, bn int64
	var P, Q, R, S, bo, bp, bq, br, T, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, U, V, bE, bF int64
	var W, X, Y, Z float64
	aa = m.G0
	a = aa - 3200
	m.G0 = a
	if 33030144 <= uint32(a+1152) {
		goto d
	}
	ab = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ab-(a+1152)) < 131073 {
		goto d
	}
	Fn8678(m, a+1152)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	c = 0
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
	Fn9120(m, a+1136, 2)
	b = m.M
	f = 0
	ad = *(*int32)(unsafe.Add(b, _consts[0]))
	ae = int32(*(*uint8)(unsafe.Add(b, _consts[14])))
	d = Fn10049(m, ae, 72)
	b = m.M
	e = ad + d
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	aE = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aF
	Fn10109(m, d, f, a+736)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_convert_i32_u(d)
	g = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = g
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aI
	Fn9309(m, l0, a+720, a+704)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = h
	i = 4683247182965374976
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = i
	aJ = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = h
	Fn8736(m, a+1008, a+688, a+672)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	j = 4689173275761180672
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = k
	aL = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = k
	Fn8736(m, a+1008, a+656, a+640)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = 4692460952967184384
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = n
	aN = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = n
	Fn8736(m, a+1008, a+624, a+608)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = 4688250785505476608
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = p
	aP = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = p
	Fn8736(m, a+1008, a+592, a+576)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = 4692392783246262272
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = r
	aR = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = r
	Fn8736(m, a+1008, a+560, a+544)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	s = 4692393058124169216
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = t
	aT = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = t
	Fn8736(m, a+1008, a+528, a+512)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	u = 4691503553217298432
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = v
	aV = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = v
	Fn8736(m, a+1008, a+496, a+480)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = 4692529809882873856
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = x
	aX = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	Fn8736(m, a+1008, a+464, a+448)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = 4681413747326058496
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = z
	aZ = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = z
	Fn8736(m, a+1008, a+432, a+416)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = 4692535170002059264
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = B
	a1 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = B
	Fn8736(m, a+1008, a+400, a+384)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = 4692535444879966208
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = D
	a3 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = D
	Fn8736(m, a+1008, a+368, a+352)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = 4681370866372575232
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = F
	Fn9239(m, a+1008, a+336, -498112278)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = G
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = a5
	if base.I32_wrap_i64(G) != 6 {
		goto g
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a7
	Fn8778(m, a+816, a+240)
	b = m.M
	H = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if 1 < uint64(H+-1) {
		goto h
	}
	W = *(*float64)(unsafe.Add(b, uint32(a)+816))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto e
	}
f:
	P = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = Q
	R = 4692513179769503744
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = P
	bo = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	bp = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bo
	Fn9870(m, a+1104, a+128, a+112, a+96)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
i:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = br
j:
	T = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if 1 < uint64(T+-1) {
		goto k
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto b
	}
c:
	m.G0 = a + 3200
	return
a:
	return
g:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bh
	Fn10157(m, a+1056, a+320, 96720, 6249048)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = N
	O = 4692513179769503744
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = O
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	bn = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bm
	Fn9876(m, a+1120, a+304, a+288, a+272, a+256)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto j
e:
	I = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = I
	Fn10157(m, a+1072, a+208, 96720, 4405632)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = K
	L = 4692513179769503744
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = L
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	bf = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = be
	Fn9876(m, a+1104, a+192, a+176, a+160, a+144)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto i
h:
	if H == 0 {
		goto f
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a9
	as = Fn10003(m, a+224)
	b = m.M
	if as == 0 {
		goto f
	}
	goto e
l:
	Fn10017(m, 42, 96824)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bu = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bx
	Fn10157(m, a+1088, a+64, 510456, 4405704)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(a)+1112))
	if aA == 0 {
		goto l
	}
	by = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bB
	Fn9166(m, a+1008, a+48, 452960, a+32, 4405776, 1)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bD
	U = 4692513179769503744
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = V
	bE = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bF
	*(*int64)(unsafe.Add(b, uint32(a))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = V
	Fn8736(m, a+1008, a+16, a)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
k:
	if T == 0 {
		goto c
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bt
	ay = Fn10003(m, a+80)
	b = m.M
	if ay == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn3054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, g, o, e, d, T, p, U, V, q, r, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, s, t, ah, ai, aj, ak, al int32
	var i, j, u, am, an, ao, ap, aq, ar, as, at, au, av int32
	var c, v, l, w, aw, x, y, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var z, A, k, aG, aH, aI, aJ, aK, aL, B, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, C, D, n, aY, aZ, a0, a1, E, f, F int64
	var G, a2, a3, H, a4, a5, a6, a7, a8, a9, ba, bb, I, J, h, K int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, L, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, N, O, bB, bC, bD, bE int64
	var P int64
	var bF, bG, bH, bI, bJ, bK float64
	Q = m.G0
	b = Q - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+896)) < 131073 {
		goto b
	}
	Fn8678(m, b+896)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	o = 3
	e = Fn10114(m, l1, o)
	a = m.M
	d = g + e
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bF
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < uint32(o) {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	bG = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bG
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	p = g + T
	w = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[15]))))
	bH = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	aw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	Fn10157(m, b+848, b+544, 127168, 5549640)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	ax = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	Fn9876(m, b+720, b+528, b+512, b+496, b+480)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(q)
	r = g + q
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[17]))))
	bI = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aF
	Fn10157(m, b+720, b+464, 206696, 5549712)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = A
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	Fn9870(m, b+816, b+448, b+432, b+416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	Fn10157(m, b+880, b+400, 750368, 5549784)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if Z != 1 {
		goto g
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
	Fn10157(m, b+720, b+384, 750368, 5549856)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	aM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aM
	if B&4294967167 != 67 {
		goto h
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aO
i:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if aT&4294967167 != 67 {
		goto j
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aV
k:
	C = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = D
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4694692961571569664
	aY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	Fn10143(m, b+864, 5, b+624)
	a = m.M
l:
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	G = 4680774381314506752
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	Fn9511(m, b+800, b+336, b+320, b+304, b+288)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bJ
	H = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	if l&4294967295 == 0 {
		goto n
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	Fn9166(m, b+720, b+272, 137896, b+256, 5549928, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	Fn10157(m, b+720, b+240, 721928, 5550000)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	Fn10157(m, b+720, b+224, 747752, 5550072)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	K = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = K
	if h == 0 {
		goto c
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+848))
	s = base.I32_trunc_sat_f64_u(bK)
	if h != 7 {
		goto o
	}
	if s == 0 {
		goto c
	}
o:
	t = *(*int32)(unsafe.Add(a, _consts[19]))
	ah = Fn10113(m, t+6130, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(ah)
	if base.I32_wrap_i64(h) != 72 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g+s)+12))
	if ai == 0 {
		goto q
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	Fn10157(m, b+752, b+144, 111680, 5550504)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	Fn9870(m, b+768, b+128, b+112, b+96)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bq
r:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	Fn10157(m, b+720, b+32, 721928, 5550576)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	aq = Fn10113(m, t+6131, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if ar == 0 {
		goto s
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn9166(m, b+832, b+16, 721656, b, 5551512, 1)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		P = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
		*(*int64)(unsafe.Add(a, uint32(l0))) = P
		m.G0 = b + 2944
		return
	}
a:
	return
g:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a1
	goto l
h:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	Fn9072(m, b+720, b+368)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto i
j:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	Fn9072(m, b+720, b+352)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto k
s:
	Fn10017(m, 42, 96824)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 97192)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	br = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bs
	Fn10157(m, b+736, b+208, 111680, 6298008)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	Fn9870(m, b+784, b+192, b+176, b+160)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto r
q:
	al = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	i = Fn10049(m, al, 72)
	a = m.M
	j = g + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	u = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	bk = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	Fn10109(m, i, u, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(i)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	bm = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	Fn9301(m, b+768, b+64, b+48)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, R, h, d, f, S, T, U, k, l, V, n, W int32
	var X, Y, Z, aa, o, ab, p, ac, ad, ae, af, ag, q, ah, ai, aj int32
	var i, ak, al, am, j, an, ao, r, e, ap, aq, s, ar, as, t, g int32
	var u, at, au, av, aw, v, ax, ay, az int32
	var c, aA, aB, w, aC, aD, x, y, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, z, aN, aO, A, B, aP, aQ, aR, aS, aT, aU, aV, aW, aX, C int64
	var aY, aZ, D, a0, a1, a2, a3, a4, a5, E, a6, a7, a8, F, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, G, bl, bm, bn, bo, bp int64
	var H, I, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, J int64
	var bD, bE, K, L, N, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW float64
	O = m.G0
	b = O - 3040
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+992)) < 131073 {
		goto d
	}
	Fn8678(m, b+992)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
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
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aB
	Fn10157(m, b+976, b+672, 139696, 5285328)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if h|128 != 195 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+976))
	f = d + base.I32_trunc_sat_f64_u(bO)
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	switch S + -6 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 4:
		goto g
	}
b:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
c:
	m.G0 = b + 3040
	return
a:
	return
h:
	v = d + l1
	N = int64(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[20]))))
	bW = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	bF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	Fn10157(m, b+944, b+176, 186552, 5286048)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	Fn10157(m, b+912, b+160, 368, 5286120)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	Fn9870(m, l0, b+144, b+128, b+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
i:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	bD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	K = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	aw = Fn10130(m, b+208, b+192)
	a = m.M
	if aw != 0 {
		goto h
	}
	goto b
f:
	if h != 195 {
		goto j
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	q = af
k:
	if q != 99 {
		goto b
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = C
	aY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aZ
	D = 4683706229069971456
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = C
	ah = Fn10130(m, b+656, b+640)
	a = m.M
	if ah == 0 {
		goto b
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a1
	Fn10157(m, b+960, b+624, 368, 5285688)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a5
	Fn1994(m, b+896, l1, b+608, b+592)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = d + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1120)))
	bR = *(*float64)(unsafe.Add(a, uint32(i)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a6
	Fn10157(m, b+944, b+576, 487464, 5285760)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	bS = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bS
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a8
	F = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a9
	Fn10157(m, b+864, b+560, 101728, 5285832)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bf
	Fn9870(m, b+848, b+544, b+528, b+512)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = Fn10106(m, 0, 2)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bh
	Fn10157(m, b+832, b+496, 368, 5285904)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bj
	Fn10157(m, b+720, b+480, 128032, 5285976)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+728))
	r = 3
	Fn9120(m, b+816, r)
	a = m.M
	bU = *(*float64)(unsafe.Add(a, uint32(b)+816))
	e = d + base.I32_trunc_sat_f64_u(bU)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bk)
	ap = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ap)
	aq = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bT
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if s != 0 {
		goto l
	}
	ar = Fn10115(m, 695648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(ar)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	bl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bn
	Fn9394(m, b+720, b+464, 2457384, b+448)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
m:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bp
	Fn10112(m, j, 0, b+432)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+j))) = 1
	t = 4
	Fn9120(m, b+800, t)
	a = m.M
	bV = *(*float64)(unsafe.Add(a, uint32(b)+800))
	g = d + base.I32_trunc_sat_f64_u(bV)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 122161091
	H = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694222301875404800
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = H
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if u != 0 {
		goto n
	}
	at = Fn10115(m, 695688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(at)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	bq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bs
	Fn9394(m, b+720, b+416, 2457456, b+400)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
o:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bA
	Fn9876(m, b+720, b+384, b+368, b+352, b+336)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	goto c
g:
	if h != 195 {
		goto p
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	o = Z
q:
	if o != 105 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	aN = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	A = 4685546261779054592
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	ab = Fn10130(m, b+320, b+304)
	a = m.M
	if ab == 0 {
		goto b
	}
	p = d + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[20]))))
	bQ = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	aP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	Fn10157(m, b+944, b+288, 183536, 5285544)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	Fn10157(m, b+912, b+272, 368, 5285616)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	Fn9870(m, l0, b+256, b+240, b+224)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
e:
	if h != 195 {
		goto r
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	k = T
s:
	l = k & 65535
	if l == 110 {
		goto i
	}
	if l != 115 {
		goto b
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	aC = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	x = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	V = Fn10130(m, b+96, b+80)
	a = m.M
	if V == 0 {
		goto b
	}
	n = d + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[20]))))
	bP = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	aE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn10157(m, b+944, b+64, 188632, 5285400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	Fn10157(m, b+912, b+48, 368, 5285472)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
r:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	k = U
	goto s
p:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	o = aa
	goto q
j:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	q = ag
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(s)
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(u)
	goto o
}
func Fn3397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, ar, as, d, w, o, e, x, at, au, y int32
	var av, p, aw, ax, ay, z, az, aA, A, j, aB, k, q, aC, B, C int32
	var D, aD, aE, aF, l, i, aG, E, aH, aI, F, r, aJ, aK, aL, G int32
	var aM, aN, aO, H, aP, aQ, aR, aS, aT int32
	var c, aU, aV, aW, aX, I, J, aY, aZ, a0, a1, f, a2, a3, a4, a5 int64
	var g, K, L, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, N, O int64
	var bh, bi, bj, bk, bl, bm, P, Q, R, bn, S, bo, bp, s, T, U int64
	var bq, br, V, W, t, X, bs, bt, bu, bv, bw, n, h, u, Y, bx int64
	var by, Z, aa, ab, bz, bA, bB, bC, ac, ad, bD, ae, bE, bF, bG, v int64
	var bH, af, ag, bI, bJ, bK, bL, bM, bN, bO, bP, ah, ai, bQ, bR, bS int64
	var bT int64
	var bU, bV, aj, ak, bW, bX, bY, bZ, b0, b1, b2, al float64
	am = m.G0
	b = am - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+688)) < 131073 {
		goto l
	}
	Fn8678(m, b+688)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
l:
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
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	Fn10157(m, b+672, b+432, 268120, 6005616)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aX
	Fn10157(m, b+656, b+416, 143416, 6005688)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	bU = *(*float64)(unsafe.Add(a, uint32(b)+656))
	J = int64(*(*uint32)(unsafe.Add(a, uint32(b)+664)))
	if J == 72 {
		goto o
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	Fn9115(m, b+640, b+400)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	Fn10116(m, b+384)
	a = m.M
o:
	as = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	w = base.I32_trunc_sat_f64_u(bU)
	o = d + w
	e = as
p:
	if J != 72 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x <= e {
		goto c
	}
	if uint32(x) <= uint32(e) {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(at) <= uint32(e) {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+au+e<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
e:
	R = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	bn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bn
	if base.I32_wrap_i64(R) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(w)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	bo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	Fn9424(m, b+608, b+240, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
s:
	l = e + 1
f:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bp
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	T = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	i = base.I32_wrap_i64(T)
	if uint32(i+-80) < 12 {
		u = s
		goto m
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+624))
	U = 0
	if i == 72 {
		n = U
		goto g
	}
	if i == 195 {
		n = U
		goto g
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	Fn9115(m, b+528, b+224)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	Fn10116(m, b+208)
	a = m.M
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	E = base.I32_trunc_sat_f64_u(b0)
	t = *(*int64)(unsafe.Add(a, uint32(b)+616))
	X = t & 4294967295
	if X != 0 {
		goto t
	}
	if E == 0 {
		n = t
		goto g
	}
t:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	Fn8912(m, b+528, b+176)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	Fn9207(m, b+528, b+160)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	al = b1
	H = base.B2i32(X == 0) | base.B2i32(E != 0)
	af = bw
	ag = t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = al
	if ag != 0 {
		goto v
	}
	if H == 0 {
		goto w
	}
v:
	Fn10117(m)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	Fn9116(m, b+528, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
w:
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	Fn10157(m, b+528, b+64, 694200, 6005760)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	Fn10157(m, b+528, b+48, 183536, 6005832)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn10157(m, b+544, b+32, 593888, 6005904)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	Fn9887(m, b+528, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		e = l
		goto p
	}
a:
	return
d:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Q
	goto e
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if a8 != 0 {
		goto x
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(bW) == 0 {
		goto y
	}
x:
	Fn10117(m)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ba
	Fn9116(m, b+528, b+336)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
y:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bc
	A = 0
	bX = *(*float64)(unsafe.Add(a, uint32(l1)))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bd == 7 {
		goto z
	}
	j = A
A:
	if j == 0 {
		k = A
		goto B
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aB
B:
	if k == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[24])))
	if int32(uint32(q)>>16) != k {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	B = d + aC
	C = q & 65535
	D = C << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	bY = *(*float64)(unsafe.Add(a, uint32(B+D+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bY
C:
	N = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bm
	Fn9876(m, b+528, b+304, b+288, b+272, b+256)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 2736
	return
q:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	Fn9207(m, b+528, b+368)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a5
	bV = *(*float64)(unsafe.Add(a, uint32(b)+640))
	p = d + base.I32_trunc_sat_f64_u(bV)
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aw) < 3 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ax) <= 2 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+ay)+16))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
i:
	L = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(L+-1) {
		goto E
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		l = e
		goto f
	}
	goto c
r:
	if f&4398046511104 != 0 {
		y = b + 528
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
h:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	goto i
D:
	if g&4398046511104 != 0 {
		z = b + 496
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
E:
	if L == 0 {
		l = e
		goto f
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a7
	az = Fn10003(m, b+352)
	a = m.M
	if az == 0 {
		l = e
		goto f
	}
	goto c
z:
	j = base.I32_trunc_sat_f64_u(bX)
	goto A
n:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bg
	Fn9162(m, b+528, b+320, 872176, 6005976)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto C
j:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	al = b2
	H = 0
	af = bH
	ag = v
	goto u
b:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	bD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	if base.I32_wrap_i64(ad) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(F)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	bE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	Fn9424(m, b+560, b+192, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
F:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bG
	v = n
	goto j
k:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ac
	goto b
m:
	if i&-129 != 67 {
		goto G
	}
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	bx = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Fn9060(m, b+576, b+112, b+96)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	v = u
	goto j
g:
	if i != 72 {
		u = n
		goto m
	}
	F = base.I32_trunc_sat_f64_u(bZ)
	r = d + F
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aJ) < 2 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aK) <= 1 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+aL)+8))
	if h == 0 {
		goto k
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		G = b + 528
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
G:
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	bz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	Fn9878(m, b+528, b+144, b+128)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	v = u
	goto j
}
func Fn4012(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, A, ab, ac, ad, l, i, ae, af, ag, ah, B, d int32
	var C, u, ai, aj, ak, D, al, am, an, ao, ap, p, aq, E, ar, as int32
	var at, F, e, G, v, au, av, aw, H, ax, ay, az, aA, aB, q, aC int32
	var I, aD, aE int32
	var j, J, aF, aG, aH, aI, w, K, aJ, aK, aL, aM, aN, f, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, L, N int64
	var a4, O, a5, a6, a7, P, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, g, bl, bm, bn, bo, bp, Q, h, bq, x, R, br, bs int64
	var y, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, S, bL, bM, bN, bO, T, bP, bQ, bR, bS, r, n, bT int64
	var bU, bV, bW, bX int64
	var bY, c, U, bZ, b0, b1, s, b2, k, b3, b4, V, b5, z, b6, W float64
	var t, o, b7, X float64
	_, _, _ = ae, af, ar
	Y = m.G0
	b = Y - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+576)) < 131073 {
		goto k
	}
	Fn8678(m, b+576)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
k:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 4679240012837945344
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if J != 72 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(bY))))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ab)
	l = A
w:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	i = base.I32_wrap_i64(J)
	ae = base.B2i32(i != 72)
	af = base.B2i32(i&-129 != 67)
	w = 1
	c = float64(0)
	U = float64(65536)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = c
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = K
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if aJ != K {
		goto y
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_lt(c, bZ) != 0 {
		goto l
	}
c:
	X = float64(0)
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 2640
	return
a:
	return
v:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
	Fn9872(m, b+528, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	l = ad
	goto w
A:
	X = float64(1)
	goto z
l:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = c
	if i != 72 {
		goto B
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	d = base.I32_trunc_sat_f64_u(c)
C:
	if 2147483646 < uint32(d) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto n
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = base.I32_trunc_sat_f64_u(b0)
	u = l + C
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ai) <= uint32(d) {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aj) <= uint32(d) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l+ak+d<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = f
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a4
	if base.I32_wrap_i64(N) != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(C)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	Fn9424(m, b+496, b+304, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
E:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
f:
	P = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if w&4294967167 != 67 {
		goto F
	}
	if P&4294967167 != 67 {
		goto g
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	Fn10122(m, b+2624, b+256, b+240)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
o:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bk
	g = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	s = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if g&-129 != 67 {
		goto G
	}
	p = -32
H:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	if aq != base.I32_trunc_sat_f64_u(s) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26]))) = 0
I:
	E = p + 4
	if E != 0 {
		p = E
		goto H
	}
G:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = g
	ar = base.B2i32(g != 1)
	if g != 1 {
		goto p
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bl != 1 {
		goto p
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(s, b2) != 0 {
		goto c
	}
J:
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = c
	k = base.F64_add(c, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = k
	if i != 72 {
		goto K
	}
	if base.F64_gt(k, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto q
	}
	e = base.I32_trunc_sat_f64_u(k)
L:
	if 2147483646 < uint32(e) {
		goto r
	}
	if base.F64_ne(k, base.F64_convert_i32_u(e)) != 0 {
		goto r
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = base.I32_trunc_sat_f64_u(b3)
	v = l + G
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(au) <= uint32(e) {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(av) <= uint32(e) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int64)(unsafe.Add(a, uint32(l+aw+e<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto M
	}
	y = 1
	z = base.F64_reinterpret_i64(h)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = z
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if g&4294967167 != 67 {
		goto N
	}
	if S&4294967167 != 67 {
		goto i
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	Fn10122(m, b+2624, b+48, b+32)
	a = m.M
O:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	t = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	if r&-129 != 67 {
		n = r
		o = t
		goto t
	}
	q = -32
P:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	if aC != base.I32_trunc_sat_f64_u(t) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26]))) = 0
Q:
	I = q + 4
	if I != 0 {
		q = I
		goto P
	}
	n = r
	o = t
t:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = n
	if n != 1 {
		goto u
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bT != 1 {
		goto u
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(o, b7) == 0 {
		goto j
	}
R:
	goto A
y:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	ag = Fn10149(m, b+432, b+416)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		goto c
	}
	goto l
d:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = L
	goto e
B:
	if i&-129 != 67 {
		goto S
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	Fn9060(m, b+2624, b+368, b+352)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	goto f
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto T
	}
	B = 0
U:
	d = B
	goto C
T:
	B = -1
	goto U
n:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	Fn9878(m, b+512, b+336, b+320)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
D:
	if f&4398046511104 != 0 {
		D = b + 2624
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
S:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	Fn9878(m, b+2624, b+400, b+384)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a3
	goto f
g:
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	Fn9559(m, b+2624, b+288, b+272)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
	goto o
F:
	if w != 1 {
		goto g
	}
	if P != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(U, b1)
	goto o
p:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	as = Fn10149(m, b+224, b+208)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 1 {
		goto c
	}
	goto J
K:
	if i&-129 != 67 {
		goto V
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	Fn9060(m, b+2624, b+160, b+144)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bE
	goto h
q:
	if base.F64_gt(k, float64(0)) != 0 {
		goto W
	}
	F = 0
X:
	e = F
	goto L
W:
	F = -1
	goto X
r:
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	Fn9878(m, b+2624, b+128, b+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = by
	goto h
b:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(G)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	br = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	Fn9424(m, b+2624, b+96, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	y = bs
	z = b5
	goto s
M:
	if h&4398046511104 == 0 {
		goto Y
	}
	H = b + 2624
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	x = bq
	V = b4
Z:
	if base.I32_wrap_i64(x) != 0 {
		y = x
		z = V
		goto s
	}
	goto b
Y:
	x = int64(uint64(h)>>43) & 255
	V = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto Z
V:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	Fn9878(m, b+2624, b+192, b+176)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	goto h
i:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	Fn9559(m, b+2624, b+80, b+64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto O
N:
	if g != 1 {
		goto i
	}
	if S != 1 {
		goto i
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	W = base.F64_add(s, b6)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = W
	n = T
	o = W
	goto t
j:
	w = n
	c = base.F64_add(c, float64(2))
	U = o
	goto x
u:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	aD = Fn10149(m, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if uint32(aD) < 2 {
		goto R
	}
	goto j
	goto j
}
func Fn4232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, aN, aO, aP, aQ, c, e, aR, aS, aT, aU, H, I, J, aV int32
	var K, L, N, aW, aX, O, P, Q, aY, R, S, T, U, j, aZ, l int32
	var v, a0, V, W, X, Y, a1, Z, n, a2, o, w, a3, aa, ab, ac int32
	var a4, a5, a6, a7, ad, p, a8, q, x, a9, ae, af, ag, ba, bb, ah int32
	var k, bc, r, y, bd, ai, aj, ak, be, bf, bg, bh int32
	var d, al, am, bi, bj, an, bk, bl, bm, ao, bn, ap, aq, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, ar, z, as, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, s, bG, bH, bI, bJ, bK, bL, bM, bN, bO, A, bP, bQ, bR int64
	var at, bS, t, au, av, bT, bU, aw, bV, bW, bX, bY, ax, ay, bZ, b0 int64
	var az, b1, b2, b3, b4, b5, b6, b7, aA int64
	var b8, B, b9, f, aB, C, aC, g, aD, D, aE, ca, h, aF, E, aG float64
	var i, aH, F, aI, G, cb, cc, cd, aJ, aK, ce, cf, u, aL, cg, ch float64
	var ci float64
	aM = m.G0
	b = aM - 2720
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aN-(b+624)) < 131073 {
		goto c
	}
	Fn8678(m, b+624)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP == 0 {
		goto j
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al
	am = 4691558941115547648
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = am
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	Fn9303(m, b+576, b+384, b+368, 141616142)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	an = int64(*(*uint8)(unsafe.Add(a, uint32(e)+176)))
	b8 = *(*float64)(unsafe.Add(a, uint32(e)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	B = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = an
	bk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	Fn10157(m, b+528, b+352, 463240, 6228240)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(e)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = B
	bl = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bm
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(e)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ao
	bn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	Fn10157(m, b+464, b+336, 463256, 6228312)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if base.I32_wrap_i64(ap) == 4 {
		goto k
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aq&4294967295 != 4 {
		goto l
	}
k:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	Fn9070(m, b+448, 7, b+288, b+272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+456))
	z = bs
m:
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if base.I32_wrap_i64(as) == 4 {
		goto n
	}
	if z&4294967295 != 4 {
		goto o
	}
n:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bA
	Fn9070(m, b+2704, 7, b+224, b+208)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	s = bB
	G = ca
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = G
	U = 0
	cb = *(*float64)(unsafe.Add(a, uint32(l3)))
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bG == 7 {
		goto q
	}
	j = U
r:
	if j == 0 {
		l = U
		goto s
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	l = aZ
s:
	if l == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[27])))
	if int32(uint32(v)>>16) != l {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	V = c + a0
	W = v & 65535
	X = 3
	Y = W << (uint(X) % 32)
	*(*float64)(unsafe.Add(a, uint32(V+Y+v&65528)+8)) = G
	*(*uint8)(unsafe.Add(a, uint32(V+W+Y&524224))) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < uint32(X) {
		goto e
	}
	Fn10056(m, j)
	a = m.M
e:
	Z = 0
	cc = *(*float64)(unsafe.Add(a, uint32(l3)))
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bL == 7 {
		goto t
	}
	n = Z
u:
	if n == 0 {
		o = Z
		goto v
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a2
v:
	if o == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[28])))
	if int32(uint32(w)>>16) != o {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aa = c + a3
	ab = w & 65535
	ac = ab << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bM
	cd = *(*float64)(unsafe.Add(a, uint32(aa+ac+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = cd
w:
	A = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	if 1 < uint64(A+-1) {
		goto x
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto g
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 0
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = az
	ah = 0
	ci = *(*float64)(unsafe.Add(a, uint32(l3)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b1 == az {
		goto y
	}
	k = ah
z:
	if k == 0 {
		r = ah
		goto A
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	r = bc
A:
	if r == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[29])))
	if int32(uint32(y)>>16) != r {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ai = c + bd
	aj = y & 65535
	ak = aj << 3
	*(*int64)(unsafe.Add(a, uint32(ai+ak+y&65528)+8)) = 0
	be = 7
	*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))) = uint8(be)
	Fn10056(m, k)
	a = m.M
B:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bg == 0 {
		goto C
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
D:
	m.G0 = b + 2720
	return
a:
	return
j:
	Fn10017(m, 42, 96824)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if ap == 1 {
		H = b + 512
		goto E
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bu
	Fn9067(m, b+2704, b+320)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	H = b + 2704
E:
	f = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
G:
	if aq == 1 {
		K = b + 464
		goto H
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	Fn9067(m, b+416, b+304)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	K = b + 416
H:
	g = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
J:
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(N | J)
	z = ar
	goto m
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		I = 0
		goto K
	}
	aB = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aB)), f)
	if base.F64_lt(C, float64(0)) != 0 {
		goto L
	}
	aC = C
M:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
K:
	J = I
	goto G
L:
	aC = base.F64_add(C, aB)
	goto M
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		L = 0
		goto N
	}
	aD = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aD)), g)
	if base.F64_lt(D, float64(0)) != 0 {
		goto O
	}
	aE = D
P:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
N:
	N = L
	goto J
O:
	aE = base.F64_add(D, aD)
	goto P
o:
	if as == 1 {
		O = b + 576
		goto Q
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	Fn9067(m, b+2704, b+256)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	O = b + 2704
Q:
	h = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
S:
	if z == 1 {
		R = b + 448
		goto T
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	Fn9067(m, b+416, b+240)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	R = b + 416
T:
	i = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
V:
	s = 1
	G = base.F64_convert_i32_s(T | Q)
	goto p
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		P = 0
		goto W
	}
	aF = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aF)), h)
	if base.F64_lt(E, float64(0)) != 0 {
		goto X
	}
	aG = E
Y:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
W:
	Q = P
	goto S
X:
	aG = base.F64_add(E, aF)
	goto Y
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		S = 0
		goto Z
	}
	aH = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aH)), i)
	if base.F64_lt(F, float64(0)) != 0 {
		goto aa
	}
	aI = F
ab:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
Z:
	T = S
	goto V
aa:
	aI = base.F64_add(F, aH)
	goto ab
q:
	j = base.I32_trunc_sat_f64_u(cb)
	goto r
d:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bK
	Fn9166(m, b+2704, b+192, 454912, b+176, 4055208, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto e
t:
	n = base.I32_trunc_sat_f64_u(cc)
	goto u
f:
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bO
	Fn9162(m, b+2704, b+160, 317016, 4055280)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto w
g:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	ce = *(*float64)(unsafe.Add(a, uint32(e)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ce
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	bS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bS
	Fn10157(m, b+544, b+128, 431584, 4055352)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	Fn9870(m, b+592, b+112, b+96, b+80)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if base.B2i32(aw == 0) == 0 {
		goto ac
	}
	u = float64(1)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = u
	aL = float64(0)
	if base.F64_gt(u, aL)|base.F64_lt(u, aL) != 0 {
		goto b
	}
	ad = 0
	cg = *(*float64)(unsafe.Add(a, uint32(l3)))
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bV == 7 {
		goto ae
	}
	p = ad
af:
	if p == 0 {
		q = ad
		goto ag
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a8
ag:
	if q == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[30])))
	if int32(uint32(x)>>16) != q {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ae = c + a9
	af = x & 65535
	ag = af << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bW
	ch = *(*float64)(unsafe.Add(a, uint32(ae+ag+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = ch
ah:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	Fn9905(m, b+2704, b+48, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
x:
	if A == 0 {
		goto b
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	a5 = Fn10003(m, b+144)
	a = m.M
	if a5 == 0 {
		goto b
	}
	goto g
ac:
	cf = *(*float64)(unsafe.Add(a, uint32(b)+592))
	u = base.F64_convert_i32_u(base.B2i32(aw == 7) & base.B2i32(base.I32_trunc_sat_f64_u(cf) == 0))
	goto ad
ae:
	p = base.I32_trunc_sat_f64_u(cg)
	goto af
i:
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	Fn9162(m, b+2704, b+64, 214592, 4055424)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto ah
y:
	k = base.I32_trunc_sat_f64_u(ci)
	goto z
h:
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	Fn9166(m, b+2704, b+16, 214592, b, 4055496, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto B
C:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto D
}
func Fn4269(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, A, ab, ac, ad, l, i, ae, af, ag, ah, B, d int32
	var C, u, ai, aj, ak, D, al, am, an, ao, ap, p, aq, E, ar, as int32
	var at, F, e, G, v, au, av, aw, H, ax, ay, az, aA, aB, q, aC int32
	var I, aD, aE int32
	var j, J, aF, aG, aH, aI, w, K, aJ, aK, aL, aM, aN, f, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, L, N int64
	var a4, O, a5, a6, a7, P, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, g, bl, bm, bn, bo, bp, Q, h, bq, x, R, br, bs int64
	var y, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, S, bL, bM, bN, bO, T, bP, bQ, bR, bS, r, n, bT int64
	var bU, bV, bW, bX int64
	var bY, c, U, bZ, b0, b1, s, b2, k, b3, b4, V, b5, z, b6, W float64
	var t, o, b7, X float64
	_, _, _ = ae, af, ar
	Y = m.G0
	b = Y - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+576)) < 131073 {
		goto k
	}
	Fn8678(m, b+576)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
k:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 4679240012837945344
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if J != 72 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(bY))))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ab)
	l = A
w:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	i = base.I32_wrap_i64(J)
	ae = base.B2i32(i != 72)
	af = base.B2i32(i&-129 != 67)
	w = 1
	c = float64(0)
	U = float64(65536)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = c
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = K
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if aJ != K {
		goto y
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_lt(c, bZ) != 0 {
		goto l
	}
c:
	X = float64(0)
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 2640
	return
a:
	return
v:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
	Fn9872(m, b+528, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	l = ad
	goto w
A:
	X = float64(1)
	goto z
l:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = c
	if i != 72 {
		goto B
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	d = base.I32_trunc_sat_f64_u(c)
C:
	if 2147483646 < uint32(d) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto n
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = base.I32_trunc_sat_f64_u(b0)
	u = l + C
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ai) <= uint32(d) {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aj) <= uint32(d) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l+ak+d<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = f
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a4
	if base.I32_wrap_i64(N) != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(C)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	Fn9424(m, b+496, b+304, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
E:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
f:
	P = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if w&4294967167 != 67 {
		goto F
	}
	if P&4294967167 != 67 {
		goto g
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	Fn10122(m, b+2624, b+256, b+240)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
o:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bk
	g = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	s = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if g&-129 != 67 {
		goto G
	}
	p = -32
H:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	if aq != base.I32_trunc_sat_f64_u(s) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26]))) = 0
I:
	E = p + 4
	if E != 0 {
		p = E
		goto H
	}
G:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = g
	ar = base.B2i32(g != 1)
	if g != 1 {
		goto p
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bl != 1 {
		goto p
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(s, b2) != 0 {
		goto c
	}
J:
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = c
	k = base.F64_add(c, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = k
	if i != 72 {
		goto K
	}
	if base.F64_gt(k, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto q
	}
	e = base.I32_trunc_sat_f64_u(k)
L:
	if 2147483646 < uint32(e) {
		goto r
	}
	if base.F64_ne(k, base.F64_convert_i32_u(e)) != 0 {
		goto r
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = base.I32_trunc_sat_f64_u(b3)
	v = l + G
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(au) <= uint32(e) {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(av) <= uint32(e) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int64)(unsafe.Add(a, uint32(l+aw+e<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto M
	}
	y = 1
	z = base.F64_reinterpret_i64(h)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = z
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if g&4294967167 != 67 {
		goto N
	}
	if S&4294967167 != 67 {
		goto i
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	Fn10122(m, b+2624, b+48, b+32)
	a = m.M
O:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	t = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	if r&-129 != 67 {
		n = r
		o = t
		goto t
	}
	q = -32
P:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	if aC != base.I32_trunc_sat_f64_u(t) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26]))) = 0
Q:
	I = q + 4
	if I != 0 {
		q = I
		goto P
	}
	n = r
	o = t
t:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = n
	if n != 1 {
		goto u
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bT != 1 {
		goto u
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(o, b7) == 0 {
		goto j
	}
R:
	goto A
y:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	ag = Fn10149(m, b+432, b+416)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		goto c
	}
	goto l
d:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = L
	goto e
B:
	if i&-129 != 67 {
		goto S
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	Fn9060(m, b+2624, b+368, b+352)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	goto f
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto T
	}
	B = 0
U:
	d = B
	goto C
T:
	B = -1
	goto U
n:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	Fn9878(m, b+512, b+336, b+320)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
D:
	if f&4398046511104 != 0 {
		D = b + 2624
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
S:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	Fn9878(m, b+2624, b+400, b+384)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a3
	goto f
g:
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	Fn9559(m, b+2624, b+288, b+272)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
	goto o
F:
	if w != 1 {
		goto g
	}
	if P != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(U, b1)
	goto o
p:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	as = Fn10149(m, b+224, b+208)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 1 {
		goto c
	}
	goto J
K:
	if i&-129 != 67 {
		goto V
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	Fn9060(m, b+2624, b+160, b+144)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bE
	goto h
q:
	if base.F64_gt(k, float64(0)) != 0 {
		goto W
	}
	F = 0
X:
	e = F
	goto L
W:
	F = -1
	goto X
r:
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	Fn9878(m, b+2624, b+128, b+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = by
	goto h
b:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(G)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	br = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	Fn9424(m, b+2624, b+96, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	y = bs
	z = b5
	goto s
M:
	if h&4398046511104 == 0 {
		goto Y
	}
	H = b + 2624
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	x = bq
	V = b4
Z:
	if base.I32_wrap_i64(x) != 0 {
		y = x
		z = V
		goto s
	}
	goto b
Y:
	x = int64(uint64(h)>>43) & 255
	V = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto Z
V:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	Fn9878(m, b+2624, b+192, b+176)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	goto h
i:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	Fn9559(m, b+2624, b+80, b+64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto O
N:
	if g != 1 {
		goto i
	}
	if S != 1 {
		goto i
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	W = base.F64_add(s, b6)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = W
	n = T
	o = W
	goto t
j:
	w = n
	c = base.F64_add(c, float64(2))
	U = o
	goto x
u:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	aD = Fn10149(m, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if uint32(aD) < 2 {
		goto R
	}
	goto j
	goto j
}
func Fn4344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, A, ab, ac, ad, l, i, ae, af, ag, ah, B, d int32
	var C, u, ai, aj, ak, D, al, am, an, ao, ap, p, aq, E, ar, as int32
	var at, F, e, G, v, au, av, aw, H, ax, ay, az, aA, aB, q, aC int32
	var I, aD, aE int32
	var j, J, aF, aG, aH, aI, w, K, aJ, aK, aL, aM, aN, f, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, L, N int64
	var a4, O, a5, a6, a7, P, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, g, bl, bm, bn, bo, bp, Q, h, bq, x, R, br, bs int64
	var y, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, S, bL, bM, bN, bO, T, bP, bQ, bR, bS, r, n, bT int64
	var bU, bV, bW, bX int64
	var bY, c, U, bZ, b0, b1, s, b2, k, b3, b4, V, b5, z, b6, W float64
	var t, o, b7, X float64
	_, _, _ = ae, af, ar
	Y = m.G0
	b = Y - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+576)) < 131073 {
		goto k
	}
	Fn8678(m, b+576)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
k:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 4679240012837945344
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if J != 72 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(bY))))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ab)
	l = A
w:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	i = base.I32_wrap_i64(J)
	ae = base.B2i32(i != 72)
	af = base.B2i32(i&-129 != 67)
	w = 1
	c = float64(0)
	U = float64(65536)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = c
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = K
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if aJ != K {
		goto y
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_lt(c, bZ) != 0 {
		goto l
	}
c:
	X = float64(0)
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 2640
	return
a:
	return
v:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
	Fn9872(m, b+528, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	l = ad
	goto w
A:
	X = float64(1)
	goto z
l:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = c
	if i != 72 {
		goto B
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	d = base.I32_trunc_sat_f64_u(c)
C:
	if 2147483646 < uint32(d) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto n
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = base.I32_trunc_sat_f64_u(b0)
	u = l + C
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ai) <= uint32(d) {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aj) <= uint32(d) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l+ak+d<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = f
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a4
	if base.I32_wrap_i64(N) != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(C)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	Fn9424(m, b+496, b+304, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
E:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
f:
	P = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if w&4294967167 != 67 {
		goto F
	}
	if P&4294967167 != 67 {
		goto g
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	Fn10122(m, b+2624, b+256, b+240)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
o:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bk
	g = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	s = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if g&-129 != 67 {
		goto G
	}
	p = -32
H:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	if aq != base.I32_trunc_sat_f64_u(s) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26]))) = 0
I:
	E = p + 4
	if E != 0 {
		p = E
		goto H
	}
G:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = g
	ar = base.B2i32(g != 1)
	if g != 1 {
		goto p
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bl != 1 {
		goto p
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(s, b2) != 0 {
		goto c
	}
J:
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = c
	k = base.F64_add(c, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = k
	if i != 72 {
		goto K
	}
	if base.F64_gt(k, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto q
	}
	e = base.I32_trunc_sat_f64_u(k)
L:
	if 2147483646 < uint32(e) {
		goto r
	}
	if base.F64_ne(k, base.F64_convert_i32_u(e)) != 0 {
		goto r
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = base.I32_trunc_sat_f64_u(b3)
	v = l + G
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(au) <= uint32(e) {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(av) <= uint32(e) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int64)(unsafe.Add(a, uint32(l+aw+e<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto M
	}
	y = 1
	z = base.F64_reinterpret_i64(h)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = z
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if g&4294967167 != 67 {
		goto N
	}
	if S&4294967167 != 67 {
		goto i
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	Fn10122(m, b+2624, b+48, b+32)
	a = m.M
O:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	t = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	if r&-129 != 67 {
		n = r
		o = t
		goto t
	}
	q = -32
P:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	if aC != base.I32_trunc_sat_f64_u(t) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26]))) = 0
Q:
	I = q + 4
	if I != 0 {
		q = I
		goto P
	}
	n = r
	o = t
t:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = n
	if n != 1 {
		goto u
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bT != 1 {
		goto u
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(o, b7) == 0 {
		goto j
	}
R:
	goto A
y:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	ag = Fn10149(m, b+432, b+416)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		goto c
	}
	goto l
d:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = L
	goto e
B:
	if i&-129 != 67 {
		goto S
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	Fn9060(m, b+2624, b+368, b+352)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	goto f
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto T
	}
	B = 0
U:
	d = B
	goto C
T:
	B = -1
	goto U
n:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	Fn9878(m, b+512, b+336, b+320)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
D:
	if f&4398046511104 != 0 {
		D = b + 2624
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
S:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	Fn9878(m, b+2624, b+400, b+384)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a3
	goto f
g:
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	Fn9559(m, b+2624, b+288, b+272)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
	goto o
F:
	if w != 1 {
		goto g
	}
	if P != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(U, b1)
	goto o
p:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	as = Fn10149(m, b+224, b+208)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 1 {
		goto c
	}
	goto J
K:
	if i&-129 != 67 {
		goto V
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	Fn9060(m, b+2624, b+160, b+144)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bE
	goto h
q:
	if base.F64_gt(k, float64(0)) != 0 {
		goto W
	}
	F = 0
X:
	e = F
	goto L
W:
	F = -1
	goto X
r:
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	Fn9878(m, b+2624, b+128, b+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = by
	goto h
b:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(G)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	br = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	Fn9424(m, b+2624, b+96, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	y = bs
	z = b5
	goto s
M:
	if h&4398046511104 == 0 {
		goto Y
	}
	H = b + 2624
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	x = bq
	V = b4
Z:
	if base.I32_wrap_i64(x) != 0 {
		y = x
		z = V
		goto s
	}
	goto b
Y:
	x = int64(uint64(h)>>43) & 255
	V = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto Z
V:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	Fn9878(m, b+2624, b+192, b+176)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	goto h
i:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	Fn9559(m, b+2624, b+80, b+64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto O
N:
	if g != 1 {
		goto i
	}
	if S != 1 {
		goto i
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	W = base.F64_add(s, b6)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = W
	n = T
	o = W
	goto t
j:
	w = n
	c = base.F64_add(c, float64(2))
	U = o
	goto x
u:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	aD = Fn10149(m, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if uint32(aD) < 2 {
		goto R
	}
	goto j
	goto j
}
func Fn4377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, h, i, f, j, Q, R, S, T, d, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var c, k, al, am, an, ao, ap, aq, ar, l, as, at, au, av, aw, ax int64
	var ay, az, n, aA, o, p, q, r, aB, aC, s, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, t, a2, a3, a4, a5, a6, u, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, v, w, x, bk, bl, y, z, A int64
	var bm, bn, bo, bp, B, bq, br, bs, bt, bu, bv, C, D, E, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, F, G, bM, e, H, I, bN, J, K, bO, L, bP, g, bQ, bR float64
	var bS, bT float64
	N = m.G0
	b = N - 2976
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+912)) < 131073 {
		goto d
	}
	Fn8678(m, b+912)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	f = i & -129
	if f != 67 {
		goto b
	}
	j = h + l1
	bL = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bL
	k = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	al = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = al
	Fn10157(m, b+864, b+608, 468040, 4372728)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ar
	Fn9870(m, b+720, b+592, b+576, b+560)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(l+-1) {
		goto j
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+720))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	d = h + l1
	bM = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bM
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	aA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aA
	Fn10157(m, b+2960, b+496, 487464, 4372800)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = p
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = o
	if i == 1 {
		goto k
	}
	e = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = e
	H = float64(0)
	if base.F64_gt(e, H)|base.F64_lt(e, H) != 0 {
		goto m
	}
	if f == 67 {
		goto n
	}
	if f == 67 {
		goto o
	}
	I = float64(0)
p:
	L = I
	t = q
q:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = L
m:
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a2&4294967167 != 67 {
		goto r
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = a4
s:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4692154876417802240
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	bP = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4687006138342834176
	Fn10143(m, b+816, 3, b+656)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	Fn9876(m, b+2960, b+272, b+256, b+240, b+224)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	Fn9896(m, b+2960, b+208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bj
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 0
	w = v
	g = float64(0)
t:
	if w != 1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_add(bQ, float64(1))
v:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	A = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	bo = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	Fn9890(m, b+752, b+160, b+144, b+128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = B
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if bq != B {
		goto w
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_gt(bR, float64(0)) != 0 {
		goto f
	}
x:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_sub(float64(2), g)
	C = 4691797535138775040
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = E
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	by = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	Fn8883(m, b+848, b+80, b+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if bz != 1 {
		goto g
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if bA != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	bS = *(*float64)(unsafe.Add(a, uint32(b)+896))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_add(bS, bT)
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto z
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2976
	return
a:
	return
e:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto A
	}
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	Fn10004(m, l0, b+528, b+512)
	a = m.M
	goto c
j:
	if l == 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = at
	S = Fn10003(m, b+544)
	a = m.M
	if S == 0 {
		goto b
	}
	goto e
A:
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto c
k:
	e = float64(1)
	goto l
n:
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = r
	bN = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bN
	if r != 9 {
		goto B
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	Fn8778(m, b+704, b+416)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(s+-1) {
		goto C
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+704))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto h
	}
i:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	Fn8800(m, b+784, b+320, b+304)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
D:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a0
E:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+800))
	L = bO
	t = a1
	goto q
o:
	I = float64(1)
	goto p
B:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aO
	Fn10157(m, b+736, b+480, 97168, 6247104)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	Fn9870(m, b+800, b+464, b+448, b+432)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto E
h:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	Fn10157(m, b+768, b+384, 97168, 4372872)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	Fn9870(m, b+784, b+368, b+352, b+336)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto D
C:
	if s == 0 {
		goto i
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aE
	V = Fn10003(m, b+400)
	a = m.M
	if V == 0 {
		goto i
	}
	goto h
r:
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	Fn9072(m, b+2960, b+288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto s
u:
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	bk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	Fn9558(m, b+896, b+192, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto v
f:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	w = bv
	g = base.F64_add(g, float64(1))
	goto t
w:
	br = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	ag = Fn10149(m, b+112, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 1 {
		goto x
	}
	goto f
g:
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	Fn9558(m, b+832, b+48, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto y
z:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	goto c
}
func Fn5005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ar, b, as, at, au, av, f, h, aw, d, A, ax, ay, az, aA, aB int32
	var i, B, C, t, aC, aD, aE, D, aF, E, u, aG, aH, aI, aJ, aK int32
	var F, c, j, aL, k, v, aM, G, H, I, aN, aO, J, l, aP, n int32
	var w, aQ, K, L, N, aR, aS, O, o, aT, p, x, aU, P, Q, R int32
	var aV, aW, S, q, aX, r, y, aY, T, U, V, aZ, a0, W, g, a1 int32
	var s, z, a2, X, Y, Z, aa, a3, a4, a5, a6 int32
	var e, ab, a7, a8, ac, a9, ba, bb, bc, bd, be, bf, bg, ad, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, ae, af, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, ag, ah, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ai, ck, cl, cm, cn int64
	var aj, ak, co, al, am, cp, an, ao, ap, aq, cq, cr, cs, ct, cu, cv float64
	ar = m.G0
	b = ar - 2720
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(as-(b+592)) < 131073 {
		goto f
	}
	Fn8678(m, b+592)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ab+-1) {
		goto q
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 883120)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	Fn8752(m, b+576, b+456)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	f = b + 528
	h = b + 440
	aw = m.G0
	d = aw - 48
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if A == 6 {
		goto r
	}
	if A != 33 {
		goto s
	}
	bd = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = be
	Fn8721(m, d+32, d+16)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	Fn8779(m, f, d)
	a = m.M
i:
	m.G0 = d + 48
	ad = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(ad+-1) {
		goto t
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+528))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if ab == 0 {
		goto h
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	au = Fn10003(m, b+472)
	a = m.M
	if au == 0 {
		goto h
	}
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	co = *(*float64)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+base.I32_trunc_sat_f64_u(co))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[31]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(az)>>4) & 1)
	goto i
s:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto i
j:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = -2251799813685248
	bk = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	Fn9895(m, b+560, b+408, b+392, b+376, 0, b+520)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	i = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if i < 6 {
		goto b
	}
	if i&2147483519 == 67 {
		goto b
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+560))
	B = 0
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cp) != B) == B {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	an = *(*float64)(unsafe.Add(a, uint32(l3)))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+560))
	af = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if af != 1 {
		goto u
	}
	if ae != 1 {
		goto c
	}
	if base.F64_ne(ao, an) != 0 {
		goto c
	}
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aK == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cq = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if bR == 7 {
		goto w
	}
	j = F
x:
	if j == 0 {
		k = F
		goto y
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aL
y:
	if k == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[32])))
	if int32(uint32(v)>>16) != k {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	G = c + aM
	H = v & 65535
	I = H << 3
	*(*int64)(unsafe.Add(a, uint32(G+I+v&65528)+8)) = 0
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))) = uint8(aN)
z:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	J = 0
	cr = *(*float64)(unsafe.Add(a, uint32(l0)))
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bY == 7 {
		goto A
	}
	l = J
B:
	if l == 0 {
		n = J
		goto C
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aP
C:
	if n == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[33])))
	if int32(uint32(w)>>16) != n {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	K = c + aQ
	L = w & 65535
	N = L << 3
	*(*int64)(unsafe.Add(a, uint32(K+N+w&65528)+8)) = 0
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))) = uint8(aR)
D:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 0
	O = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if b5 == 7 {
		goto E
	}
	o = O
F:
	if o == 0 {
		p = O
		goto G
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aT
G:
	if p == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[34])))
	if int32(uint32(x)>>16) != p {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	P = c + aU
	Q = x & 65535
	R = Q << 3
	*(*int64)(unsafe.Add(a, uint32(P+R+x&65528)+8)) = 0
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))) = uint8(aV)
H:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 0
	S = 0
	ct = *(*float64)(unsafe.Add(a, uint32(l0)))
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cc == 7 {
		goto I
	}
	q = S
J:
	if q == 0 {
		r = S
		goto K
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = aX
K:
	if r == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[35])))
	if int32(uint32(y)>>16) != r {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	T = c + aY
	U = y & 65535
	V = U << 3
	*(*int64)(unsafe.Add(a, uint32(T+V+y&65528)+8)) = 0
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))) = uint8(aZ)
L:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ci
	W = 0
	cu = *(*float64)(unsafe.Add(a, uint32(l0)))
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cj == 7 {
		goto M
	}
	g = W
N:
	if g == 0 {
		s = W
		goto O
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	s = a1
O:
	if s == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[36])))
	if int32(uint32(z)>>16) != s {
		goto p
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	X = c + a2
	Y = z & 65535
	Z = 3
	aa = Y << (uint(Z) % 32)
	cv = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(X+aa+z&65528)+8)) = cv
	*(*uint8)(unsafe.Add(a, uint32(X+Y+aa&524224))) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < uint32(Z) {
		goto e
	}
	Fn10056(m, g)
	a = m.M
e:
	m.G0 = b + 2720
	return
t:
	if ad == 0 {
		goto k
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	aA = Fn10003(m, b+424)
	a = m.M
	if aA == 0 {
		goto k
	}
	goto j
c:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	Fn10157(m, b+544, b+296, 376, 6000504)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	D = i + -6
	if 27 < uint32(D) {
		goto d
	}
	if int32(1)<<(uint(D)%32)&134217731 == 0 {
		goto d
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	Fn8763(m, b+504, b+280)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+504))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+552))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+512))
	if ah != 1 {
		goto P
	}
	if ag != 1 {
		goto b
	}
	if base.F64_eq(ap, aq) != 0 {
		goto d
	}
	goto b
u:
	C = base.I32_wrap_i64(ae)
	t = base.I32_wrap_i64(af)
	if t&-129 != 67 {
		goto Q
	}
	if C&-129 == 67 {
		goto R
	}
Q:
	if t != C {
		goto c
	}
	if t != 4 {
		goto S
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	aC = Fn10146(m, b+360, b+344)
	a = m.M
	if aC != 0 {
		goto c
	}
	goto b
R:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = by
	aD = Fn10130(m, b+328, b+312)
	a = m.M
	if aD != 0 {
		goto b
	}
	goto c
S:
	if base.I32_trunc_sat_f64_u(ao) != base.I32_trunc_sat_f64_u(an) {
		goto c
	}
	goto b
d:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bM
	Fn8763(m, b+488, b+200)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	Fn9299(m, b+2704, b+184, b+168)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
P:
	E = base.I32_wrap_i64(ag)
	u = base.I32_wrap_i64(ah)
	if u&-129 != 67 {
		goto T
	}
	if E&-129 == 67 {
		goto U
	}
T:
	if u != E {
		goto b
	}
	if u != 4 {
		goto V
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bG
	aG = Fn10146(m, b+264, b+248)
	a = m.M
	if aG == 0 {
		goto d
	}
	goto b
U:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bK
	aH = Fn10130(m, b+232, b+216)
	a = m.M
	if aH == 0 {
		goto b
	}
	goto d
V:
	if base.I32_trunc_sat_f64_u(ap) == base.I32_trunc_sat_f64_u(aq) {
		goto d
	}
	goto b
v:
	Fn10017(m, 43, 262008)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j = base.I32_trunc_sat_f64_u(cq)
	goto x
l:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	Fn9166(m, b+2704, b+152, 702664, b+136, 6000576, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto z
A:
	l = base.I32_trunc_sat_f64_u(cr)
	goto B
m:
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b2
	Fn9166(m, b+2704, b+120, 702680, b+104, 6000648, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto D
E:
	o = base.I32_trunc_sat_f64_u(cs)
	goto F
n:
	b6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	Fn9166(m, b+2704, b+88, 702696, b+72, 6000720, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto H
I:
	q = base.I32_trunc_sat_f64_u(ct)
	goto J
o:
	cd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cg
	Fn9166(m, b+2704, b+56, 702720, b+40, 6000792, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto L
M:
	g = base.I32_trunc_sat_f64_u(cu)
	goto N
p:
	ck = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cn
	Fn9166(m, b+2704, b+24, 316048, b+8, 6000864, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, b, P, Q, d, g, h, R, S, T, U, V, W, X, Y, q int32
	var r, s, Z, aa, t, ab, ac, ad, ae, e, i, u, af, ag, ah, ai int32
	var aj, ak, al, am, f, j, v, an int32
	var c, w, ao, ap, aq, n, o, ar, x, y, z, A, B, as, at, au int64
	var av, C, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var k, D, p, aK, aL, aM, l, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, E, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, F, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, G, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, H, I, J, K, bX, L, N float64
	O = m.G0
	b = O - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+864)) < 131073 {
		goto f
	}
	Fn8678(m, b+864)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 2)
	a = m.M
	h = d + g
	bU = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = bU
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto m
	}
	Fn10056(m, g)
	a = m.M
m:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ap
	Fn10157(m, b+832, b+640, 225600, 4268400)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	n = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aq
	bV = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto n
	}
	Fn10056(m, g)
	a = m.M
n:
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = o
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ar
	if o == 0 {
		goto g
	}
	x = o
o:
	if x != 7 {
		goto p
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(bW) == 0 {
		goto g
	}
p:
	y = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	Fn10157(m, b+800, b+624, 435008, 4268544)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	as = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	Fn9870(m, b+720, b+608, b+592, b+576)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(C+-1) {
		goto q
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+720))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto h
	}
b:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	Fn10157(m, b+704, b+480, 317016, 4268472)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = D
	if k != 0 {
		x = k
		goto o
	}
g:
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = p
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aK
	if 1 < uint64(p+-1) {
		goto r
	}
	J = *(*float64)(unsafe.Add(a, uint32(l3)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto c
	}
i:
	l = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	aN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aN
	if l == 0 {
		goto j
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+800))
	s = base.I32_trunc_sat_f64_u(bX)
	if l != 7 {
		goto s
	}
	if s == 0 {
		goto j
	}
s:
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	aa = Fn10113(m, Z+3916, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aa)
	t = base.I32_wrap_i64(l)
	if t == 81 {
		goto t
	}
	if t != 72 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	if ab == 0 {
		goto v
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	Fn10157(m, b+752, b+240, 221528, 4269480)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	Fn9876(m, b+704, b+224, b+208, b+192, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aZ
w:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
k:
	m.G0 = b + 2912
	return
a:
	return
h:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aB
	Fn10157(m, b+768, b+544, 430568, 4268616)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	Fn9870(m, b+704, b+528, b+512, b+496)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
q:
	if C == 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ax
	U = Fn10003(m, b+560)
	a = m.M
	if U == 0 {
		goto b
	}
	goto h
c:
	q = 0
	r = Fn10106(m, q, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+r))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(r)
	goto i
r:
	if p == 0 {
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	Y = Fn10003(m, b+464)
	a = m.M
	if Y != 0 {
		goto i
	}
	goto c
l:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
	goto k
d:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	f = Fn10049(m, am, 72)
	a = m.M
	j = d + f
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f + 16
	v = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	bF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bG
	Fn10109(m, f, v, b+336)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	Fn10109(m, f, 1, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(f)
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	Fn8959(m, b+704, b+304, b+288, b+272, b+256)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bR
	goto l
j:
	Fn10017(m, 42, 97192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	Fn10157(m, b+736, b+64, 221528, 6242064)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto k
t:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bg
	Fn8778(m, b+672, b+448)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(F+-1) {
		goto x
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+672))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto e
	}
	goto d
v:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	e = Fn10049(m, ae, 72)
	a = m.M
	i = d + e
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e + 16
	u = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	Fn10109(m, e, u, b+160)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	Fn10109(m, e, 1, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(e)
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	Fn9194(m, b+704, b+128, b+112, b+96, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bc
	goto w
e:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	Fn10157(m, b+752, b+416, 221528, 4269552)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	Fn9876(m, b+704, b+400, b+384, b+368, b+352)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bu
	goto l
x:
	if F == 0 {
		goto d
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bi
	ag = Fn10003(m, b+432)
	a = m.M
	if ag == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn5288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var E, b, F, G, i, H, I, J, K, L, N, O, P, Q, R, j int32
	var S, T, U, V, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, ag int32
	var ah int32
	var c, k, ai, aj, l, n, o, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, g, ay, az, aA, aB, aC, aD, aE, p, aF, q int64
	var aG, r, s, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, e, t, u, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, v, w, d, bh, bi, bj int64
	var bk, bl, bm, x, bn, bo, bp, bq, br, bs, bt, bu, bv, y, z, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, A int64
	var h, bG, B, C, D, bH, bI, bJ float64
	E = m.G0
	b = E - 3040
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+992)) < 131073 {
		goto d
	}
	Fn8678(m, b+992)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if k != 1 {
		goto k
	}
	if base.F64_eq(h, float64(0)) != 0 {
		goto e
	}
	B = h
l:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_add(B, float64(-1))
m:
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ar
	Fn9878(m, b+976, b+448, b+432)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	Fn9878(m, b+944, b+416, b+400)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	Fn10157(m, b+848, b+384, 182856, 4393896)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g
	ay = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ay
	if 1 < uint64(g+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+960))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto f
	}
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag == 0 {
		goto o
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
c:
	m.G0 = b + 3040
	return
a:
	return
p:
	Fn10017(m, 42, 96824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = an
	Fn9067(m, b+848, b+464)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+848))
	B = bG
	goto l
h:
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = n
	o = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	Fn9070(m, b+960, 1, b+496, b+480)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto m
q:
	if i != 4 {
		goto g
	}
	goto h
e:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto r
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto c
k:
	i = base.I32_wrap_i64(k)
	switch i + -1 {
	case 0:
	default:
		goto g
	case 3:
		goto h
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto q
	}
	goto e
r:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto c
f:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	Fn10157(m, b+928, b+352, 149184, 4393968)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if Q != 0 {
		goto b
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.I32_trunc_sat_f64_u(bH) != 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	Fn10157(m, b+848, b+336, 3152, 4394040)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = p
	aF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aF
	j = base.I32_wrap_i64(p)
	if uint32(j&-5) < 3 {
		goto b
	}
	if j&-129 == 67 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = q
	aG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aG
	if base.I32_wrap_i64(q) == 0 {
		goto p
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = r
	s = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	aH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	Fn8916(m, b+912, b+320, b+304, 1841185875, 4394112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aJ&4294967167 != 67 {
		goto s
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aL
t:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	Fn10157(m, b+880, b+272, 182856, 6248256)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	Fn10157(m, b+864, b+256, 503728, 6248328)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if aU&4294967167 != 67 {
		goto u
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aW
v:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	Fn10157(m, b+832, b+224, 3152, 6248400)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	t = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	Fn8818(m, b+816, b+208, b+192, b+176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if a5&4294967167 != 67 {
		goto w
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a7
x:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bc&4294967167 != 67 {
		goto y
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
z:
	v = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = w
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4696019934667341824
	bh = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 4696020209545248768
	bj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 4696020346984202240
	bl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4696020415703678976
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4696020621862109184
	Fn10143(m, b+768, 9, b+528)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+920))
	f = base.I32_wrap_i64(x)
	if f == 58 {
		goto i
	}
	if f == 195 {
		goto i
	}
	if f != 67 {
		goto A
	}
i:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	Fn9281(m, b+752, b+128, b+112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if ad != 58 {
		goto B
	}
	y = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	bw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	by = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	Fn9241(m, b+672, b+32, b+16, 1841185875, b, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
n:
	if g == 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	O = Fn10003(m, b+368)
	a = m.M
	if O == 0 {
		goto b
	}
	goto f
s:
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	Fn9072(m, b+848, b+288)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto t
u:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	Fn9072(m, b+800, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto v
w:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	Fn9072(m, b+784, b+160)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto x
y:
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	Fn9072(m, b+672, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto z
A:
	if x != 1 {
		goto C
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if br == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
		bI = *(*float64)(unsafe.Add(a, uint32(b)+912))
		bJ = *(*float64)(unsafe.Add(a, uint32(b)+768))
		*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_add(bI, bJ)
		goto j
	}
C:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	Fn9558(m, b+752, b+96, b+80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto j
B:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	Fn9166(m, b+672, b+64, 392, b+48, 4394184, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
o:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto c
}
func Fn5522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, d, j, ac, g, ad, ae, af, ag, ah, o, ai, aj int32
	var ak, al, k, am, p, f, q, r, an, ao, s, e, ap, aq, t, ar int32
	var as, at, au, av, h, aw, ax, ay, az, u, v, aA, aB, aC, aD int32
	var c, w, x, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, y int64
	var aQ, aR, z, aS, aT, A, B, C, aU, aV, aW, aX, aY, D, E, F int64
	var G, aZ, a0, a1, H, a2, a3, a4, a5, a6, a7, I, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, J, K, i, bn, bo int64
	var bp, bq, l, br, bs, bt, L, N, bu, bv, O, bw, bx, by, P, bz int64
	var bA, bB, Q, R, S, T, U, bC, V, W, bD, bE, bF, bG, X int64
	var bH, bI, bJ, bK, bL, Y, bM, bN, bO, bP, bQ, bR, bS, n float64
	Z = m.G0
	b = Z - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+1040)) < 131073 {
		goto b
	}
	Fn8678(m, b+1040)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = d + l1
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	g = d + ac
	w = int64(*(*uint8)(unsafe.Add(a, uint32(g)+256)))
	bH = *(*float64)(unsafe.Add(a, uint32(g)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = w
	x = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[37]))))
	bI = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	aH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aF
	Fn9876(m, b+960, b+624, b+608, b+592, b+576)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aJ
	Fn10157(m, b+944, b+560, 183536, 6062280)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aL
	Fn10157(m, b+928, b+544, 111736, 6062352)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aP
	Fn9900(m, b+1024, b+528, b+512)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	o = d + ah
	bJ = *(*float64)(unsafe.Add(a, uint32(o)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bJ
	y = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	Fn10157(m, b+800, b+496, 487464, 6062424)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aR
	bK = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bK
	z = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if base.B2i32(z == 0) == 0 {
		goto d
	}
	Y = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(l1)
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	Fn10157(m, b+800, b+480, 183536, 6062496)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	Fn5512(m, b+800, b, b+464)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = C
	aU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aU
	if C&4294967167 != 67 {
		goto f
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aW
g:
	D = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = G
	Fn10143(m, b+896, 3, b+752)
	a = m.M
	k = Fn10106(m, 0, 2)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a0
	Fn10157(m, b+880, b+432, 128032, 6062568)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+880))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	p = 3
	Fn9120(m, b+864, p)
	a = m.M
	bN = *(*float64)(unsafe.Add(a, uint32(b)+864))
	f = d + base.I32_trunc_sat_f64_u(bN)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(a1)
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bM
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4695880296690614272
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(p)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if r != 0 {
		goto h
	}
	an = Fn10115(m, 888752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(an)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	Fn9394(m, b+800, b+416, 2602680, b+400)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
i:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	Fn10112(m, k, 0, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+k))) = 1
	s = 4
	Fn9120(m, b+848, s)
	a = m.M
	bO = *(*float64)(unsafe.Add(a, uint32(b)+848))
	e = d + base.I32_trunc_sat_f64_u(bO)
	ap = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695879540776370176
	bP = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bP
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(a7)
	aq = 1864
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(aq)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if t != 0 {
		goto j
	}
	ar = Fn10115(m, 888792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(ar)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	Fn9394(m, b+800, b+368, 2602752, b+352)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	Fn9876(m, b+800, b+336, b+320, b+304, b+288)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bm
	Fn9942(m, b+832, b+272, b+256)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	h = d + av
	bQ = *(*float64)(unsafe.Add(a, uint32(h)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bQ
	J = int64(*(*uint8)(unsafe.Add(a, uint32(h)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = J
	K = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = K
	bR = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bR
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	bq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	Fn9876(m, b+800, b+240, b+224, b+208, b+192)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = l
	br = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = br
	if l == 0 {
		goto l
	}
	if l != 7 {
		goto c
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.I32_trunc_sat_f64_u(bS) != 0 {
		goto c
	}
l:
	Fn10017(m, 42, 97192)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	Y = base.F64_convert_i32_u(base.B2i32(z != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bL) != 0))
	goto e
f:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	Fn9072(m, b+800, b+448)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(r)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	goto k
c:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	Fn10157(m, b+800, b+176, 183536, 6062640)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	Fn10157(m, b+800, b+160, 111736, 6062712)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bv
	u = 0
	v = Fn10106(m, u, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+v))) = u
	n = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = n
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	bw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	Fn9212(m, b+800, b+144, b+128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	Fn9212(m, b+800, b+112, b+96)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = n
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Q
	R = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = R
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = S
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = T
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	bC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	Fn8869(m, b+800, b+80, b+64, b+48)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = W
	bD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn9901(m, b+800, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 3088
	return
}
func Fn5676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var W, b, X, Y, g, h, i, Z, aa, ab, ac, ad, u, v, f, ae int32
	var af, ag, w, ah, ai, aj, ak, al, x, y, o, j, z, A, am, an int32
	var B, ao, ap, aq, ar, C, D, E, as, at, au, av, aw, ax, ay, az int32
	var k, l, F, G, aA, aB, aC, aD, aE int32
	var c, H, I, aF, aG, aH, aI, p, aJ, aK, aL, aM, q, aN, aO, aP int64
	var J, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, K, L, N, a0, O int64
	var P, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, e, bb, r, Q, bc int64
	var bd, s, d, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, R, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, S, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, T int64
	var bY, bZ, U, b0, n, b1, V, b2, t, b3, b4 float64
	_ = ap
	W = m.G0
	b = W - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+896)) < 131073 {
		goto e
	}
	Fn8678(m, b+896)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn10114(m, l2, 2)
	a = m.M
	i = g + h
	bY = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = bY
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto i
	}
	Fn10056(m, h)
	a = m.M
i:
	bZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = bZ
	I = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(I)
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto j
	}
	Fn10056(m, h)
	a = m.M
j:
	aF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aI
	Fn9900(m, b+736, b+640, b+624)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if p == 0 {
		goto f
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if p != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto f
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = U
l:
	q = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = q
	aN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aN
	if q == 0 {
		goto m
	}
	if q != 7 {
		goto g
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(b0) != 0 {
		goto g
	}
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab == 0 {
		goto n
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
c:
	m.G0 = b + 2944
	return
a:
	return
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aM
	Fn9900(m, b+864, b+608, b+592)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto l
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aT
	Fn9905(m, b+736, b+576, b+560)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aX
	Fn9905(m, b+736, b+544, b+528)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = 0
	v = Fn10106(m, u, 2)
	a = m.M
	f = g + v
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	aY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	Fn10157(m, b+736, b+512, 319032, 4994088)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = n
	K = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = L
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	Fn9212(m, b+736, b+496, b+480)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = n
	ag = 0
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	ah = Fn10113(m, w+8279, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ai == ag {
		goto o
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	Fn10157(m, b+816, b+464, 435952, 4994160)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	Fn9870(m, b+736, b+448, b+432, b+416)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = n
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x < 1 {
		goto q
	}
	y = 0
	o = g
	j = y
	z = x
	A = y
r:
	if uint32(z) <= uint32(j) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(am) <= uint32(j) {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+an)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto s
	}
	s = 1
	t = base.F64_reinterpret_i64(e)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = t
	if A&1 != 0 {
		goto t
	}
	ap = Fn10113(m, w+8278, h)
	a = m.M
t:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	Fn5676(m, b+736, b+352, aq, b+336, b+320, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = 1
	D = j + C
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if D < E {
		o = o + 8
		j = D
		z = E
		A = C
		goto r
	}
q:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	Fn10157(m, b+736, b+224, 664648, 4994232)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	bs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bs
	if base.I32_wrap_i64(R) != 7 {
		goto u
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(b3) == 0 {
		goto d
	}
u:
	at = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if at != 72 {
		goto v
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(l8)))
	au = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(b4))+12))
	if au == 0 {
		goto w
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	Fn10157(m, b+736, b+128, 111680, 4994304)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	Fn10157(m, b+784, b+112, 664648, 4994376)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l8)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	Fn9870(m, b+736, b+96, b+80, b+64)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE == 0 {
		goto x
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto c
n:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto c
o:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	Fn8739(m, b+736, b+400, b+384)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto p
b:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = n
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	bc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	Fn9424(m, b+736, b+368, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	s = bd
	t = b2
	goto h
s:
	if e&4398046511104 == 0 {
		goto y
	}
	B = b + 736
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	r = bb
	V = b1
z:
	if base.I32_wrap_i64(r) != 0 {
		s = r
		t = V
		goto h
	}
	goto b
y:
	r = int64(uint64(e)>>43) & 255
	V = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto z
v:
	bM = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	Fn10157(m, b+768, b+208, 111680, 6277056)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	Fn10157(m, b+752, b+192, 664648, 6277128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(l8)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bS
	Fn9870(m, b+848, b+176, b+160, b+144)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto d
w:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	Fn10157(m, b+832, b+48, 664648, 4994448)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	k = Fn10049(m, az, 72)
	a = m.M
	l = g + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	F = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + F
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	bH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	Fn10109(m, k, G, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(k)
	bJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bK = *(*int64)(unsafe.Add(a, uint32(l8)))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	Fn9301(m, b+736, b+F, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
x:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto c
}
func Fn5747(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, b, au, av, f, A, j, k, aw, ax, ay, az, aA, B, q, d int32
	var C, aB, aC, D, aD, r, aE, aF, aG, E, aH, aI, aJ, aK, aL, aM int32
	var o, n, aN, F, aO, aP, G, s, aQ, aR, aS, H, aT, aU, aV, I int32
	var aW, aX, aY int32
	var c, J, aZ, a0, K, L, a1, a2, a3, a4, g, a5, a6, a7, a8, h int64
	var N, O, a9, ba, bb, bc, bd, P, Q, l, R, S, be, bf, T, U int64
	var e, V, bg, bh, W, X, Y, bi, Z, bj, bk, t, aa, ab, bl, bm int64
	var ac, ad, u, ae, bn, bo, bp, bq, br, p, i, bs, v, af, bt, bu int64
	var w, x, ag, bv, bw, ah, ai, aj, bx, by, bz, bA, y, bB, ak, al int64
	var bC, bD, bE, bF, am, an int64
	var bG, ao, bH, bI, ap, aq, bJ, bK, bL, bM, bN, bO, ar, bP, z, bQ float64
	var as float64
	at = m.G0
	b = at - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+752)) < 131073 {
		goto k
	}
	Fn8678(m, b+752)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
k:
	c = 0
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	A = 3
	j = Fn10114(m, l1, A)
	a = m.M
	k = f + j
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = bG
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < uint32(A) {
		goto n
	}
	Fn10056(m, j)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, _consts[19]))
	ax = Fn10113(m, aw+7432, j)
	a = m.M
	ay = 6
	*(*uint8)(unsafe.Add(a, uint32(k)+48)) = uint8(ay)
	ao = base.F64_convert_i32_u(ax)
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ao
	Fn10056(m, j)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a0
	Fn10157(m, b+720, b+432, 622128, 4702416)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	bH = *(*float64)(unsafe.Add(a, uint32(b)+720))
	L = int64(*(*uint32)(unsafe.Add(a, uint32(b)+728)))
	if L == 72 {
		goto o
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a2
	Fn9115(m, b+704, b+416)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	Fn10116(m, b+400)
	a = m.M
o:
	B = base.I32_trunc_sat_f64_u(bH)
	q = f + B
	d = 0
p:
	if L != 72 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C <= d {
		goto c
	}
	if uint32(C) <= uint32(d) {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aB) <= uint32(d) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+aC+d<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
e:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bi
	if base.I32_wrap_i64(Y) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(B)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	Fn9424(m, b+672, b+192, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
s:
	o = d + 1
f:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bk
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	n = base.I32_wrap_i64(aa)
	if uint32(n+-80) < 12 {
		x = t
		goto l
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ab = 0
	if n == 72 {
		p = ab
		goto g
	}
	if n == 195 {
		p = ab
		goto g
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	Fn9115(m, b+624, b+176)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn10116(m, b+160)
	a = m.M
	bM = *(*float64)(unsafe.Add(a, uint32(b)+672))
	F = base.I32_trunc_sat_f64_u(bM)
	u = *(*int64)(unsafe.Add(a, uint32(b)+680))
	ae = u & 4294967295
	if ae != 0 {
		goto t
	}
	if F == 0 {
		p = u
		goto g
	}
t:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	Fn8912(m, b+624, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	Fn9207(m, b+624, b+112)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+632))
	bN = *(*float64)(unsafe.Add(a, uint32(b)+624))
	I = base.B2i32(ae == 0) | base.B2i32(F != 0)
	ak = br
	as = bN
	al = u
u:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = as
	if al != 0 {
		goto v
	}
	if I == 0 {
		goto w
	}
v:
	Fn10117(m)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	Fn9116(m, b+624, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
w:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	Fn10157(m, b+624, b+16, 622760, 4702488)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = an
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn9908(m, b+624, b)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		d = o
		goto p
	}
a:
	return
d:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	goto e
c:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if bb != 0 {
		goto x
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto y
	}
x:
	Fn10117(m)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bd
	Fn9116(m, b+624, b+352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
y:
	P = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = P
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = l
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	Fn8869(m, b+624, b+336, b+320, b+304)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+624))
	S = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bK
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto z
	}
	Fn10056(m, j)
	a = m.M
z:
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	Fn10157(m, b+624, b+288, 622488, 4702920)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = U
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	bg = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	Fn5748(m, b+624, b+272, j, b+256, b+240, b+224, b+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2800
	return
q:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a6
	Fn9207(m, b+624, b+384)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a8
	bI = *(*float64)(unsafe.Add(a, uint32(b)+704))
	r = f + base.I32_trunc_sat_f64_u(bI)
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aE) < 3 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aF) <= 2 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+aG)+16))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
i:
	O = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(O+-1) {
		goto B
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		o = d
		goto f
	}
	goto c
r:
	if g&4398046511104 != 0 {
		D = b + 624
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
h:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N
	goto i
A:
	if h&4398046511104 != 0 {
		E = b + 592
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
B:
	if O == 0 {
		o = d
		goto f
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ba
	aH = Fn10003(m, b+368)
	a = m.M
	if aH == 0 {
		o = d
		goto f
	}
	goto c
j:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+640))
	I = 0
	ak = bB
	as = bQ
	al = y
	goto u
l:
	if n&-129 != 67 {
		goto C
	}
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	bv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	Fn9060(m, b+640, b+64, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	y = x
	goto j
g:
	if n != 72 {
		x = p
		goto l
	}
	G = base.I32_trunc_sat_f64_u(bL)
	s = f + G
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aQ) < 2 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aR) < 2 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+aS)+8))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto D
	}
	w = 1
	z = base.F64_reinterpret_i64(i)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = z
	y = p
	goto j
b:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(G)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bt
	Fn9424(m, b+624, b+144, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+624))
	w = bu
	z = bP
	goto m
D:
	if i&4398046511104 == 0 {
		goto E
	}
	H = b + 624
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+624))
	v = bs
	ar = bO
F:
	if base.I32_wrap_i64(v) != 0 {
		w = v
		z = ar
		goto m
	}
	goto b
E:
	v = int64(uint64(i)>>43) & 255
	ar = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto F
C:
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	bx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	Fn9878(m, b+624, b+96, b+80)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bA
	y = x
	goto j
}
func Fn6925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, U, V, W, t, X, Y, Z, aa, ab, u, v, d int32
	var ac, ad, w, ae, af, ag, ah, ai, aj, ak, x, al, am, y, j, e int32
	var an, ao, ap, z, aq, ar, as, at, au, av, k, l, A, aw, ax, ay int32
	var B, C, f, az, D, aA, aB, aC, aD int32
	var c, aE, aF, aG, aH, g, aI, aJ, h, aK, aL, aM, aN, E, F, aO int64
	var aP, aQ, aR, aS, aT, G, H, aU, aV, I, J, aW, K, aX, aY, aZ int64
	var a0, a1, a2, a3, L, N, a4, a5, a6, a7, a8, a9, n, ba, bb, bc int64
	var bd, be, o, p, O, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, P, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, Q, bK, bL, bM, bN, bO, bP, bQ int64
	var q, bR, i, bS, bT, bU, r, s, bV, bW, bX float64
	R = m.G0
	b = R - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(S-(b+768)) < 131073 {
		goto c
	}
	Fn8678(m, b+768)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	c = 0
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
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aF
	Fn10157(m, b+752, b+544, 214592, 4550640)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aH
	Fn10157(m, b+624, b+528, 128032, 4550712)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	aI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aI
	if g == 0 {
		goto g
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if g != 7 {
		h = g
		i = q
		goto d
	}
	if base.I32_trunc_sat_f64_u(q) != 0 {
		h = g
		i = q
		goto d
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	t = W + l1
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[41]))))
	bR = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	h = aJ
	i = bR
d:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = i
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aN
	Fn10157(m, b+736, b+512, 593288, 4550784)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	Fn9870(m, b+704, b+496, b+480, b+464)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aT
	Fn10157(m, b+624, b+448, 139696, 4550856)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	aa = Fn10129(m, b+432, 102208, 10)
	a = m.M
	if aa == 0 {
		goto h
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aV
	Fn10157(m, b+624, b+416, 183536, 4550928)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = I
	u = 5
	Fn9120(m, b+688, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+688))
	d = v + base.I32_trunc_sat_f64_u(bS)
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681760093488807936
	bT = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bT
	aW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	ad = 707
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4693342142817370112
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = i
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(u)
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[43])))
	if w != 0 {
		goto i
	}
	ae = Fn10115(m, 595536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(ae)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	aX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aZ
	Fn9394(m, b+624, b+400, 2349240, b+384)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
k:
	m.G0 = b + 2816
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	Fn10157(m, b+624, b+368, 139696, 4551000)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	ah = Fn10129(m, b+352, 593960, 6)
	a = m.M
	if ah == 0 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	Fn10157(m, b+720, b+336, 368, 4551072)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	aj = Fn10129(m, b+320, 124480, 4)
	a = m.M
	if aj == 0 {
		goto b
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	Fn10157(m, b+624, b+304, 262976, 4551144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = n
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ba
	if n == 0 {
		goto e
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+720))
	x = base.I32_trunc_sat_f64_u(bU)
	if n != 7 {
		goto l
	}
	if x == 0 {
		goto e
	}
l:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bc
	Fn10157(m, b+688, b+288, 214592, 4551216)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = be
	Fn10157(m, b+624, b+272, 128032, 4551288)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if o == 0 {
		goto m
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if o != 7 {
		p = o
		s = r
		goto f
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		p = o
		s = r
		goto f
	}
m:
	p = 7
	s = float64(0)
f:
	y = 5
	Fn9120(m, b+672, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+672))
	e = j + base.I32_trunc_sat_f64_u(bV)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(p)
	an = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(an)
	ao = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(ao)
	ap = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4693363652013588480
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693363308416204800
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4693364545366786048
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	if z != 0 {
		goto n
	}
	aq = Fn10115(m, 595760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aq)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	bf = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	Fn9394(m, b+624, b+256, 2349312, b+240)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
o:
	if base.I32_wrap_i64(n) != 72 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(j+x)+12))
	if as == 0 {
		goto q
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	Fn10157(m, b+656, b+160, 111680, 4551360)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	Fn9870(m, b+624, b+144, b+128, b+112)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bG
	B = 3
	Fn9120(m, b+624, B)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bI
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+688))
	f = C + base.I32_trunc_sat_f64_u(bW)
	az = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693365232561553408
	bX = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bX
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = i
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(B)
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[45])))
	if D != 0 {
		goto r
	}
	aA = Fn10115(m, 595832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aA)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	bK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	Fn9394(m, b+624, b+48, 2349384, b+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
s:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	Fn6919(m, l0, l1, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto k
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(w)
	goto j
n:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(z)
	goto o
p:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	Fn10157(m, b+640, b+224, 111680, 6259920)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bC
	Fn9870(m, b+624, b+208, b+192, b+176)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
q:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	k = Fn10049(m, av, 72)
	a = m.M
	l = j + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	Fn10109(m, k, A, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(k)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	bs = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	Fn9301(m, b+624, b+80, b+64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(D)
	goto s
}
func Fn7461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ap, b, aq, ar, s, d, as, D, at, E, au, av, e, aw, ax, ay int32
	var az, aA, aB, aC, aD int32
	var g, aE, aF, F, t, aG, o, G, aH, aI, aJ, aK, aL, H, aM, I int64
	var aN, aO, p, J, K, L, N, aP, u, h, O, P, Q, aQ, v, R int64
	var S, T, aR, w, aS, aT, aU, aV, aW, aX, aY, aZ, a0, q, U, V int64
	var W, X, a1, x, Y, Z, aa, a2, y, ab, ac, ad, ae, a3, z, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, r, af, ag, ah, ai, bd, A, aj int64
	var ak, al, be, B, am, an, ao, bf, C, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br int64
	var bs, i, bt, bu, f, bv, bw, bx, j, c, by, k, l, bz, n float64
	ap = m.G0
	b = ap - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aq-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aF
	bs = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	F = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+544, 4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = s + base.I32_trunc_sat_f64_u(bt)
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aG)
	as = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(t)
	D = base.I32_wrap_i64(F)
	if D != 0 {
		goto u
	}
	o = 7
v:
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681573176512086016
	bu = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bu
	if D != 0 {
		goto w
	}
	f = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = f
	at = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(at)
	E = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	if E != 0 {
		goto y
	}
	au = Fn10115(m, 183600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(au)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	Fn9394(m, b+496, b+264, 2169960, b+248)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
z:
	e = s + l1
	bv = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bv
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aL
	H = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	Fn10157(m, b+496, b+232, 99488, 2784912)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bw
	I = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = I
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	bx = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bx
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	Fn10157(m, b+496, b+216, 97168, 2784984)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	J = *(*int64)(unsafe.Add(a, uint32(b)+504))
	K = J + -1
	if 3 < uint64(K) {
		goto b
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto A
	}
	L = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(L) {
		goto B
	}
	N = L
C:
	u = N
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = *(*int64)(unsafe.Add(a, uint32(b)+584))
	O = h + -1
	if 3 < uint64(O) {
		goto c
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto D
	}
	P = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(P) {
		goto E
	}
	Q = P
F:
	v = Q
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674257520
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	R = t + -1
	if 3 < uint64(R) {
		goto d
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto G
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto H
	}
	T = S
I:
	w = T
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	by = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = by
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	Fn10157(m, b+496, b+152, 127032, 2785056)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	U = *(*int64)(unsafe.Add(a, uint32(b)+504))
	V = U + -1
	if 3 < uint64(V) {
		goto e
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto J
	}
	W = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(W) {
		goto K
	}
	X = W
L:
	x = X
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	Y = h + -1
	if 3 < uint64(Y) {
		goto f
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto M
	}
	Z = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Z) {
		goto N
	}
	aa = Z
O:
	y = aa
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674227656
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ac = ab + -1
	if 3 < uint64(ac) {
		goto g
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto P
	}
	ad = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ad) {
		goto Q
	}
	ae = ad
R:
	z = ae
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	bz = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bz
	bb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	Fn10157(m, b+496, b+88, 127056, 2785128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	n = *(*float64)(unsafe.Add(a, uint32(b)+496))
	af = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ag = af + -1
	if 3 < uint64(ag) {
		goto h
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto S
	}
	ah = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ah) {
		goto T
	}
	ai = ah
U:
	A = ai
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	aj = h + -1
	if 3 < uint64(aj) {
		goto i
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto V
	}
	ak = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ak) {
		goto W
	}
	al = ak
X:
	B = al
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674227632
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	am = o + -1
	if 3 < uint64(am) {
		goto j
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Y
	}
	an = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(an) {
		goto Z
	}
	ao = an
aa:
	C = ao
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	bg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto ab
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ac:
	m.G0 = b + 2640
	return
a:
	return
u:
	o = F
	goto v
w:
	f = bs
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(E)
	goto z
b:
	u = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
A:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
ad:
	aP = Fn9997(m, j)
	a = m.M
	u = aP
	goto l
B:
	N = 9221120237041090560
	goto C
c:
	v = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ae:
	aQ = Fn9997(m, c)
	a = m.M
	v = aQ
	goto m
E:
	Q = 9221120237041090560
	goto F
d:
	w = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
G:
	if base.F64_ge(i, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
af:
	aR = Fn9997(m, i)
	a = m.M
	w = aR
	goto n
H:
	T = 9221120237041090560
	goto I
e:
	x = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
J:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ag:
	a1 = Fn9997(m, k)
	a = m.M
	x = a1
	goto o
K:
	X = 9221120237041090560
	goto L
f:
	y = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
M:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ah:
	a2 = Fn9997(m, c)
	a = m.M
	y = a2
	goto p
N:
	aa = 9221120237041090560
	goto O
g:
	z = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
P:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
ai:
	a3 = Fn9997(m, l)
	a = m.M
	z = a3
	goto q
Q:
	ae = 9221120237041090560
	goto R
h:
	A = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
S:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
aj:
	bd = Fn9997(m, n)
	a = m.M
	A = bd
	goto r
T:
	ai = 9221120237041090560
	goto U
i:
	B = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
V:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ak:
	be = Fn9997(m, c)
	a = m.M
	B = be
	goto s
W:
	al = 9221120237041090560
	goto X
j:
	C = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
Y:
	if base.F64_ge(f, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
al:
	bf = Fn9997(m, f)
	a = m.M
	C = bf
	goto t
Z:
	ao = 9221120237041090560
	goto aa
ab:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto ac
}
func Fn8046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, ab, r, j, ac, k, ad, ae, s, l, af, ag, ah int32
	var t, ai, u, v, n, w, x, e, aj, ak, al, y, am, an, ao, ap int32
	var g, h, aq, ar, as, at, z, o, au, av, c int32
	var d, aw, ax, ay, az, aA, aB, A, aC, aD, B, aE, C, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, D, E, aR, aS, aT, aU, aV int64
	var aW, aX, aY, F, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var p, f, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, G, H, br, I, bs, bt, bu, bv, bw, bx, by, J, bz, bA int64
	var K, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, L, bL, bM, N, O int64
	var P, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var Q, R, q, bZ, S, T, U, V, b0, i, b1, b2, W, X float64
	Y = m.G0
	b = Y - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+816)) < 131073 {
		goto j
	}
	Fn8678(m, b+816)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	Fn9878(m, b+704, b+608, b+592)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aB
	r = 1
	j = Fn10129(m, b+576, 6344, r)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(A+-1) {
		goto n
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l4)))
	R = float64(0)
	k = base.F64_gt(Q, R) | base.F64_lt(Q, R) ^ 1
k:
	if k == 0 {
		goto o
	}
	if j == 0 {
		c = l3
		goto b
	}
o:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = B
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aE
	if j != 0 {
		goto p
	}
	q = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = q
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	if B != C {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_add(bZ, q)
s:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aQ
	Fn8045(m, b+752, l1, b+512, b+496, b+480, b+464)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+752))
	D = *(*int64)(unsafe.Add(a, uint32(b)+808))
	T = *(*float64)(unsafe.Add(a, uint32(b)+800))
	E = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if E != 1 {
		goto t
	}
	if D != 1 {
		goto d
	}
	if base.F64_eq(S, T) != 0 {
		goto e
	}
d:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = base.I32_trunc_sat_f64_u(b0)
	n = u + v
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
u:
	p = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if w != 72 {
		goto v
	}
	if p != 1 {
		goto f
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_gt(i, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto l
	}
	e = base.I32_trunc_sat_f64_u(i)
w:
	if 2147483646 < uint32(e) {
		goto m
	}
	if base.F64_ne(i, base.F64_convert_i32_u(e)) != 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aj) <= uint32(e) {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ak) <= uint32(e) {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(u+al+e<<3)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
h:
	H = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = br
	if base.I32_wrap_i64(H) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(v)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	bs = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bs
	Fn9424(m, b+768, b+208, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
y:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bu
	g = 1
i:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	h = b + 752
	aq = Fn10129(m, b+192, 111648, 1)
	a = m.M
	if aq == 0 {
		c = h
		goto b
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = by
	if g == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_add(b1, float64(1))
A:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	Fn8045(m, b+736, l1, b+144, b+128, b+112, b+96)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bK
	if g == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_add(b2, float64(1))
C:
	W = *(*float64)(unsafe.Add(a, uint32(b)+736))
	O = *(*int64)(unsafe.Add(a, uint32(b)+648))
	X = *(*float64)(unsafe.Add(a, uint32(b)+640))
	P = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if P != 1 {
		goto D
	}
	if O != 1 {
		goto c
	}
	if base.F64_ne(W, X) != 0 {
		goto c
	}
	c = h
b:
	bX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	m.G0 = b + 2864
	return
a:
	return
n:
	if A == 0 {
		k = r
		goto k
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aD
	ac = Fn10003(m, b+560)
	a = m.M
	k = base.B2i32(ac == 0)
	goto k
p:
	q = float64(1)
	goto q
r:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aI
	Fn9558(m, b+800, b+544, b+528)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto s
e:
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(F+-1) {
		goto E
	}
	U = *(*float64)(unsafe.Add(a, uint32(l4)))
	V = float64(0)
	t = base.F64_gt(U, V) | base.F64_lt(U, V) ^ 1
F:
	if t != 0 {
		c = l3
		goto b
	}
	if j == 0 {
		c = l3
		goto b
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	Fn8045(m, b+688, l1, b+368, b+352, b+336, b+320)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ba
	goto d
t:
	s = base.I32_wrap_i64(D)
	l = base.I32_wrap_i64(E)
	if l&-129 != 67 {
		goto G
	}
	if s&-129 == 67 {
		goto H
	}
G:
	if l != s {
		goto d
	}
	if l != 4 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	af = Fn10146(m, b+448, b+432)
	a = m.M
	if af == 0 {
		goto e
	}
	goto d
H:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	ag = Fn10130(m, b+416, b+400)
	a = m.M
	if ag == 0 {
		goto d
	}
	goto e
I:
	if base.I32_trunc_sat_f64_u(S) == base.I32_trunc_sat_f64_u(T) {
		goto e
	}
	goto d
E:
	if F == 0 {
		c = l3
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	ah = Fn10003(m, b+384)
	a = m.M
	t = base.B2i32(ah == 0)
	goto F
g:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = G
	goto h
f:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bo
	Fn9878(m, b+688, b+272, b+256)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bq
	g = base.B2i32(p == 1)
	goto i
v:
	if w&-129 != 67 {
		goto f
	}
	if p != 1 {
		goto f
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	Fn9060(m, b+688, b+304, b+288)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bk
	g = 1
	goto i
l:
	if base.F64_gt(i, float64(0)) != 0 {
		goto J
	}
	x = 0
K:
	e = x
	goto w
J:
	x = -1
	goto K
m:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = be
	Fn9878(m, b+784, b+240, b+224)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = 1
	goto i
x:
	if f&4398046511104 != 0 {
		y = b + 688
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
z:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	Fn9558(m, b+720, b+176, b+160)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto A
B:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = L
	bL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	Fn9558(m, b+640, b+80, b+64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto C
c:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bW
	goto u
D:
	z = base.I32_wrap_i64(O)
	o = base.I32_wrap_i64(P)
	if o&-129 != 67 {
		goto L
	}
	if z&-129 == 67 {
		goto M
	}
L:
	if o != z {
		goto c
	}
	if o != 4 {
		goto N
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	au = Fn10146(m, b+48, b+32)
	a = m.M
	if au != 0 {
		goto c
	}
	c = h
	goto b
N:
	if base.I32_trunc_sat_f64_u(W) == base.I32_trunc_sat_f64_u(X) {
		c = h
		goto b
	}
	goto c
M:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	av = Fn10130(m, b+16, b)
	a = m.M
	if av != 0 {
		c = h
		goto b
	}
	goto c
	goto c
}
func Fn8512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aG, b, aH, aI, G, H, aJ, c, I, n, aK, aL, J, aM, aN, aO int32
	var aP, K, q, L, r, N, d, O, aQ, aR, P, aS, s, aT, aU, aV int32
	var Q, aW, aX, aY, R, aZ, o, t, a0, S, T, U, a1, a2 int32
	var e, V, W, u, X, Y, a3, a4, Z, aa, i, ab, ac, a5, p, a6 int64
	var a7, ad, a8, a9, ba, ae, bb, bc, af, bd, ag, ah, be, bf, bg, bh int64
	var ai, aj, ak, al, am, an, bi, ao, ap, f, bj, bk, bl, bm, g, aq int64
	var ar, bn, bo, bp, bq, br, bs, as, at, v, bt, au, bu, bv, av, w int64
	var bw, bx, by, bz, bA, bB, bC, aw, ax, ay, az, bD, x, aA, bE, y int64
	var aB, bF, z, aC, bG, A, bH, bI, bJ, bK, bL, bM int64
	var B, aD, C, D, bN, h, j, bO, E, F, k, bP, bQ, aE, aF, bR float64
	var l, bS float64
	aG = m.G0
	b = aG - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aH-(b+512)) < 131073 {
		goto m
	}
	Fn8678(m, b+512)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
m:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(V) != 0 {
		u = V
		goto t
	}
	W = 2
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4607182418800017408
	u = W
t:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(X+-1) {
		goto u
	}
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	B = float64(0)
	aD = *(*float64)(unsafe.Add(a, uint32(l3)))
	G = base.F64_gt(aD, B) | base.F64_lt(aD, B)
	if G != 0 {
		goto v
	}
	C = float64(1)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = C
	if G == 0 {
		goto b
	}
	p = Y
	h = C
n:
	Fn9120(m, b+384, 2)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a7
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	I = base.I32_trunc_sat_f64_u(j)
	n = c + I
	aK = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4686911580342845440
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aL)
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if J != 0 {
		goto x
	}
	aM = Fn10115(m, 292304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aM)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	Fn9394(m, b+384, b+200, 2219856, b+184)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
y:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	Fn10157(m, b+384, b+168, 135176, 3356664)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = af
	bd = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	bO = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ah = af & 4294967295
	if ah == 72 {
		goto z
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	Fn9115(m, b+480, b+152)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	Fn10116(m, b+136)
	a = m.M
z:
	E = float64(0)
	F = float64(4.294967296e+09)
	k = *(*float64)(unsafe.Add(a, uint32(l5)))
	ai = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ai) {
		goto A
	}
	aj = ai
B:
	ak = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ak) {
		goto C
	}
	al = ak
D:
	am = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(am) {
		goto E
	}
	an = am
F:
	K = base.I32_trunc_sat_f64_u(bO)
	q = c + K
	L = 0
	bP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bi == 7 {
		goto G
	}
	r = L
H:
	N = c + r
	ao = 43
	ap = -2251799813685248
	d = L
I:
	if ah != 72 {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if O <= d {
		goto c
	}
	if uint32(O) <= uint32(d) {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aQ) <= uint32(d) {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+aR+d<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	bt = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bt
	if base.I32_wrap_i64(v) != 0 {
		av = v
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(K)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	bu = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	Fn9424(m, b+464, b+72, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	av = bv
L:
	R = d + 1
	w = av
M:
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bw
	l = *(*float64)(unsafe.Add(a, uint32(b)+464))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bx
	if r != 0 {
		goto N
	}
	o = 0
O:
	if o == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+3356736+o<<2&28)))
	if int32(uint32(t)>>16) != o {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	S = c + a0
	T = t & 65535
	U = T << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	bS = *(*float64)(unsafe.Add(a, uint32(S+U+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bS
P:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bC
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	ax = w + -1
	if 3 < uint64(ax) {
		goto f
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto Q
	}
	ay = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ay) {
		goto R
	}
	az = ay
S:
	x = az
p:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	aA = ae + -1
	if 3 < uint64(aA) {
		goto g
	}
	switch base.I32_wrap_i64(aA) {
	default:
		y = al
	case 1, 2:
		goto g
	case 3:
		goto T
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	aB = p + -1
	if 3 < uint64(aB) {
		goto h
	}
	switch base.I32_wrap_i64(aB) {
	default:
		z = aj
	case 1, 2:
		goto h
	case 3:
		goto U
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	aC = u + -1
	if 3 < uint64(aC) {
		goto i
	}
	switch base.I32_wrap_i64(aC) {
	default:
		A = an
	case 1, 2:
		goto i
	case 3:
		goto V
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	bH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	Fn9895(m, b+384, b+40, b+24, b+8, 5, b+280)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		d = R
		goto I
	}
a:
	return
b:
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	ac = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	Fn8869(m, b+496, b+248, b+232, b+216)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+496))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	p = a5
	h = bN
	goto n
u:
	if X != 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4607182418800017408
	goto b
v:
	C = B
	goto w
W:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	Z = 2
	H = Fn10003(m, b+264)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	if H != 0 {
		goto X
	}
	D = float64(1)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = D
	if H != 0 {
		p = Z
		h = D
		goto n
	}
	goto b
X:
	D = float64(0)
	goto Y
x:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(J)
	goto y
A:
	aj = 9221120237041090560
	goto B
C:
	al = 9221120237041090560
	goto D
E:
	an = 9221120237041090560
	goto F
G:
	r = base.I32_trunc_sat_f64_u(bP)
	goto H
d:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	goto e
c:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if bq != 0 {
		goto Z
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(bR) == 0 {
		goto aa
	}
Z:
	Fn10117(m)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	Fn9116(m, b+384, b+88)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
aa:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	m.G0 = b + 2560
	return
J:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	Fn9207(m, b+384, b+120)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bm
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	s = c + base.I32_trunc_sat_f64_u(bQ)
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aT) < 3 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aU) <= 2 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+aV)+16))
	if g == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(g) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
k:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(ar+-1) {
		goto ac
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		goto l
	}
	goto c
K:
	if f&4398046511104 != 0 {
		P = b + 384
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
j:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	goto k
ab:
	if g&4398046511104 != 0 {
		Q = b + 336
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto k
l:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+472))
	R = d
	w = bp
	goto M
ac:
	if ar == 0 {
		goto l
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	aW = Fn10003(m, b+104)
	a = m.M
	if aW != 0 {
		goto c
	}
	goto l
N:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	o = aZ
	goto O
o:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	Fn9162(m, b+384, b+56, 270008, 3356736)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto P
f:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto p
Q:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto f
	}
ad:
	bD = Fn9997(m, l)
	a = m.M
	x = bD
	goto p
R:
	az = 9221120237041090560
	goto S
g:
	y = ae<<43 | base.I64_extend_i32_u(I) | -2251799813685248
	goto q
T:
	if base.F64_ge(j, E)&base.F64_lt(j, F) != 0 {
		goto g
	}
	bE = Fn9997(m, j)
	a = m.M
	y = bE
	goto q
h:
	z = p<<(uint(ao)%64) | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | ap
	goto r
U:
	if base.F64_ge(h, E)&base.F64_lt(h, F) != 0 {
		goto h
	}
	bF = Fn9997(m, h)
	a = m.M
	z = bF
	goto r
i:
	A = u<<(uint(ao)%64) | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | ap
	goto s
V:
	if base.F64_ge(k, E)&base.F64_lt(k, F) != 0 {
		goto i
	}
	bG = Fn9997(m, k)
	a = m.M
	A = bG
	goto s
}
func Fn9042(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b1, e, b2, o, ag, S, aJ, b3, T, U, I, aK, aL, J, ah, aM int32
	var aN, ai, aO, aP, aQ, c, aR, aS, d, aj, ak, b4, al, aT, am, V int32
	var aU, b5, aV, W, aW, h, aX, aY, aZ, b6, x, K, b7, b8, b9, an int32
	var ca, a0, ao, X, cb, cc, a1, cd, ce, cf, cg, a2, a3, ap, Y, ch int32
	var ci, cj, a4, ck, y, L, cl, cm, cn, aq, co, a5, ar, Z, cp, cq int32
	var a6, cr, cs, ct, cu, z, a7, aa, a8, a9, ba, as, at, au, bb, av int32
	var cv, cw, bc, bd, ab, aw, be, bf, ax, ay, N, i, j, b, cx, cy int32
	var cz, bg, bh, O, P, bi, bj, bk, bl, az, cA, cB, bm, bn, k, cC int32
	var cD, bo, bp, p, bq, br, ac, bs, bt, A, f, aA, cE, bu, bv, bw int32
	var bx, by, aB, aC, aD, aE, Q, B, aF, cF, cG, bz, bA, bB, cH, cI int32
	var bC, bD, C, bE, bF, ad, cJ, cK, bG, bH, D, bI, bJ, ae, bK, bL int32
	var bM, n, aG, bN, bO, cL, cM, bP, bQ, bR, bS, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, E, F, G, bT, R, bU, bV, bW, aH, aI, bX, cV, bY int32
	var cW, cX, cY, cZ, c0, c1, c2, l, c3, c4, c5, c6, bZ, c7, c8, c9 int64
	var da, b0, db, dc int64
	var dd, af, H, g, q, de, r, s, t, u, v, w float64
	_, _, _, _, _, _, _ = b8, cd, cg, cm, cr, cu, cx
	b1 = m.G0
	e = b1 - 32
	m.G0 = e
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cW&4294967167 != 67 {
		goto E
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cY
F:
	c1 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	dd = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = base.I32_trunc_sat_f64_u(dd)
	S = o + ag
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if aJ != -1 {
		c = aJ
		goto j
	}
	af = float64(0)
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	U = *(*int32)(unsafe.Add(a, uint32(o+(b3-T)+-4)))
	if U < 0 {
		g = af
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= I {
		goto G
	}
	J = 1
d:
	ah = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if -1 < ah {
		goto H
	}
	if U < T {
		g = af
		goto b
	}
	H = base.F64_floor(base.F64_div(base.F64_convert_i32_s(U-T), base.F64_convert_i32_u(J)))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto k
	}
	ai = base.I32_trunc_sat_f64_s(H)
I:
	if ai < 0 {
		g = af
		goto b
	}
	aO = ai
J:
	g = base.F64_convert_i32_u(aO)
b:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto l
	}
	c = base.I32_trunc_sat_f64_s(g)
j:
	aR = 2147483647
	if uint32(ag) < uint32(aR) {
		goto K
	}
	aS = aR
L:
	d = o + aS
	l = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if l != 67 {
		goto M
	}
	if 1 <= c {
		goto N
	}
	h = 0
e:
	if h != c {
		goto O
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c4
P:
	m.G0 = e + 32
	return
E:
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = c0
	Fn9072(m, e+16, e)
	a = m.M
	b2 = m.ExcPending
	if b2 == 0 {
		goto F
	}
a:
	return
G:
	if !(85 <= uint32(I)) {
		J = 2
		goto d
	}
	if !(87 <= uint32(I)) {
		J = 4
		goto d
	}
	if I == 90 {
		goto Q
	}
	aK = 8
R:
	if I == 89 {
		goto S
	}
	aL = aK
T:
	J = aL
	goto d
Q:
	aK = 4
	goto R
S:
	aL = 2
	goto T
k:
	if base.F64_lt(H, float64(0)) != 0 {
		goto U
	}
	aM = 2147483647
V:
	if base.F64_ne(H, H) != 0 {
		goto W
	}
	aN = aM
X:
	ai = aN
	goto I
H:
	if ah*J+T <= U {
		aO = ah
		goto J
	}
	g = af
	goto b
U:
	aM = -2147483648
	goto V
W:
	aN = 0
	goto X
l:
	if base.F64_lt(g, float64(0)) != 0 {
		goto Y
	}
	aP = 2147483647
Z:
	if base.F64_ne(g, g) != 0 {
		goto aa
	}
	aQ = aP
ab:
	c = aQ
	goto j
Y:
	aP = -2147483648
	goto Z
aa:
	aQ = 0
	goto ab
K:
	aS = ag
	goto L
M:
	aT = d + 4
	am = 0
	if c == am {
		W = am
		goto f
	}
	V = aT
	aU = c
ac:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if b5 == 37 {
		goto ad
	}
	aV = aU + -1
	if aV == 0 {
		W = am
		goto f
	}
	V = V + 1
	aU = aV
	goto ac
N:
	aj = d + 4
	ak = 0
ae:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if b4 == 37 {
		h = ak
		goto e
	}
	al = ak + 1
	if al < c {
		aj = aj + 2
		ak = al
		goto ae
	}
	h = al
	goto e
af:
	if W != 0 {
		goto ag
	}
	aW = c
ah:
	h = aW
	goto e
f:
	goto af
ad:
	W = V
	goto f
ag:
	aW = W - aT
	goto ah
O:
	aX = c << 1
	aY = aX + 6
	if uint32(aY) < 8193 {
		goto ai
	}
	aZ = 67
	b6 = m.G0
	x = b6 - 32
	m.G0 = x
	K = aY
m:
	b7 = *(*int32)(unsafe.Add(a, _consts[48]))
	if b7 != 0 {
		goto aj
	}
	Fn10023(m)
	a = m.M
	goto m
g:
	a7 = 2147483647
	if uint32(z) < uint32(a7) {
		goto ak
	}
	aa = a7
al:
	if 1 <= h {
		goto am
	}
	a8 = 0
	ax = a8
	ay = a8
an:
	if c <= h {
		bT = ax
		R = ay
		goto ao
	}
	N = o + aa
	de = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = h
	j = ax
	b = ay
ap:
	cx = base.B2i32(l != 67)
	if l != 67 {
		goto aq
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(d+i<<1)+4)))
	r = base.F64_convert_i32_u(cy)
ar:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto n
	}
	O = base.I32_trunc_sat_f64_s(r)
as:
	P = i + 1
	if O == 37 {
		goto at
	}
	bi = 1
	*(*uint16)(unsafe.Add(a, uint32(N+b<<(uint(bi)%32))+4)) = uint16(O)
	bj = b + bi
	if bj < b {
		goto au
	}
	bk = bj
av:
	if j < O {
		goto aw
	}
	bl = j
ax:
	E = P
	F = bl
	G = bk
c:
	if E < c {
		i = E
		j = F
		b = G
		goto ap
	}
	bT = F
	R = G
ao:
	bU = 0
	if bU < R {
		goto ay
	}
	bV = bU
az:
	*(*int32)(unsafe.Add(a, uint32(o+z))) = bV
	if 255 < bT {
		goto aA
	}
	if R < 1 {
		goto aB
	}
	bW = aa + o + 4
	aH = bW
	aI = bW
	bX = R
aC:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cV)
	bY = bX + -1
	if bY != 0 {
		aH = aH + 1
		aI = aI + 2
		bX = bY
		goto aC
	}
aB:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
aD:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(z)
	goto P
ai:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aX+13)>>3))+uint32(_consts[49]))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[50]))))
	ap = a2 * 12
	Y = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[51])))
	ch = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[52])))
	if uint32(ch) <= uint32(Y) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[51]))) = Y + a3
	ci = *(*int32)(unsafe.Add(a, _consts[53]))
	cj = 67
	*(*uint8)(unsafe.Add(a, uint32(ci+int32(uint32(Y)>>4)))) = uint8(cj)
	z = Y
	goto g
aF:
	z = a1
	goto g
aG:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = ce
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	c8 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(c8) >> 20)
	cf = *(*int32)(unsafe.Add(a, _consts[56]))
	cg = Fn9991(m, cf, 33555012, x)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = x + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[51]))) = X + a0
	cc = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(cc+int32(uint32(X)>>4)))) = uint8(aZ)
	a1 = X
	goto o
aj:
	b8 = 0
	c5 = *(*int64)(unsafe.Add(a, _consts[57]))
	c6 = *(*int64)(unsafe.Add(a, _consts[58]))
	bZ = c5 + c6
	c7 = Fn10050(m)
	a = m.M
	if bZ < c7 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, _consts[57])) = 0
	Fn10051(m, bZ)
	a = m.M
aI:
	if !(uint32(K) < 8193) {
		b9 = Fn10052(m, K, aZ)
		a = m.M
		a1 = b9
		goto o
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[49]))))
	ca = Fn10048(m, an)
	a = m.M
	if ca == 0 {
		goto aG
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[50]))))
	ao = an * 12
	X = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[51])))
	cb = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[52])))
	if uint32(cb) <= uint32(X) {
		K = a0
		goto m
	}
	goto aH
aE:
	a4 = 67
	ck = m.G0
	y = ck - 32
	m.G0 = y
	L = a3
p:
	cl = *(*int32)(unsafe.Add(a, _consts[48]))
	if cl != 0 {
		goto aJ
	}
	Fn10023(m)
	a = m.M
	goto p
aK:
	z = a6
	goto g
aL:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = cs
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	dc = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(dc) >> 20)
	ct = *(*int32)(unsafe.Add(a, _consts[56]))
	cu = Fn9991(m, ct, 33555012, y)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = y + 32
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[51]))) = Z + a5
	cq = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(Z)>>4)))) = uint8(a4)
	a6 = Z
	goto q
aJ:
	cm = 0
	c9 = *(*int64)(unsafe.Add(a, _consts[57]))
	da = *(*int64)(unsafe.Add(a, _consts[58]))
	b0 = c9 + da
	db = Fn10050(m)
	a = m.M
	if b0 < db {
		goto aN
	}
	*(*int64)(unsafe.Add(a, _consts[57])) = 0
	Fn10051(m, b0)
	a = m.M
aN:
	if !(uint32(L) < 8193) {
		cn = Fn10052(m, L, a4)
		a = m.M
		a6 = cn
		goto q
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[49]))))
	co = Fn10048(m, aq)
	a = m.M
	if co == 0 {
		goto aL
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[50]))))
	ar = aq * 12
	Z = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[51])))
	cp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[52])))
	if uint32(cp) <= uint32(Z) {
		L = a5
		goto p
	}
	goto aM
ak:
	aa = z
	goto al
am:
	a9 = 4
	ba = d + a9
	as = aa + o + a9
	at = ba
	au = ba
	bb = h
	av = 0
aO:
	if l != 67 {
		goto aP
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	q = base.F64_convert_i32_u(cv)
aQ:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ab = base.I32_trunc_sat_f64_s(q)
aR:
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(ab)
	if av < ab {
		goto aS
	}
	aw = av
aT:
	be = 2
	bf = bb + -1
	if bf != 0 {
		as = as + be
		at = at + be
		au = au + 1
		bb = bf
		av = aw
		goto aO
	}
	ax = aw
	ay = h
	goto an
aP:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	q = base.F64_convert_i32_u(cw)
	goto aQ
r:
	if base.F64_lt(q, float64(0)) != 0 {
		goto aU
	}
	bc = 2147483647
aV:
	if base.F64_ne(q, q) != 0 {
		goto aW
	}
	bd = bc
aX:
	ab = bd
	goto aR
aU:
	bc = -2147483648
	goto aV
aW:
	bd = 0
	goto aX
aS:
	aw = ab
	goto aT
aq:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d+i)+4)))
	r = base.F64_convert_i32_u(cz)
	goto ar
n:
	if base.F64_lt(r, float64(0)) != 0 {
		goto aY
	}
	bg = 2147483647
aZ:
	if base.F64_ne(r, r) != 0 {
		goto a0
	}
	bh = bg
a1:
	O = bh
	goto as
aY:
	bg = -2147483648
	goto aZ
a0:
	bh = 0
	goto a1
at:
	az = i + 3
	if c < az {
		goto a2
	}
	if l != 67 {
		goto a3
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(d+P<<1)+4)))
	s = base.F64_convert_i32_u(cA)
a4:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto s
	}
	k = base.I32_trunc_sat_f64_s(s)
a5:
	if l != 67 {
		goto a6
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(d+P<<1+6))))
	t = base.F64_convert_i32_u(cC)
a7:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto t
	}
	p = base.I32_trunc_sat_f64_s(t)
a8:
	bq = k + -48
	if uint32(bq) < 10 {
		ac = bq
		goto u
	}
	if 5 < uint32(k+-65) {
		goto a9
	}
	ac = k + -55
u:
	bs = p + -48
	if uint32(bs) < 10 {
		A = bs
		goto v
	}
	if 5 < uint32(p+-65) {
		goto ba
	}
	A = p + -55
v:
	if ac < 0 {
		goto w
	}
	if A <= -1 {
		goto w
	}
	f = A | ac<<4
	if 127 < f {
		goto bb
	}
	if uint32(f+-65) < 4294967266 {
		goto h
	}
	if base.F64_ne(de, float64(0)) != 0 {
		goto h
	}
	if int32(1)<<(uint(f+29)%32)&897585931 == 0 {
		goto h
	}
	aA = N + b<<1
	cE = 37
	*(*uint16)(unsafe.Add(a, uint32(aA)+4)) = uint16(cE)
	*(*uint16)(unsafe.Add(a, uint32(aA+8))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(aA+6))) = uint16(k)
	if j < k {
		goto bc
	}
	bu = j
bd:
	E = az
	F = bu
	G = b + 3
	goto c
au:
	bk = 2147483647
	goto av
aw:
	bl = O
	goto ax
i:
	Fn10017(m, 47, 56928)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn10017(m, 47, 56928)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 47, 56928)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn10017(m, 47, 56928)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn10017(m, 47, 56928)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn10017(m, 47, 56928)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 47, 56928)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn10017(m, 47, 56928)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d+P)+4)))
	s = base.F64_convert_i32_u(cB)
	goto a4
s:
	if base.F64_lt(s, float64(0)) != 0 {
		goto bi
	}
	bm = 2147483647
bj:
	if base.F64_ne(s, s) != 0 {
		goto bk
	}
	bn = bm
bl:
	k = bn
	goto a5
bi:
	bm = -2147483648
	goto bj
bk:
	bn = 0
	goto bl
a6:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d+P)+5)))
	t = base.F64_convert_i32_u(cD)
	goto a7
t:
	if base.F64_lt(t, float64(0)) != 0 {
		goto bm
	}
	bo = 2147483647
bn:
	if base.F64_ne(t, t) != 0 {
		goto bo
	}
	bp = bo
bp:
	p = bp
	goto a8
bm:
	bo = -2147483648
	goto bn
bo:
	bp = 0
	goto bp
a9:
	if uint32(k+-97) < 6 {
		goto bq
	}
	br = -1
br:
	ac = br
	goto u
bq:
	br = k + -87
	goto br
ba:
	if uint32(p+-97) < 6 {
		goto bs
	}
	bt = -1
bt:
	A = bt
	goto v
bs:
	bt = p + -87
	goto bt
bb:
	if f&224 != 192 {
		goto bu
	}
	aB = 1
	aC = f & 31
	aD = 128
y:
	aE = d + i
	Q = d + 10 + i<<1
	B = 0
	aF = aC
bv:
	if c < i+B+6 {
		goto bg
	}
	if l != 67 {
		goto bw
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	u = base.F64_convert_i32_u(cF)
bx:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto z
	}
	bB = base.I32_trunc_sat_f64_s(u)
by:
	if bB != 37 {
		goto bf
	}
	if l != 67 {
		goto bz
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(Q+2))))
	v = base.F64_convert_i32_u(cH)
bA:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto A
	}
	C = base.I32_trunc_sat_f64_s(v)
bB:
	bE = C + -48
	if uint32(bE) < 10 {
		ad = bE
		goto B
	}
	if 5 < uint32(C+-65) {
		goto bC
	}
	ad = C + -55
B:
	if l != 67 {
		goto bD
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(Q+4))))
	w = base.F64_convert_i32_u(cJ)
bE:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto C
	}
	D = base.I32_trunc_sat_f64_s(w)
bF:
	bI = D + -48
	if uint32(bI) < 10 {
		ae = bI
		goto D
	}
	if 5 < uint32(D+-65) {
		goto bG
	}
	ae = D + -55
D:
	if ad < 0 {
		goto x
	}
	if ae <= -1 {
		goto x
	}
	bK = ae | ad<<4
	if bK&192 != 128 {
		goto be
	}
	bL = 6
	bM = aF << (uint(bL) % 32)
	n = bK&63 | bM
	aG = B + 3
	if aB*3 != aG {
		Q = Q + bL
		B = aG
		aF = n
		goto bv
	}
	if n < aD {
		goto i
	}
	if 1114111 < n {
		goto i
	}
	if aF&67108832 == 864 {
		goto i
	}
	bN = i + aG + 3
	if n < 65536 {
		goto bH
	}
	bO = N + b<<1
	cL = n&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(bO+6))) = uint16(cL)
	cM = int32(uint32(bM+67043328)>>10) + -10240
	*(*uint16)(unsafe.Add(a, uint32(bO)+4)) = uint16(cM)
	E = bN
	F = 65535
	G = b + 2
	goto c
h:
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(N+b<<(uint(bv)%32))+4)) = uint16(f)
	bw = b + bv
	if bw < b {
		goto bI
	}
	bx = bw
bJ:
	if j < f {
		goto bK
	}
	by = j
bL:
	E = az
	F = by
	G = bx
	goto c
bc:
	bu = k
	goto bd
bI:
	bx = 2147483647
	goto bJ
bK:
	by = f
	goto bL
bu:
	if f&240 == 224 {
		aB = 2
		aC = A & 15
		aD = 2048
		goto y
	}
	if f&248 != 240 {
		goto bh
	}
	aB = 3
	aC = A & 7
	aD = 65536
	goto y
bw:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aE+B+7))))
	u = base.F64_convert_i32_u(cG)
	goto bx
z:
	if base.F64_lt(u, float64(0)) != 0 {
		goto bM
	}
	bz = 2147483647
bN:
	if base.F64_ne(u, u) != 0 {
		goto bO
	}
	bA = bz
bP:
	bB = bA
	goto by
bM:
	bz = -2147483648
	goto bN
bO:
	bA = 0
	goto bP
bz:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aE+B+8))))
	v = base.F64_convert_i32_u(cI)
	goto bA
A:
	if base.F64_lt(v, float64(0)) != 0 {
		goto bQ
	}
	bC = 2147483647
bR:
	if base.F64_ne(v, v) != 0 {
		goto bS
	}
	bD = bC
bT:
	C = bD
	goto bB
bQ:
	bC = -2147483648
	goto bR
bS:
	bD = 0
	goto bT
bC:
	if uint32(C+-97) < 6 {
		goto bU
	}
	bF = -1
bV:
	ad = bF
	goto B
bU:
	bF = C + -87
	goto bV
bD:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aE+B+9))))
	w = base.F64_convert_i32_u(cK)
	goto bE
C:
	if base.F64_lt(w, float64(0)) != 0 {
		goto bW
	}
	bG = 2147483647
bX:
	if base.F64_ne(w, w) != 0 {
		goto bY
	}
	bH = bG
bZ:
	D = bH
	goto bF
bW:
	bG = -2147483648
	goto bX
bY:
	bH = 0
	goto bZ
bG:
	if uint32(D+-97) < 6 {
		goto b0
	}
	bJ = -1
b1:
	ae = bJ
	goto D
b0:
	bJ = D + -87
	goto b1
bH:
	bP = 1
	*(*uint16)(unsafe.Add(a, uint32(N+b<<(uint(bP)%32))+4)) = uint16(n)
	bQ = b + bP
	if bQ < b {
		goto b2
	}
	bR = bQ
b3:
	if j < n {
		goto b4
	}
	bS = j
b5:
	E = bN
	F = bS
	G = bR
	goto c
b2:
	bR = 2147483647
	goto b3
b4:
	bS = n
	goto b5
ay:
	bV = R
	goto az
aA:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	goto aD
}
func Fn9274(m *base.Module) int32 {
	a := m.M
	var gD, gE, b, p, bO, gF, gG, gH, gI, gJ, gK, gL, bP, bQ, bR, bS int32
	var q, bT, c, gM, gN, gO, gP, gQ, gR, gS, bU, bV, bW, Q, bX, gT int32
	var R, gU, gV, bY, bZ, aC, b0, b1, b2, aD, aE, b3, gW, gX, gY, gZ int32
	var g0, b4, b5, b6, aF, g1, g2, g, l, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, b7, b8, aG, S, hb, hc, hd, he, hf, hg, hh, b9, aH, aI, h int32
	var n, r, hi, hj, hk, hl, hm, hn, ho, ca, cb, T, hp, hq, hr, hs int32
	var ht, hu, hv, cc, cd, A, hw, hx, hy, hz, hA, hB, hC, ce, cf, cg int32
	var hD, aJ, aK, ch, s, aL, ci, hE, cj, B, ck, cl, cm, cn, co, cp int32
	var cq, hF, cr, cs, aM, ct, cu, cv, cw, cx, aN, hG, U, V, cy, W int32
	var t, cz, aO, aP, cA, cB, cC, hH, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var X, cL, aQ, cM, f, aR, hI, cN, hJ, hK, C, hL, cO, aS, hM, cP int32
	var D, hN, hO, cQ, cR, hP, hQ, hR, cS, cT, cU, cV, hS, hT, cW, cX int32
	var hU, cY, hV, hW, aT, cZ, hX, aU, aV, c0, u, aW, c1, hY, c2, E int32
	var c3, c4, c5, c6, c7, c8, c9, hZ, da, db, aX, dc, dd, de, df, dg int32
	var aY, h0, Y, Z, dh, aa, v, di, aZ, a0, dj, dk, dl, h1, dm, dn int32
	var do, dp, dq, dr, ds, dt, ab, du, a1, dv, F, h2, a2, dw, dx, dy int32
	var a3, a4, dz, dA, dB, dC, dD, dE, a5, ac, ad, h3, a6, h4, h5, dF int32
	var dG, dH, dI, h6, h7, dJ, ae, dK, dL, af, ag, dM, dN, h8, a7, a8 int32
	var h9, G, a9, dO, ia, ib, ic, id, ie, ig, ih, dP, ba, ii, ij, dQ int32
	var dR, ik, dS, il, im, dT, dU, in, io, bb, i, o, H, ip, iq, ir int32
	var is, it, iu, iv, dV, dW, ah, iw, ix, iy, iz, iA, iB, iC, dX, dY int32
	var dZ, d0, iD, bc, bd, d1, w, be, d2, iE, d3, I, d4, d5, d6, d7 int32
	var d8, d9, ea, iF, eb, ec, bf, ed, ee, ef, eg, eh, bg, iG, ai, aj int32
	var ei, ak, x, ej, bh, bi, ek, el, em, iH, en, eo, ep, eq, er, es int32
	var et, eu, al, ev, bj, ew, d, bk, iI, ex, iJ, iK, J, iL, ey, bl int32
	var iM, ez, K, iN, iO, eA, eB, iP, iQ, iR, eC, eD, eE, eF, iS, iT int32
	var eG, eH, iU, eI, iV, iW, bm, eJ, iX, bn, bo, eK, y, bp, eL, iY int32
	var eM, L, eN, eO, eP, eQ, eR, eS, eT, iZ, eU, eV, bq, eW, eX, eY int32
	var eZ, e0, br, i0, am, an, e1, ao, z, e2, bs, bt, e3, e4, e5, i1 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, ap, fe, bu, ff, i2, aq, bv, i3 int32
	var ar, i4, fg, as, bw, bx, fh, fi, fj, i5, i6, fk, fl, fm, fn, fo int32
	var i7, i8, fp, at, fq, fr, by, au, bz, i9, ja, jb, fs, ft, fu, fv int32
	var jc, jd, fw, fx, fy, N, je, bA, fz, fA, fB, bB, bC, fC, fD, fE int32
	var fF, fG, fH, bD, av, aw, jf, bE, jg, jh, fI, fJ, fK, fL, ji, jj int32
	var fM, ax, fN, fO, ay, az, fP, fQ, jk, bF, bG, e, j, k, jl, jm int32
	var jn, jo, jp, jq, jr, fR, fS, js, jt, fT, fU, ju, jv, jw, fV, jx int32
	var aA, fW, jy, aB, jz, jA, fX, fY, bH, fZ, f0, f1, bI, bJ, f2, jB int32
	var jC, jD, jE, jF, f3, f4, f5, f6, jG int32
	var jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW float64
	var jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, O, f7, f8, j8, j9 float64
	var ka, kb, kc, bK, f9, ga, kd, ke, kf, kg, kh, ki, kj, kk, kl, km float64
	var kn, ko, kp, P, gb, gc, kq, kr, ks, kt, ku, bL, gd, ge, kv, kw float64
	var bM, gf, gg, kx, ky, kz, kA, kB, kC, kD, kE, kF float64
	var kG, kH, kI, kJ, kK, gh, kL, kM, kN, kO, gi, gj, gk, kP, kQ, kR int64
	var kS, kT, kU, kV, kW, kX, kY, gl, gm, kZ, k0, gn, k1, k2, k3, k4 int64
	var k5, k6, k7, k8, gp, gq, gr, gs, k9, gt, la, lb, bN, lc, ld, gu int64
	var gv, le, lf, lg, lh, li, lj, lk, ll, gw, gx, gy, lm, ln, gz, gA int64
	var lo, lp, lq, lr, gB, gC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gD, gG, gJ, gN, gQ, g2, g3, g5, g8, hc, hf, hj, hm, hq, ht, hx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hA, hD, hG, hJ, hP, hQ, hS, hX, h0, h4, h6, h8, ib, ie, im, iq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = it, ix, iA, iD, iG, iJ, iP, iQ, iS, iX, i0, i5, i7, i9, jc, jg
	_, _, _, _ = ji, jk, jm, jp
	gD = 0
	gE = m.G0
	b = gE - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 0
	p = *(*int32)(unsafe.Add(a, _consts[59]))
	bO = *(*int32)(unsafe.Add(a, _consts[60]))
	if bO <= p {
		goto l
	}
	gF = *(*int32)(unsafe.Add(a, _consts[60]))
	if gF <= p {
		bP = -1
		goto m
	}
	jH = *(*float64)(unsafe.Add(a, _consts[61]))
	if base.F64_eq(jH, float64(0)) != 0 {
		goto U
	}
	gG = 0
	gH = *(*int32)(unsafe.Add(a, _consts[0]))
	jI = *(*float64)(unsafe.Add(a, _consts[62]))
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(gH+base.I32_trunc_sat_f64_u(jI)+p<<1)+4)))
	bQ = gI
V:
	if bQ != 94 {
		goto l
	}
	bR = 1
	bS = p + bR
	*(*int32)(unsafe.Add(a, _consts[59])) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4607182418800017408
	q = bS
	bT = bR
W:
	c = *(*int32)(unsafe.Add(a, _consts[63]))
	if bO <= q {
		goto n
	}
	gM = *(*int32)(unsafe.Add(a, _consts[60]))
	if gM <= q {
		bU = -1
		goto o
	}
	jK = *(*float64)(unsafe.Add(a, _consts[61]))
	if base.F64_eq(jK, float64(0)) != 0 {
		goto X
	}
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[0]))
	jL = *(*float64)(unsafe.Add(a, _consts[62]))
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(gO+base.I32_trunc_sat_f64_u(jL)+q<<1)+4)))
	bV = gP
Y:
	if bV != 93 {
		goto n
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 1
	bW = 0
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = q + 1
	kG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kH
	Q = Fn9248(m, c, bW)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, _consts[66]))
	if bX&2 == bW {
		R = Q
		goto p
	}
	if Q < 1 {
		R = Q
		goto p
	}
	gT = Fn9247(m, c, Q, base.B2i32(bX&144 == 0))
	a = m.M
	R = gT
p:
	jN = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(jN, float64(0)) != 0 {
		goto Z
	}
	gU = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = R
	aE = gU
aa:
	if aD != 1 {
		goto c
	}
	jP = *(*float64)(unsafe.Add(a, _consts[67]))
	b3 = aE + base.I32_trunc_sat_f64_u(jP) + c<<3
	gW = *(*int32)(unsafe.Add(a, uint32(b3)))
	if gW != 0 {
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if gX < 1114111 {
		goto c
	}
	gY = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	gZ = Fn8843(m, 3, gY)
	a = m.M
	b6 = gZ
ab:
	f6 = b6
ac:
	m.G0 = b + 496
	return f6
l:
	q = p
	bT = 0
	goto W
m:
	bQ = bP
	goto V
U:
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[0]))
	jJ = *(*float64)(unsafe.Add(a, _consts[62]))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK+base.I32_trunc_sat_f64_u(jJ)+p)+4)))
	bP = gL
	goto m
d:
	gB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gB
	gC = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gB
	Fn9243(m, b, b+48)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aF = Fn9275(m)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kI
	g2 = 0
	kJ = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kJ
	g = *(*int32)(unsafe.Add(a, _consts[59]))
	l = *(*int32)(unsafe.Add(a, _consts[60]))
	g3 = base.B2i32(l <= g)
	if l <= g {
		aG = -1
		goto ad
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[60]))
	if g4 <= g {
		b7 = -1
		goto q
	}
	jR = *(*float64)(unsafe.Add(a, _consts[61]))
	if base.F64_eq(jR, float64(0)) != 0 {
		goto ae
	}
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[0]))
	jS = *(*float64)(unsafe.Add(a, _consts[62]))
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(g6+base.I32_trunc_sat_f64_u(jS)+g<<1)+4)))
	b8 = g7
af:
	aG = b8
ad:
	S = g + 1
	if l <= S {
		goto e
	}
	hb = *(*int32)(unsafe.Add(a, _consts[60]))
	if hb <= S {
		b9 = -1
		goto r
	}
	jU = *(*float64)(unsafe.Add(a, _consts[61]))
	if base.F64_eq(jU, float64(0)) != 0 {
		goto ag
	}
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[0]))
	jV = *(*float64)(unsafe.Add(a, _consts[62]))
	he = int32(*(*uint16)(unsafe.Add(a, uint32(hd+base.I32_trunc_sat_f64_u(jV)+S<<1)+4)))
	aH = he
ah:
	if aG != 38 {
		goto s
	}
	if aH != 38 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g
	n = aF
	r = l
ai:
	hi = *(*int32)(unsafe.Add(a, _consts[60]))
	if hi <= h {
		ca = -1
		goto t
	}
	jX = *(*float64)(unsafe.Add(a, _consts[61]))
	if base.F64_eq(jX, float64(0)) != 0 {
		goto aj
	}
	hj = 0
	hk = *(*int32)(unsafe.Add(a, _consts[0]))
	jY = *(*float64)(unsafe.Add(a, _consts[62]))
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(hk+base.I32_trunc_sat_f64_u(jY)+h<<1)+4)))
	cb = hl
ak:
	if cb != 38 {
		e = h
		j = n
		k = r
		goto b
	}
	T = h + 1
	if r <= T {
		e = h
		j = n
		k = r
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, _consts[60]))
	if hp <= T {
		cc = -1
		goto u
	}
	j0 = *(*float64)(unsafe.Add(a, _consts[61]))
	if base.F64_eq(j0, float64(0)) != 0 {
		goto al
	}
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[0]))
	j1 = *(*float64)(unsafe.Add(a, _consts[62]))
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(hr+base.I32_trunc_sat_f64_u(j1)+T<<1)+4)))
	cd = hs
am:
	if cd != 38 {
		e = h
		j = n
		k = r
		goto b
	}
	A = h + 2
	*(*int32)(unsafe.Add(a, _consts[59])) = A
	if r <= A {
		goto an
	}
	hw = *(*int32)(unsafe.Add(a, _consts[60]))
	if hw <= A {
		ce = -1
		goto v
	}
	j3 = *(*float64)(unsafe.Add(a, _consts[61]))
	if base.F64_eq(j3, float64(0)) != 0 {
		goto ao
	}
	hx = 0
	hy = *(*int32)(unsafe.Add(a, _consts[0]))
	j4 = *(*float64)(unsafe.Add(a, _consts[62]))
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(hy+base.I32_trunc_sat_f64_u(j4)+A<<1)+4)))
	cf = hz
ap:
	if cf == 38 {
		goto aq
	}
an:
	cg = n + c
	if n < 2 {
		goto ar
	}
	hD = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	j6 = *(*float64)(unsafe.Add(a, _consts[67]))
	aK = base.I32_trunc_sat_f64_u(j6)
	ch = aJ + aK
	s = c + 1
as:
	aL = s << 3
	ci = ch + aL
	hE = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if s <= c {
		aM = aL
		goto w
	}
	B = aL
	ck = s + -1
at:
	cl = ch + B
	cm = *(*int32)(unsafe.Add(a, uint32(cl+-8)))
	if cm <= cj {
		aM = B
		goto w
	}
	cn = aK + B
	co = 2147483647
	if uint32(cn) < uint32(co) {
		goto au
	}
	cp = co
av:
	cq = aJ + cp
	hF = *(*int32)(unsafe.Add(a, uint32(cl+-4)))
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(cq))) = cm
	cr = B + -8
	cs = ck + -1
	if c <= cs {
		B = cr
		ck = cs
		goto at
	}
	aM = cr
w:
	ct = aM + aK
	cu = 2147483647
	if uint32(ct) < uint32(cu) {
		goto aw
	}
	cv = cu
ax:
	cw = aJ + cv
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = hE
	*(*int32)(unsafe.Add(a, uint32(cw))) = cj
	cx = s + 1
	if cx < s {
		goto ay
	}
	aN = cx
az:
	if aN < cg {
		s = aN
		goto as
	}
ar:
	if n < 1 {
		aQ = c
		goto aA
	}
	hG = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	j7 = *(*float64)(unsafe.Add(a, _consts[67]))
	V = base.I32_trunc_sat_f64_u(j7)
	cy = U + V
	W = U + (V + c<<3)
	t = c
	cz = c
aB:
	aO = t << 3
	aP = *(*int32)(unsafe.Add(a, uint32(W+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if t <= c {
		goto x
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cy+aO+-4)))
	if cB+1 < cA {
		goto x
	}
	if aP <= cB {
		X = t
		goto y
	}
	cC = aO + -8
	hH = *(*int32)(unsafe.Add(a, uint32(cy+cC)))
	cD = cC + V
	cE = 2147483647
	if uint32(cD) < uint32(cE) {
		goto aC
	}
	cF = cE
aD:
	cG = U + cF
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(cG))) = hH
	X = t
y:
	cL = cz + 1
	if cL < cg {
		W = W + 8
		t = X
		cz = cL
		goto aB
	}
	aQ = X
aA:
	*(*int32)(unsafe.Add(a, _consts[63])) = aQ
	cM = aQ - c
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	aR = Fn9273(m)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if aR < 0 {
		goto aE
	}
	cN = b + 480
	hJ = 0
	hK = m.G0
	C = hK - 16
	m.G0 = C
	hL = *(*int32)(unsafe.Add(a, _consts[63]))
	cO = (hL + 1) << 3
	aS = *(*int32)(unsafe.Add(a, _consts[68]))
	if cO <= aS {
		goto aF
	}
	if aS != 0 {
		goto aG
	}
	O = float64(4096)
aH:
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto z
	}
	cP = base.I32_trunc_sat_f64_s(O)
aI:
	D = cP
aJ:
	if D < cO {
		D = D << 1
		goto aJ
	}
	Fn8829(m, C, D)
	a = m.M
	kK = *(*int64)(unsafe.Add(a, uint32(C)+8))
	f7 = *(*float64)(unsafe.Add(a, uint32(C)))
	f8 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(f8, float64(0)) != 0 {
		goto A
	}
	hN = 0
	hO = *(*int32)(unsafe.Add(a, _consts[63]))
	cQ = hO << 3
	if cQ == hN {
		goto A
	}
	cR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cR+base.I32_trunc_sat_f64_u(f7), cR+base.I32_trunc_sat_f64_u(f8), cQ)
A:
	*(*int64)(unsafe.Add(a, _consts[69])) = kK
	hP = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = f7
	*(*int32)(unsafe.Add(a, _consts[68])) = D
aF:
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(cN)+8)) = gh
	*(*int64)(unsafe.Add(a, uint32(cN))) = gh
	m.G0 = C + 16
	hQ = 0
	hR = *(*int32)(unsafe.Add(a, _consts[63]))
	j8 = *(*float64)(unsafe.Add(a, _consts[67]))
	cS = hR<<3 + base.I32_trunc_sat_f64_u(j8)
	cT = 2147483647
	if uint32(cS) < uint32(cT) {
		goto aK
	}
	cU = cT
aL:
	cV = aI + cU
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(cV))) = aR
	hS = 0
	hT = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = hT + 1
aE:
	kL = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kL
	kM = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4607182418800017408
	kN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kO
	gi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gi
	gj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gi
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	cW = Fn10151(m, b+176, b+160)
	a = m.M
	if cW != 2 {
		cY = cW
		goto aM
	}
	if gk == 2 {
		goto f
	}
	if gk&4294967167 != 67 {
		goto f
	}
	cX = base.I32_trunc_sat_f64_u(j9)
	if cX == 0 {
		goto aN
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aI+cX)))
	cY = base.B2i32(hU == 0)
aM:
	if cY == 0 {
		goto f
	}
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
aO:
	kV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kW
	hW = *(*int32)(unsafe.Add(a, _consts[63]))
	aT = hW - f
	cZ = aT + f
	if aT < 2 {
		goto aP
	}
	hX = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	ka = *(*float64)(unsafe.Add(a, _consts[67]))
	aV = base.I32_trunc_sat_f64_u(ka)
	c0 = aU + aV
	u = f + 1
aQ:
	aW = u << 3
	c1 = c0 + aW
	hY = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if u <= f {
		aX = aW
		goto B
	}
	E = aW
	c3 = u + -1
aR:
	c4 = c0 + E
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+-8)))
	if c5 <= c2 {
		aX = E
		goto B
	}
	c6 = aV + E
	c7 = 2147483647
	if uint32(c6) < uint32(c7) {
		goto aS
	}
	c8 = c7
aT:
	c9 = aU + c8
	hZ = *(*int32)(unsafe.Add(a, uint32(c4+-4)))
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = hZ
	*(*int32)(unsafe.Add(a, uint32(c9))) = c5
	da = E + -8
	db = c3 + -1
	if f <= db {
		E = da
		c3 = db
		goto aR
	}
	aX = da
B:
	dc = aX + aV
	dd = 2147483647
	if uint32(dc) < uint32(dd) {
		goto aU
	}
	de = dd
aV:
	df = aU + de
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = hY
	*(*int32)(unsafe.Add(a, uint32(df))) = c2
	dg = u + 1
	if dg < u {
		goto aW
	}
	aY = dg
aX:
	if aY < cZ {
		u = aY
		goto aQ
	}
aP:
	if aT < 1 {
		a1 = f
		goto aY
	}
	h0 = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	kb = *(*float64)(unsafe.Add(a, _consts[67]))
	Z = base.I32_trunc_sat_f64_u(kb)
	dh = Y + Z
	aa = Y + (Z + f<<3)
	v = f
	di = f
aZ:
	aZ = v << 3
	a0 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	dj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if v <= f {
		goto C
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dh+aZ+-4)))
	if dk+1 < dj {
		goto C
	}
	if a0 <= dk {
		ab = v
		goto D
	}
	dl = aZ + -8
	h1 = *(*int32)(unsafe.Add(a, uint32(dh+dl)))
	dm = dl + Z
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto a0
	}
	do = dn
a1:
	dp = Y + do
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(dp))) = h1
	ab = v
D:
	du = di + 1
	if du < cZ {
		aa = aa + 8
		v = ab
		di = du
		goto aZ
	}
	a1 = ab
aY:
	*(*int32)(unsafe.Add(a, _consts[63])) = a1
	dv = a1 - f
	F = *(*int32)(unsafe.Add(a, _consts[63]))
	h2 = m.G0
	a2 = h2 - 16
	m.G0 = a2
	if cM < 1 {
		af = F
		goto g
	}
	if dv < 1 {
		af = F
		goto g
	}
	dw = 0
	kc = *(*float64)(unsafe.Add(a, _consts[67]))
	dx = *(*int32)(unsafe.Add(a, _consts[0]))
	dy = F
	bK = kc
	a3 = dw
	a4 = dw
a2:
	dz = dx + base.I32_trunc_sat_f64_u(bK)
	dA = 3
	dB = dz + (a4+c)<<(uint(dA)%32)
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = dz + (a3+f)<<(uint(dA)%32)
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dE < dC {
		goto a3
	}
	a5 = dE
a4:
	ac = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	h3 = base.B2i32(ac < ad)
	if ac < ad {
		goto a5
	}
	a6 = ad
a6:
	if a6 < a5 {
		ae = dy
		ga = bK
		goto a7
	}
	Fn8835(m, a2, 1)
	a = m.M
	h4 = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[63]))
	f9 = *(*float64)(unsafe.Add(a, _consts[67]))
	dF = h5<<3 + base.I32_trunc_sat_f64_u(f9)
	dG = 2147483647
	if uint32(dF) < uint32(dG) {
		goto a8
	}
	dH = dG
a9:
	dI = dx + dH
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(dI))) = a5
	h6 = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[63]))
	dJ = h7 + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = dJ
	ae = dJ
	ga = f9
a7:
	dK = a4 + h3
	if cM <= dK {
		af = ae
		goto g
	}
	dL = a3 + base.B2i32(ad <= ac)
	if dL < dv {
		dy = ae
		bK = ga
		a3 = dL
		a4 = dK
		goto a2
	}
	af = ae
g:
	m.G0 = a2 + 16
	ag = af - F
	dM = ag << 3
	if dM == 0 {
		goto ba
	}
	kd = *(*float64)(unsafe.Add(a, _consts[67]))
	dN = aI + base.I32_trunc_sat_f64_u(kd)
	base.MemoryCopy(m, dN+c<<3, dN+F<<3, dM)
ba:
	h8 = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = ag + c
	a7 = *(*int32)(unsafe.Add(a, _consts[59]))
	a8 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a7 < a8 {
		h = a7
		n = ag
		r = a8
		goto ai
	}
	e = a7
	j = ag
	k = a8
b:
	if k <= e {
		goto bb
	}
	jl = *(*int32)(unsafe.Add(a, _consts[60]))
	if jl <= e {
		fR = -1
		goto E
	}
	ky = *(*float64)(unsafe.Add(a, _consts[61]))
	if base.F64_eq(ky, float64(0)) != 0 {
		goto bc
	}
	jm = 0
	jn = *(*int32)(unsafe.Add(a, _consts[0]))
	kz = *(*float64)(unsafe.Add(a, _consts[62]))
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(jn+base.I32_trunc_sat_f64_u(kz)+e<<1)+4)))
	fS = jo
bd:
	if fS == 93 {
		goto be
	}
bb:
	gw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gw
	gx = 4676385680652238848
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gw
	Fn9243(m, b, b+96)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bV = bU
	goto Y
X:
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[0]))
	jM = *(*float64)(unsafe.Add(a, _consts[62]))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR+base.I32_trunc_sat_f64_u(jM)+q)+4)))
	bU = gS
	goto o
Z:
	gV = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = Fn9248(m, c, R)
	a = m.M
	aC = Fn9250(m, c, bZ, 1114111)
	a = m.M
	b0 = aC << 3
	if b0 == gV {
		goto bf
	}
	jO = *(*float64)(unsafe.Add(a, _consts[67]))
	b1 = bY + base.I32_trunc_sat_f64_u(jO)
	b2 = 3
	base.MemoryCopy(m, b1+c<<(uint(b2)%32), b1+(bZ+c)<<(uint(b2)%32), b0)
bf:
	*(*int32)(unsafe.Add(a, _consts[63])) = aC + c
	aD = aC
	aE = bY
	goto aa
c:
	g0 = 0
	b4 = Fn8843(m, 2, g0)
	a = m.M
	jQ = *(*float64)(unsafe.Add(a, _consts[70]))
	b5 = aE + b4*24 + base.I32_trunc_sat_f64_u(jQ)
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = c
	b6 = b4
	goto ab
a:
	return 0
q:
	b8 = b7
	goto af
ae:
	g8 = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[0]))
	jT = *(*float64)(unsafe.Add(a, _consts[62]))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9+base.I32_trunc_sat_f64_u(jT)+g)+4)))
	b7 = ha
	goto q
bg:
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	i = g
	o = aF
	H = l
bh:
	ip = *(*int32)(unsafe.Add(a, _consts[60]))
	if ip <= i {
		dV = -1
		goto F
	}
	ki = *(*float64)(unsafe.Add(a, _consts[61]))
	if base.F64_eq(ki, float64(0)) != 0 {
		goto bi
	}
	iq = 0
	ir = *(*int32)(unsafe.Add(a, _consts[0]))
	kj = *(*float64)(unsafe.Add(a, _consts[62]))
	is = int32(*(*uint16)(unsafe.Add(a, uint32(ir+base.I32_trunc_sat_f64_u(kj)+i<<1)+4)))
	dW = is
bj:
	if dW != 45 {
		e = i
		j = o
		k = H
		goto b
	}
	ah = i + 1
	if H <= ah {
		e = i
		j = o
		k = H
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, _consts[60]))
	if iw <= ah {
		dX = -1
		goto G
	}
	kl = *(*float64)(unsafe.Add(a, _consts[61]))
	if base.F64_eq(kl, float64(0)) != 0 {
		goto bk
	}
	ix = 0
	iy = *(*int32)(unsafe.Add(a, _consts[0]))
	km = *(*float64)(unsafe.Add(a, _consts[62]))
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(iy+base.I32_trunc_sat_f64_u(km)+ah<<1)+4)))
	dY = iz
bl:
	if dY != 45 {
		e = i
		j = o
		k = H
		goto b
	}
	dZ = 2
	*(*int32)(unsafe.Add(a, _consts[59])) = i + dZ
	d0 = o + c
	if o < dZ {
		goto bm
	}
	iD = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	ko = *(*float64)(unsafe.Add(a, _consts[67]))
	bd = base.I32_trunc_sat_f64_u(ko)
	d1 = bc + bd
	w = c + 1
bn:
	be = w << 3
	d2 = d1 + be
	iE = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if w <= c {
		bf = be
		goto H
	}
	I = be
	d4 = w + -1
bo:
	d5 = d1 + I
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+-8)))
	if d6 <= d3 {
		bf = I
		goto H
	}
	d7 = bd + I
	d8 = 2147483647
	if uint32(d7) < uint32(d8) {
		goto bp
	}
	d9 = d8
bq:
	ea = bc + d9
	iF = *(*int32)(unsafe.Add(a, uint32(d5+-4)))
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = iF
	*(*int32)(unsafe.Add(a, uint32(ea))) = d6
	eb = I + -8
	ec = d4 + -1
	if c <= ec {
		I = eb
		d4 = ec
		goto bo
	}
	bf = eb
H:
	ed = bf + bd
	ee = 2147483647
	if uint32(ed) < uint32(ee) {
		goto br
	}
	ef = ee
bs:
	eg = bc + ef
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = iE
	*(*int32)(unsafe.Add(a, uint32(eg))) = d3
	eh = w + 1
	if eh < w {
		goto bt
	}
	bg = eh
bu:
	if bg < d0 {
		w = bg
		goto bn
	}
bm:
	if o < 1 {
		bj = c
		goto bv
	}
	iG = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	kp = *(*float64)(unsafe.Add(a, _consts[67]))
	aj = base.I32_trunc_sat_f64_u(kp)
	ei = ai + aj
	ak = ai + (aj + c<<3)
	x = c
	ej = c
bw:
	bh = x << 3
	bi = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	ek = *(*int32)(unsafe.Add(a, uint32(ak)))
	if x <= c {
		goto I
	}
	el = *(*int32)(unsafe.Add(a, uint32(ei+bh+-4)))
	if el+1 < ek {
		goto I
	}
	if bi <= el {
		al = x
		goto J
	}
	em = bh + -8
	iH = *(*int32)(unsafe.Add(a, uint32(ei+em)))
	en = em + aj
	eo = 2147483647
	if uint32(en) < uint32(eo) {
		goto bx
	}
	ep = eo
by:
	eq = ai + ep
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(eq))) = iH
	al = x
J:
	ev = ej + 1
	if ev < d0 {
		ak = ak + 8
		x = al
		ej = ev
		goto bw
	}
	bj = al
bv:
	*(*int32)(unsafe.Add(a, _consts[63])) = bj
	ew = bj - c
	d = *(*int32)(unsafe.Add(a, _consts[63]))
	bk = Fn9273(m)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	if bk < 0 {
		goto bz
	}
	ex = b + 480
	iJ = 0
	iK = m.G0
	J = iK - 16
	m.G0 = J
	iL = *(*int32)(unsafe.Add(a, _consts[63]))
	ey = (iL + 1) << 3
	bl = *(*int32)(unsafe.Add(a, _consts[68]))
	if ey <= bl {
		goto bA
	}
	if bl != 0 {
		goto bB
	}
	P = float64(4096)
bC:
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto K
	}
	ez = base.I32_trunc_sat_f64_s(P)
bD:
	K = ez
bE:
	if K < ey {
		K = K << 1
		goto bE
	}
	Fn8829(m, J, K)
	a = m.M
	k9 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	gb = *(*float64)(unsafe.Add(a, uint32(J)))
	gc = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(gc, float64(0)) != 0 {
		goto L
	}
	iN = 0
	iO = *(*int32)(unsafe.Add(a, _consts[63]))
	eA = iO << 3
	if eA == iN {
		goto L
	}
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, eB+base.I32_trunc_sat_f64_u(gb), eB+base.I32_trunc_sat_f64_u(gc), eA)
L:
	*(*int64)(unsafe.Add(a, _consts[69])) = k9
	iP = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = gb
	*(*int32)(unsafe.Add(a, _consts[68])) = K
bA:
	gt = 0
	*(*int64)(unsafe.Add(a, uint32(ex)+8)) = gt
	*(*int64)(unsafe.Add(a, uint32(ex))) = gt
	m.G0 = J + 16
	iQ = 0
	iR = *(*int32)(unsafe.Add(a, _consts[63]))
	kq = *(*float64)(unsafe.Add(a, _consts[67]))
	eC = iR<<3 + base.I32_trunc_sat_f64_u(kq)
	eD = 2147483647
	if uint32(eC) < uint32(eD) {
		goto bF
	}
	eE = eD
bG:
	eF = bb + eE
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(eF))) = bk
	iS = 0
	iT = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = iT + 1
bz:
	la = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = la
	lb = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	lc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ld
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bN
	gu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bN
	kr = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	eG = Fn10151(m, b+256, b+240)
	a = m.M
	if eG != 2 {
		eI = eG
		goto bH
	}
	if gv == 2 {
		goto h
	}
	if gv&4294967167 != 67 {
		goto h
	}
	eH = base.I32_trunc_sat_f64_u(kr)
	if eH == 0 {
		goto bI
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bb+eH)))
	eI = base.B2i32(iU == 0)
bH:
	if eI == 0 {
		goto h
	}
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
bJ:
	lk = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ll
	iW = *(*int32)(unsafe.Add(a, _consts[63]))
	bm = iW - d
	eJ = bm + d
	if bm < 2 {
		goto bK
	}
	iX = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	ks = *(*float64)(unsafe.Add(a, _consts[67]))
	bo = base.I32_trunc_sat_f64_u(ks)
	eK = bn + bo
	y = d + 1
bL:
	bp = y << 3
	eL = eK + bp
	iY = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if y <= d {
		bq = bp
		goto M
	}
	L = bp
	eN = y + -1
bM:
	eO = eK + L
	eP = *(*int32)(unsafe.Add(a, uint32(eO+-8)))
	if eP <= eM {
		bq = L
		goto M
	}
	eQ = bo + L
	eR = 2147483647
	if uint32(eQ) < uint32(eR) {
		goto bN
	}
	eS = eR
bO:
	eT = bn + eS
	iZ = *(*int32)(unsafe.Add(a, uint32(eO+-4)))
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = iZ
	*(*int32)(unsafe.Add(a, uint32(eT))) = eP
	eU = L + -8
	eV = eN + -1
	if d <= eV {
		L = eU
		eN = eV
		goto bM
	}
	bq = eU
M:
	eW = bq + bo
	eX = 2147483647
	if uint32(eW) < uint32(eX) {
		goto bP
	}
	eY = eX
bQ:
	eZ = bn + eY
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = iY
	*(*int32)(unsafe.Add(a, uint32(eZ))) = eM
	e0 = y + 1
	if e0 < y {
		goto bR
	}
	br = e0
bS:
	if br < eJ {
		y = br
		goto bL
	}
bK:
	if bm < 1 {
		bu = d
		goto bT
	}
	i0 = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	kt = *(*float64)(unsafe.Add(a, _consts[67]))
	an = base.I32_trunc_sat_f64_u(kt)
	e1 = am + an
	ao = am + (an + d<<3)
	z = d
	e2 = d
bU:
	bs = z << 3
	bt = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if z <= d {
		goto N
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e1+bs+-4)))
	if e4+1 < e3 {
		goto N
	}
	if bt <= e4 {
		ap = z
		goto O
	}
	e5 = bs + -8
	i1 = *(*int32)(unsafe.Add(a, uint32(e1+e5)))
	e6 = e5 + an
	e7 = 2147483647
	if uint32(e6) < uint32(e7) {
		goto bV
	}
	e8 = e7
bW:
	e9 = am + e8
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(e9))) = i1
	ap = z
O:
	fe = e2 + 1
	if fe < eJ {
		ao = ao + 8
		z = ap
		e2 = fe
		goto bU
	}
	bu = ap
bT:
	*(*int32)(unsafe.Add(a, _consts[63])) = bu
	ff = bu - d
	i2 = 0
	aq = *(*int32)(unsafe.Add(a, _consts[63]))
	bv = 1114111
	i3 = m.G0
	ar = i3 - 16
	m.G0 = ar
	if ff < 1 {
		au = i2
		bz = aq
		goto P
	}
	i4 = 0
	fg = *(*int32)(unsafe.Add(a, _consts[0]))
	ku = *(*float64)(unsafe.Add(a, _consts[67]))
	as = fg + d<<3
	bw = d + 1
	bx = i4
	fh = aq
	bL = ku
bX:
	fi = base.I32_trunc_sat_f64_u(bL)
	fj = *(*int32)(unsafe.Add(a, uint32(as+fi)))
	if fj <= bx {
		at = fh
		ge = bL
		fq = fi
		goto bY
	}
	Fn8835(m, ar, 1)
	a = m.M
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, _consts[63]))
	gd = *(*float64)(unsafe.Add(a, _consts[67]))
	fk = base.I32_trunc_sat_f64_u(gd)
	fl = i6<<3 + fk
	fm = 2147483647
	if uint32(fl) < uint32(fm) {
		goto bZ
	}
	fn = fm
b0:
	fo = fg + fn
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = fj + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = bx
	i7 = 0
	i8 = *(*int32)(unsafe.Add(a, _consts[63]))
	fp = i8 + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = fp
	at = fp
	ge = gd
	fq = fk
bY:
	fr = *(*int32)(unsafe.Add(a, uint32(as+fq+4)))
	by = fr + 1
	if bv <= fr {
		au = by
		bz = at
		goto P
	}
	if bw < ff+d {
		as = as + 8
		bw = bw + 1
		bx = by
		fh = at
		bL = ge
		goto bX
	}
	au = by
	bz = at
P:
	if bv < au {
		fx = bz
		goto b1
	}
	Fn8835(m, ar, 1)
	a = m.M
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, _consts[0]))
	jb = *(*int32)(unsafe.Add(a, _consts[63]))
	kv = *(*float64)(unsafe.Add(a, _consts[67]))
	fs = jb<<3 + base.I32_trunc_sat_f64_u(kv)
	ft = 2147483647
	if uint32(fs) < uint32(ft) {
		goto b2
	}
	fu = ft
b3:
	fv = ja + fu
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(fv))) = au
	jc = 0
	jd = *(*int32)(unsafe.Add(a, _consts[63]))
	fw = jd + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = fw
	fx = fw
b1:
	m.G0 = ar + 16
	fy = fx - aq
	N = *(*int32)(unsafe.Add(a, _consts[63]))
	je = m.G0
	bA = je - 16
	m.G0 = bA
	if ew < 1 {
		ay = N
		goto i
	}
	if fy < 1 {
		ay = N
		goto i
	}
	fz = 0
	kw = *(*float64)(unsafe.Add(a, _consts[67]))
	fA = *(*int32)(unsafe.Add(a, _consts[0]))
	fB = N
	bM = kw
	bB = fz
	bC = fz
b4:
	fC = fA + base.I32_trunc_sat_f64_u(bM)
	fD = 3
	fE = fC + (bC+c)<<(uint(fD)%32)
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = fC + (bB+aq)<<(uint(fD)%32)
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if fH < fF {
		goto b5
	}
	bD = fH
b6:
	av = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	jf = base.B2i32(av < aw)
	if av < aw {
		goto b7
	}
	bE = aw
b8:
	if bE < bD {
		ax = fB
		gg = bM
		goto b9
	}
	Fn8835(m, bA, 1)
	a = m.M
	jg = 0
	jh = *(*int32)(unsafe.Add(a, _consts[63]))
	gf = *(*float64)(unsafe.Add(a, _consts[67]))
	fI = jh<<3 + base.I32_trunc_sat_f64_u(gf)
	fJ = 2147483647
	if uint32(fI) < uint32(fJ) {
		goto ca
	}
	fK = fJ
cb:
	fL = fA + fK
	*(*int32)(unsafe.Add(a, uint32(fL)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(fL))) = bD
	ji = 0
	jj = *(*int32)(unsafe.Add(a, _consts[63]))
	fM = jj + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = fM
	ax = fM
	gg = gf
b9:
	fN = bC + jf
	if ew <= fN {
		ay = ax
		goto i
	}
	fO = bB + base.B2i32(aw <= av)
	if fO < fy {
		fB = ax
		bM = gg
		bB = fO
		bC = fN
		goto b4
	}
	ay = ax
i:
	m.G0 = bA + 16
	az = ay - N
	fP = az << 3
	if fP == 0 {
		goto cc
	}
	kx = *(*float64)(unsafe.Add(a, _consts[67]))
	fQ = bb + base.I32_trunc_sat_f64_u(kx)
	base.MemoryCopy(m, fQ+c<<3, fQ+N<<3, fP)
cc:
	jk = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = az + c
	bF = *(*int32)(unsafe.Add(a, _consts[59]))
	bG = *(*int32)(unsafe.Add(a, _consts[60]))
	if bF < bG {
		i = bF
		o = az
		H = bG
		goto bh
	}
	e = bF
	j = az
	k = bG
	goto b
aq:
	gr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gr
	gs = 4680689718919168000
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gr
	Fn9243(m, b, b+16)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if l <= g {
		goto Q
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = g
	a9 = aF
	dO = l
cd:
	ia = *(*int32)(unsafe.Add(a, _consts[60]))
	if ia <= G {
		dP = -1
		goto R
	}
	ke = *(*float64)(unsafe.Add(a, _consts[61]))
	if base.F64_eq(ke, float64(0)) != 0 {
		goto ce
	}
	ib = 0
	ic = *(*int32)(unsafe.Add(a, _consts[0]))
	kf = *(*float64)(unsafe.Add(a, _consts[62]))
	id = int32(*(*uint16)(unsafe.Add(a, uint32(ic+base.I32_trunc_sat_f64_u(kf)+G<<1)+4)))
	ba = id
cf:
	if ba == 93 {
		e = G
		j = a9
		k = dO
		goto b
	}
	if ba == -1 {
		goto Q
	}
	ii = Fn9275(m)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kX
	kY = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kY
	gl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gl
	gm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gm
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gl
	kh = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	dQ = Fn10151(m, b+336, b+320)
	a = m.M
	if dQ != 2 {
		dS = dQ
		goto cg
	}
	if gn == 2 {
		goto j
	}
	if gn&4294967167 != 67 {
		goto j
	}
	dR = base.I32_trunc_sat_f64_u(kh)
	if dR == 0 {
		goto ch
	}
	ik = *(*int32)(unsafe.Add(a, uint32(h9+dR)))
	dS = base.B2i32(ik == 0)
cg:
	if dS == 0 {
		goto j
	}
ch:
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k2
ci:
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k8
	im = 0
	dT = *(*int32)(unsafe.Add(a, _consts[59]))
	dU = *(*int32)(unsafe.Add(a, _consts[60]))
	if dT < dU {
		G = dT
		a9 = ii + a9
		dO = dU
		goto cd
	}
Q:
	gp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gp
	gq = 4676385680652238848
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gp
	Fn9243(m, b, b+272)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aH = b9
	goto ah
ag:
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[0]))
	jW = *(*float64)(unsafe.Add(a, _consts[62]))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hg+base.I32_trunc_sat_f64_u(jW)+S)+4)))
	b9 = hh
	goto r
s:
	if aG != 45 {
		goto e
	}
	if aH == 45 {
		goto bg
	}
	goto e
t:
	cb = ca
	goto ak
aj:
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[0]))
	jZ = *(*float64)(unsafe.Add(a, _consts[62]))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn+base.I32_trunc_sat_f64_u(jZ)+h)+4)))
	ca = ho
	goto t
u:
	cd = cc
	goto am
al:
	ht = 0
	hu = *(*int32)(unsafe.Add(a, _consts[0]))
	j2 = *(*float64)(unsafe.Add(a, _consts[62]))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(hu+base.I32_trunc_sat_f64_u(j2)+T)+4)))
	cc = hv
	goto u
v:
	cf = ce
	goto ap
ao:
	hA = 0
	hB = *(*int32)(unsafe.Add(a, _consts[0]))
	j5 = *(*float64)(unsafe.Add(a, _consts[62]))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB+base.I32_trunc_sat_f64_u(j5)+A)+4)))
	ce = hC
	goto v
au:
	cp = cn
	goto av
aw:
	cv = ct
	goto ax
ay:
	aN = 2147483647
	goto az
x:
	cH = aO + V
	cI = 2147483647
	if uint32(cH) < uint32(cI) {
		goto cj
	}
	cJ = cI
ck:
	cK = U + cJ
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(cK))) = cA
	X = t + 1
	goto y
aC:
	cF = cD
	goto aD
cj:
	cJ = cH
	goto ck
z:
	hM = Fn10005(m, O)
	a = m.M
	cP = hM
	goto aI
aG:
	O = base.F64_convert_i32_s(aS)
	goto aH
aK:
	cU = cS
	goto aL
f:
	kP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kU
	Fn8847(m, b+480, b+144, b+128, b+112)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto aO
aS:
	c8 = c6
	goto aT
aU:
	de = dc
	goto aV
aW:
	aY = 2147483647
	goto aX
C:
	dq = aZ + Z
	dr = 2147483647
	if uint32(dq) < uint32(dr) {
		goto cl
	}
	ds = dr
cm:
	dt = Y + ds
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(dt))) = dj
	ab = v + 1
	goto D
a0:
	do = dm
	goto a1
cl:
	ds = dq
	goto cm
a3:
	a5 = dC
	goto a4
a5:
	a6 = ac
	goto a6
a8:
	dH = dF
	goto a9
R:
	ba = dP
	goto cf
ce:
	ie = 0
	ig = *(*int32)(unsafe.Add(a, _consts[0]))
	kg = *(*float64)(unsafe.Add(a, _consts[62]))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig+base.I32_trunc_sat_f64_u(kg)+G)+4)))
	dP = ih
	goto R
j:
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k6
	Fn8846(m, b+480, b+304, b+288)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	goto ci
F:
	dW = dV
	goto bj
bi:
	it = 0
	iu = *(*int32)(unsafe.Add(a, _consts[0]))
	kk = *(*float64)(unsafe.Add(a, _consts[62]))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(iu+base.I32_trunc_sat_f64_u(kk)+i)+4)))
	dV = iv
	goto F
G:
	dY = dX
	goto bl
bk:
	iA = 0
	iB = *(*int32)(unsafe.Add(a, _consts[0]))
	kn = *(*float64)(unsafe.Add(a, _consts[62]))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(iB+base.I32_trunc_sat_f64_u(kn)+ah)+4)))
	dX = iC
	goto G
bp:
	d9 = d7
	goto bq
br:
	ef = ed
	goto bs
bt:
	bg = 2147483647
	goto bu
I:
	er = bh + aj
	es = 2147483647
	if uint32(er) < uint32(es) {
		goto cn
	}
	et = es
co:
	eu = ai + et
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(eu))) = ek
	al = x + 1
	goto J
bx:
	ep = en
	goto by
cn:
	et = er
	goto co
K:
	iM = Fn10005(m, P)
	a = m.M
	ez = iM
	goto bD
bB:
	P = base.F64_convert_i32_s(bl)
	goto bC
bF:
	eE = eC
	goto bG
h:
	le = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lj
	Fn8847(m, b+480, b+224, b+208, b+192)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto bJ
bN:
	eS = eQ
	goto bO
bP:
	eY = eW
	goto bQ
bR:
	br = 2147483647
	goto bS
N:
	fa = bs + an
	fb = 2147483647
	if uint32(fa) < uint32(fb) {
		goto cp
	}
	fc = fb
cq:
	fd = am + fc
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(fd))) = e3
	ap = z + 1
	goto O
bV:
	e8 = e6
	goto bW
cp:
	fc = fa
	goto cq
bZ:
	fn = fl
	goto b0
b2:
	fu = fs
	goto b3
b5:
	bD = fF
	goto b6
b7:
	bE = av
	goto b8
ca:
	fK = fI
	goto cb
be:
	jt = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = e + 1
	if bT == jt {
		goto S
	}
	gy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gy
	lm = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ln
	gz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gy
	kB = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	fT = Fn10151(m, b+80, b+64)
	a = m.M
	if fT != 2 {
		fV = fT
		goto cr
	}
	if gA == 2 {
		goto d
	}
	if gA&4294967167 != 67 {
		goto d
	}
	fU = base.I32_trunc_sat_f64_u(kB)
	if fU == 0 {
		goto S
	}
	ju = 0
	jv = *(*int32)(unsafe.Add(a, _consts[0]))
	jw = *(*int32)(unsafe.Add(a, uint32(jv+fU)))
	fV = base.B2i32(jw == ju)
cr:
	if fV == 0 {
		goto d
	}
S:
	lo = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lp
	jx = 0
	aA = Fn9248(m, c, j)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, _consts[66]))
	if fW&2 == jx {
		aB = aA
		goto T
	}
	if aA < 1 {
		aB = aA
		goto T
	}
	jy = Fn9247(m, c, aA, base.B2i32(fW&144 == 0))
	a = m.M
	aB = jy
T:
	kC = *(*float64)(unsafe.Add(a, uint32(b+32)))
	if base.F64_ne(kC, float64(0)) != 0 {
		goto cs
	}
	jz = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = aB
	bJ = jz
ct:
	if bI != 1 {
		goto k
	}
	kE = *(*float64)(unsafe.Add(a, _consts[67]))
	f2 = bJ + base.I32_trunc_sat_f64_u(kE) + c<<3
	jB = *(*int32)(unsafe.Add(a, uint32(f2)))
	if jB != 0 {
		goto k
	}
	jC = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	if jC < 1114111 {
		goto k
	}
	jD = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	jE = Fn8843(m, 3, jD)
	a = m.M
	f5 = jE
cu:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, _consts[64])) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, _consts[65])) = lr
	f6 = f5
	goto ac
E:
	fS = fR
	goto bd
bc:
	jp = 0
	jq = *(*int32)(unsafe.Add(a, _consts[0]))
	kA = *(*float64)(unsafe.Add(a, _consts[62]))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+base.I32_trunc_sat_f64_u(kA)+e)+4)))
	fR = jr
	goto E
cs:
	jA = 0
	fX = *(*int32)(unsafe.Add(a, _consts[0]))
	fY = Fn9248(m, c, aB)
	a = m.M
	bH = Fn9250(m, c, fY, 1114111)
	a = m.M
	fZ = bH << 3
	if fZ == jA {
		goto cv
	}
	kD = *(*float64)(unsafe.Add(a, _consts[67]))
	f0 = fX + base.I32_trunc_sat_f64_u(kD)
	f1 = 3
	base.MemoryCopy(m, f0+c<<(uint(f1)%32), f0+(fY+c)<<(uint(f1)%32), fZ)
cv:
	*(*int32)(unsafe.Add(a, _consts[63])) = bH + c
	bI = bH
	bJ = fX
	goto ct
k:
	jF = 0
	f3 = Fn8843(m, 2, jF)
	a = m.M
	kF = *(*float64)(unsafe.Add(a, _consts[70]))
	f4 = bJ + f3*24 + base.I32_trunc_sat_f64_u(kF)
	*(*int32)(unsafe.Add(a, uint32(f4)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = c
	f5 = f3
	goto cu
}

package p217

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p216"
	"math"
	"unsafe"
)

func Fn156(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var an, a, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, k, az, aA int32
	var aB, l, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, n int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var c, a2, a3, a4, a5, o, p, a6, a7, a8, a9, ba, bb, bc, bd, q int64
	var r, be, bf, s, bg, bh, bi, bj, bk, bl, bm, bn, d, t, u, v int64
	var w, x, bo, bp, bq, br, e, bs, bt, bu, bv, y, bw, bx, z, by int64
	var bz, A, B, C, D, bA, bB, bC, bD, E, F, G, H, bE, bF, bG int64
	var bH, I, bI, f, bJ, bK, bL, bM, J, g, K, L, N, O, P, Q int64
	var bN, bO, R, bP, bQ, S, bR, bS, T, bT, bU, U, V, W, X, Y int64
	var Z, bV, bW, aa, ab, ac, ad, bX, bY, bZ, b0, b1, ae, b2, b3, af int64
	var b4, h, b5, b6, b7, b8, ag, ah, i, j, b9, ca int64
	var cb, cc, cd, ce, ai, aj, cf, cg, ak, al, ch, ci, am float64
	an = m.G0
	a = an - 3232
	m.G0 = a
	if 33030144 <= uint32(a+1168) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ao-(a+1168)) < 131073 {
		goto e
	}
	Fn8678(m, a+1168)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	a2 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a3
	Fn10157(m, a+1152, a+752, 183536, 6175896)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = a5
	Fn10157(m, a+1136, a+736, 368, 6175968)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	if o == 0 {
		goto m
	}
	if o != 7 {
		goto f
	}
	cb = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	if base.I32_trunc_sat_f64_u(cb) != 0 {
		goto f
	}
m:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = p
n:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bb
	at = Fn10129(m, a+704, 469880, 5)
	b = m.M
	if at != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = 4695980283529265152
p:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bh
q:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bn
	Fn10157(m, a+3216, a+624, 430584, 6176328)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = d
	t = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = t
	if d == 0 {
		goto g
	}
	cd = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	k = base.I32_trunc_sat_f64_u(cd)
	if d != 7 {
		goto r
	}
	if k == 0 {
		goto g
	}
r:
	az = 0
	aA = *(*int32)(unsafe.Add(b, _consts[1]))
	aB = Fn10113(m, aA+8397, az)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = base.F64_convert_i32_u(aB)
	l = base.I32_wrap_i64(d)
	if l == 81 {
		goto s
	}
	if l != 72 {
		goto t
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(b, _consts[2]))
	aE = *(*int32)(unsafe.Add(b, uint32(aD+k)+12))
	if aE == aC {
		goto u
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = u
	Fn10157(m, a+1056, a+464, 97256, 6176544)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = w
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = br
	Fn9870(m, a+3216, a+448, a+432, a+416)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
v:
	ce = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	y = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = ce
	g = y
h:
	n = base.I32_wrap_i64(g)
	if n == 81 {
		goto w
	}
	if n != 72 {
		goto x
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(b, _consts[2]))
	cg = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	aR = *(*int32)(unsafe.Add(b, uint32(aQ+base.I32_trunc_sat_f64_u(cg))+12))
	if aR == aP {
		goto y
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = K
	Fn10157(m, a+1040, a+160, 97264, 6176688)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bO
	Fn9870(m, a+1072, a+144, a+128, a+112)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
b:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	ci = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	h = b4
	am = ci
z:
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = h
	if h&4294967167 != 67 {
		goto A
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b6
i:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ah
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = i
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = j
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = j
	Fn10143(m, l0, 5, a+768)
	b = m.M
	m.G0 = a + 3232
	return
a:
	return
f:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = a7
	Fn10157(m, a+1104, a+720, 139696, 6176040)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = a9
	goto n
B:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bj
	Fn9072(m, a+992, a+640)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto q
o:
	bc = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bd
	Fn10157(m, a+3216, a+688, 183536, 6176112)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = q
	Fn10157(m, a+1088, a+672, 368, 6176184)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bf
	Fn10157(m, a+3216, a+656, 3152, 6176256)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	cc = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	s = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = s
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = cc
	if s&4294967167 != 67 {
		goto B
	}
	goto p
j:
	cf = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	J = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = J
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = cf
	g = J
	goto h
c:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = f
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = f
	Fn9106(m, a+3216, a+512, a+496, a+480)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto j
g:
	Fn10017(m, 42, 97192)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	E = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = E
	Fn10157(m, a+1024, a+352, 97256, 6328392)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = G
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bH
	Fn9870(m, a+3216, a+336, a+320, a+304)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = I
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bI
	g = I
	goto h
s:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bx
	Fn8778(m, a+960, a+608)
	b = m.M
	z = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if 1 < uint64(z+-1) {
		goto C
	}
	ai = *(*float64)(unsafe.Add(b, uint32(a)+960))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto k
	}
	goto c
u:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = e
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = e
	Fn8733(m, a+3216, a+400, a+384, a+368)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto v
k:
	A = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = A
	Fn10157(m, a+1056, a+576, 97256, 6176616)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = C
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bD
	Fn9870(m, a+3216, a+560, a+544, a+528)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto j
C:
	if z == 0 {
		goto c
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bz
	aI = Fn10003(m, a+592)
	b = m.M
	if aI == 0 {
		goto c
	}
	goto k
d:
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ae
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = b3
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ae
	Fn9179(m, a+1072, a+192, a+176)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
x:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aa
	Fn10157(m, a+1008, a+64, 97264, 6328464)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ad
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = b0
	Fn9870(m, a+3216, a+48, a+32, a+16)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	ch = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	h = b1
	am = ch
	goto z
w:
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bS
	Fn8778(m, a+896, a+288)
	b = m.M
	T = *(*int64)(unsafe.Add(b, uint32(a)+904))
	if 1 < uint64(T+-1) {
		goto D
	}
	ak = *(*float64)(unsafe.Add(b, uint32(a)+896))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto l
	}
	goto d
y:
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = R
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bQ
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	Fn9192(m, a+1072, a+96, a+80)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
l:
	U = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = U
	Fn10157(m, a+1040, a+256, 97264, 6176760)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = Y
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bW
	Fn9870(m, a+1072, a+240, a+224, a+208)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
D:
	if T == 0 {
		goto d
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bU
	aV = Fn10003(m, a+272)
	b = m.M
	if aV == 0 {
		goto d
	}
	goto l
A:
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a))) = b8
	Fn9072(m, a+992, a)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aS, b, aT, aU, F, c, d, aV, e, w, aW, G, H, I, aX, aY int32
	var J, f, aZ, g, x, a0, K, L, N, a1, a2, O, h, a3, i, y int32
	var a4, P, Q, R, a5, a6, S, j, a7, k, z, a8, T, U, V, a9 int32
	var ba, bb, W, l, bc, n, A, bd, X, Y, Z, be, bf, aa, o, bg int32
	var p, B, bh, ab, ac, ad, bi, bj, ae, q, bk, r, C, bl, af, ag int32
	var ah, bm, bn, ai, s, bo, t, D, bp, aj, ak, al, bq, br, bs, am int32
	var u, bt, v, E, bu, an, ao, ap, bv, bw, bx int32
	var aq, by, bz, bA, bB, bC, bD, ar, as, at, au, bE, bF, bG, bH, bI int64
	var bJ, av, aw, bK, bL, bM, bN, bO, bP, bQ, bR, ax, ay, az, aA, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, aB, aC, aD, aE, ce, cf, cg, ch, ci, cj, aF int64
	var aG, ck, cl, cm, cn, co, cp, aH, aI, aJ, aK, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, aL, aM, aN, aO, cA, cB, cC, cD, cE, cF, cG int64
	var cH, aP, aQ, cI, cJ, cK, cL, cM, cN, aR int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 float64
	var c4, c5 float64
	aS = m.G0
	b = aS - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aT-(b+736)) < 131073 {
		goto b
	}
	Fn8678(m, b+736)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
b:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aq
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bz
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	cO = *(*float64)(unsafe.Add(a, uint32(l2)))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bA == 7 {
		goto l
	}
	d = F
m:
	if d == 0 {
		e = F
		goto n
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aV
n:
	if e == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[3])))
	if int32(uint32(w)>>16) != e {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	G = c + aW
	H = w & 65535
	I = H << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bB
	cP = *(*float64)(unsafe.Add(a, uint32(G+I+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cP
o:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = as
	at = 4683239486383980544
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ar
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	Fn9870(m, b+672, b+560, b+544, b+528)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	J = 0
	cQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG == 7 {
		goto p
	}
	f = J
q:
	if f == 0 {
		g = J
		goto r
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aZ
r:
	if g == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[4])))
	if int32(uint32(x)>>16) != g {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	K = c + a0
	L = x & 65535
	N = L << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bH
	cR = *(*float64)(unsafe.Add(a, uint32(K+N+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cR
s:
	av = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	Fn9881(m, b+672, b+496, b+480)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bN
	O = 0
	cS = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO == 7 {
		goto t
	}
	h = O
u:
	if h == 0 {
		i = O
		goto v
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = a3
v:
	if i == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[5])))
	if int32(uint32(y)>>16) != i {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	P = c + a4
	Q = y & 65535
	R = Q << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	cT = *(*float64)(unsafe.Add(a, uint32(P+R+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cT
w:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ay
	az = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = az
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bS
	Fn9870(m, b+672, b+448, b+432, b+416)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	S = 0
	cU = *(*float64)(unsafe.Add(a, uint32(l2)))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bU == 7 {
		goto x
	}
	j = S
y:
	if j == 0 {
		k = S
		goto z
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a7
z:
	if k == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[6])))
	if int32(uint32(z)>>16) != k {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	T = c + a8
	U = z & 65535
	V = U << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bV
	cV = *(*float64)(unsafe.Add(a, uint32(T+V+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cV
A:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b1
	Fn10157(m, b+688, b+384, 142088, 3827616)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	Fn9870(m, b+672, b+368, b+352, b+336)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b9
	W = 0
	cW = *(*float64)(unsafe.Add(a, uint32(l2)))
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ca == 7 {
		goto B
	}
	l = W
C:
	if l == 0 {
		n = W
		goto D
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bc
D:
	if n == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[7])))
	if int32(uint32(A)>>16) != n {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	X = c + bd
	Y = A & 65535
	Z = Y << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cb
	cX = *(*float64)(unsafe.Add(a, uint32(X+Z+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cX
E:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aC
	aD = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ce
	Fn9870(m, b+672, b+304, b+288, b+272)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aa = 0
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cg == 7 {
		goto F
	}
	o = aa
G:
	if o == 0 {
		p = aa
		goto H
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bg
H:
	if p == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[8])))
	if int32(uint32(B)>>16) != p {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ab = c + bh
	ac = B & 65535
	ad = ac << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ch
	cZ = *(*float64)(unsafe.Add(a, uint32(ab+ad+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cZ
I:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cl
	Fn9881(m, b+672, b+240, b+224)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ae = 0
	c0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cm == 7 {
		goto J
	}
	q = ae
K:
	if q == 0 {
		r = ae
		goto L
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bk
L:
	if r == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[9])))
	if int32(uint32(C)>>16) != r {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	af = c + bl
	ag = C & 65535
	ah = ag << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cn
	c1 = *(*float64)(unsafe.Add(a, uint32(af+ah+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c1
M:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aI
	aJ = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	Fn9870(m, b+672, b+192, b+176, b+160)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ai = 0
	c2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cs == 7 {
		goto N
	}
	s = ai
O:
	if s == 0 {
		t = ai
		goto P
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bo
P:
	if t == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[10])))
	if int32(uint32(D)>>16) != t {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aj = c + bp
	ak = D & 65535
	al = ak << 3
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ct
	c3 = *(*float64)(unsafe.Add(a, uint32(aj+al+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c3
Q:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cz
	Fn10157(m, b+672, b+128, 142104, 3827976)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aM
	aN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aN
	aO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aO
	cA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	Fn9876(m, b+672, b+112, b+96, b+80, b+64)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	am = 0
	c4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cE == 7 {
		goto R
	}
	u = am
S:
	if u == 0 {
		v = am
		goto T
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bt
T:
	if v == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[11])))
	if int32(uint32(E)>>16) != v {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	an = c + bu
	ao = E & 65535
	ap = ao << 3
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cF
	c5 = *(*float64)(unsafe.Add(a, uint32(an+ap+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c5
U:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cL
	Fn9870(m, b+672, b+32, b+16, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bx == 0 {
		goto V
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cN
W:
	m.G0 = b + 2784
	return
a:
	return
l:
	d = base.I32_trunc_sat_f64_u(cO)
	goto m
c:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	Fn9162(m, b+672, b+576, 444072, 3827328)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto o
p:
	f = base.I32_trunc_sat_f64_u(cQ)
	goto q
d:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bJ
	Fn9162(m, b+672, b+512, 444040, 3827400)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto s
t:
	h = base.I32_trunc_sat_f64_u(cS)
	goto u
e:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bR
	Fn9162(m, b+672, b+464, 444056, 3827472)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto w
x:
	j = base.I32_trunc_sat_f64_u(cU)
	goto y
f:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	Fn9162(m, b+672, b+400, 443768, 3827544)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto A
B:
	l = base.I32_trunc_sat_f64_u(cW)
	goto C
g:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cd
	Fn9162(m, b+672, b+320, 444056, 3827688)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto E
F:
	o = base.I32_trunc_sat_f64_u(cY)
	goto G
h:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	Fn9162(m, b+672, b+256, 444040, 3827760)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto I
J:
	q = base.I32_trunc_sat_f64_u(c0)
	goto K
i:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cp
	Fn9162(m, b+672, b+208, 444056, 3827832)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto M
N:
	s = base.I32_trunc_sat_f64_u(c2)
	goto O
j:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	Fn9162(m, b+672, b+144, 444672, 3827904)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto Q
R:
	u = base.I32_trunc_sat_f64_u(c4)
	goto S
k:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cH
	Fn9162(m, b+672, b+48, 444336, 3828048)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto U
V:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto W
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, aE, aF, F, c, g, aG, h, v, aH, G, H, I, aI, aJ int32
	var aK, J, aL, aM, aN, aO, K, i, aP, j, w, aQ, L, N, O, aR int32
	var P, Q, aS, R, k, aT, l, x, aU, S, T, U, aV, aW, aX, aY int32
	var V, n, aZ, o, y, a0, W, X, Y, a1, Z, aa, a2, ab, p, a3 int32
	var q, z, a4, ac, ad, ae, a5, a6, a7, af, r, a8, s, A, a9, ag int32
	var ah, ai, ba, bb, bc, bd, be, bf, aj, t, bg, u, B, bh, ak, al int32
	var am, bi, an, bj, bk, C int32
	var d, bl, bm, bn, bo, D, bp, bq, br, bs, bt, e, bu, bv, bw, bx int64
	var ao, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, ap, aq, bJ, bK int64
	var bL, bM, bN, ar, as, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, at, au, b5, b6, b7, b8, b9, ca, cb, av int64
	var aw, ax, ay, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, az, aA, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, E, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, f, aB, aC, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW float64
	var cX, cY, cZ, c0 float64
	_ = aL
	aD = m.G0
	b = aD - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aE-(b+672)) < 131073 {
		goto e
	}
	Fn8678(m, b+672)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	cK = *(*float64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bl == 7 {
		goto q
	}
	g = F
r:
	if g == 0 {
		h = F
		goto s
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aG
s:
	if h == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[12])))
	if int32(uint32(v)>>16) != h {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	G = c + aH
	H = v & 65535
	I = H << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	cL = *(*float64)(unsafe.Add(a, uint32(G+I+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cL
t:
	D = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	bp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bp
	if D == 0 {
		goto g
	}
	if D != 7 {
		goto u
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(cM) == 0 {
		goto g
	}
u:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = br
	Fn10157(m, b+528, b+496, 97528, 3438312)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bt
	f = *(*float64)(unsafe.Add(a, uint32(b)+528))
	e = *(*int64)(unsafe.Add(a, uint32(b)+536))
	Fn10157(m, b+624, b+480, 3152, 3438384)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bv
	if e != 1 {
		goto v
	}
	if base.F64_eq(f, float64(133)) != 0 {
		goto b
	}
	if base.F64_eq(f, float64(135)) != 0 {
		goto b
	}
w:
	if base.F64_eq(f, float64(140)) != 0 {
		goto h
	}
i:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ct
	aj = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cu == 7 {
		goto x
	}
	t = aj
y:
	if t == 0 {
		u = aj
		goto z
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bg
z:
	if u == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[13])))
	if int32(uint32(B)>>16) != u {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ak = c + bh
	al = B & 65535
	am = al << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	an = ak + am + B&65528 + 8
	E = cv
A:
	c0 = *(*float64)(unsafe.Add(a, uint32(an)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	cz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cD
	Fn9870(m, b+528, b+272, b+256, b+240)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	Fn10157(m, b+528, b+224, 130592, 3439320)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cH
	C = b + 656
B:
	cI = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
	m.G0 = b + 2720
	return
a:
	return
q:
	g = base.I32_trunc_sat_f64_u(cK)
	goto r
f:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	Fn9162(m, b+528, b+512, 245536, 3438240)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto t
C:
	Fn10017(m, 42, 96824)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96968)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bX
	aY = Fn10129(m, b+208, 80, 11)
	a = m.M
	if aY == 0 {
		goto D
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bZ
	V = 0
	cS = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto E
	}
	n = V
F:
	if n == 0 {
		o = V
		goto G
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aZ
G:
	if o == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[14])))
	if int32(uint32(y)>>16) != o {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	W = c + a0
	X = y & 65535
	Y = X << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	Z = W + Y + y&65528 + 8
	at = b1
H:
	cT = *(*float64)(unsafe.Add(a, uint32(Z)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	aa = c + l1
	cU = *(*float64)(unsafe.Add(a, uint32(aa)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cU
	au = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b5
	Fn10157(m, b+528, b+176, 234248, 3438888)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b7
	ab = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b8 == 7 {
		goto I
	}
	p = ab
J:
	if p == 0 {
		q = ab
		goto K
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a3
K:
	if q == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[15])))
	if int32(uint32(z)>>16) != q {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ac = c + a4
	ad = z & 65535
	ae = ad << 3
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b9
	cW = *(*float64)(unsafe.Add(a, uint32(ac+ae+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cW
L:
	av = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	Fn10157(m, b+528, b+144, 262944, 3439032)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ay
	cc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	Fn9876(m, b+528, b+128, b+112, b+96, b+80)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
D:
	af = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l2)))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ci == 7 {
		goto M
	}
	r = af
N:
	if r == 0 {
		s = af
		goto O
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = a8
O:
	if s == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[16])))
	if int32(uint32(A)>>16) != s {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ag = c + a9
	ah = A & 65535
	ai = ah << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cj
	cY = *(*float64)(unsafe.Add(a, uint32(ag+ai+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cY
P:
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	Fn9881(m, b+544, b+48, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc == 0 {
		goto C
	}
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	Fn9166(m, b+528, b+16, 130592, b, 3439176, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	C = b + 544
	goto B
d:
	if base.I32_wrap_i64(e) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(f) != 140 {
		goto i
	}
	goto h
b:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bx
	Fn10157(m, b+656, b+464, 124360, 3438456)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(ao+-1) {
		goto Q
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto n
	}
c:
	if e != 1 {
		goto d
	}
	goto w
v:
	J = base.I32_trunc_sat_f64_u(f)
	aL = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto R
	}
	if J == 133 {
		goto b
	}
R:
	if base.I32_wrap_i64(e) != 1 {
		goto d
	}
	if J != 135 {
		goto d
	}
	goto b
n:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	aO = Fn10129(m, b+432, 376, 9)
	a = m.M
	if aO == 0 {
		goto c
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bD
	K = 0
	cN = *(*float64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bE == 7 {
		goto S
	}
	i = K
T:
	if i == 0 {
		j = K
		goto U
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aP
U:
	if j == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[17])))
	if int32(uint32(w)>>16) != j {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	L = c + aQ
	N = w & 65535
	O = N << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	P = L + O + w&65528 + 8
	ap = bF
V:
	cO = *(*float64)(unsafe.Add(a, uint32(P)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ap
	Q = c + l1
	cP = *(*float64)(unsafe.Add(a, uint32(Q)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cP
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bJ
	Fn10157(m, b+592, b+400, 237168, 3438600)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	R = 0
	cQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bK == 7 {
		goto W
	}
	k = R
X:
	if k == 0 {
		l = R
		goto Y
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aT
Y:
	if l == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[18])))
	if int32(uint32(x)>>16) != l {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	S = c + aU
	T = x & 65535
	U = T << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bL
	cR = *(*float64)(unsafe.Add(a, uint32(S+U+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cR
Z:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	Fn10157(m, b+560, b+368, 262944, 3438744)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bQ
	Fn9876(m, b+528, b+352, b+336, b+320, b+304)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
Q:
	if ao == 0 {
		goto c
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bz
	aN = Fn10003(m, b+448)
	a = m.M
	if aN == 0 {
		goto c
	}
	goto n
S:
	i = base.I32_trunc_sat_f64_u(cN)
	goto T
o:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bH
	Fn9162(m, b+528, b+416, 245448, 3438528)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	P = b + 528
	ap = bI
	goto V
W:
	k = base.I32_trunc_sat_f64_u(cQ)
	goto X
p:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bN
	Fn9162(m, b+528, b+384, 245536, 3438672)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto Z
E:
	n = base.I32_trunc_sat_f64_u(cS)
	goto F
k:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	Fn9162(m, b+528, b+192, 245448, 3438816)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	Z = b + 528
	at = b4
	goto H
I:
	p = base.I32_trunc_sat_f64_u(cV)
	goto J
l:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cb
	Fn9162(m, b+528, b+160, 245536, 3438960)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto L
M:
	r = base.I32_trunc_sat_f64_u(cX)
	goto N
m:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	Fn9162(m, b+528, b+64, 244736, 3439104)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto P
x:
	t = base.I32_trunc_sat_f64_u(cZ)
	goto y
j:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cx
	Fn9162(m, b+528, b+288, 269936, 3439248)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+536))
	an = b + 528
	E = cy
	goto A
}
func Fn975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var P, a, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, d, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, o, p, h, f, aw, ax, ay, az, e, q, aA, g, aB int32
	var aC, aD, aE, aF int32
	var c, aG, aH, aI, aJ, aK, aL, r, aM, aN, aO, aP, s, aQ, aR, aS int64
	var aT, t, u, v, w, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, x, y, i, j, bc, bd, be, bf, bg int64
	var z, A, B, C, bh, bi, bj, bk, bl, bm, D, E, bn, bo, bp, bq int64
	var F, br, bs, bt, G, bu, k, l, H, bv, bw, bx, by, bz, I, bA int64
	var J, bB, bC, bD, bE, bF, bG, bH, bI, bJ, K, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, L, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, N, O, n, cf, cg, ch, ci, cj, ck, cl float64
	P = m.G0
	a = P - 3312
	m.G0 = a
	if 33030144 <= uint32(a+1264) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(Q-(a+1264)) < 131073 {
		goto c
	}
	Fn8678(m, a+1264)
	b = m.M
	R = m.ExcPending
	if R != 0 {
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
	aG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aH
	Fn10157(m, a+1248, a+848, 316048, 5333352)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aJ
	Fn10157(m, a+1232, a+832, 482320, 5333424)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aL
	Fn10157(m, a+880, a+816, 699680, 5333496)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if r == 0 {
		goto b
	}
	if r != 7 {
		goto e
	}
	ce = *(*float64)(unsafe.Add(b, uint32(a)+880))
	if base.I32_trunc_sat_f64_u(ce) == 0 {
		goto b
	}
e:
	aM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aN
	Fn10157(m, a+1216, a+800, 316048, 5333568)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aP
	Fn10157(m, a+1200, a+784, 631184, 5333640)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	if 1 < uint64(s+-1) {
		goto f
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto d
	}
b:
	cc = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cd
g:
	m.G0 = a + 3312
	return
a:
	return
d:
	aS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aT
	Fn10157(m, a+880, a+752, 316048, 5333712)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = t
	Fn10157(m, a+880, a+736, 641632, 5333784)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = v
	Fn10157(m, a+1152, a+720, 641656, 5333856)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aV
	Fn10157(m, a+1136, a+704, 316048, 5333928)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aX
	Fn10157(m, a+1120, a+688, 482320, 5334000)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aZ
	Fn10157(m, a+1104, a+672, 699680, 5334072)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a5
	Fn9870(m, a+1088, a+656, a+640, a+624)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a7
	Fn10157(m, a+1072, a+608, 368, 5334144)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bb
	Fn10157(m, a+880, a+592, 316048, 5334216)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = x
	Fn10157(m, a+880, a+576, 641632, 5334288)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = i
	Fn10157(m, a+880, a+560, 699704, 5334360)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = 37
	n = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = n
	aj = *(*int32)(unsafe.Add(b, _consts[2]))
	d = aj + l1
	be = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[19]))))
	cf = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bg
	Fn10157(m, a+880, a+544, 316048, 5334432)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = z
	Fn10157(m, a+880, a+528, 268120, 5334504)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = C
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = C
	Fn9876(m, a+880, a+512, a+496, a+480, a+464)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = D
	Fn10157(m, a+1056, a+448, 220952, 5334576)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bq
	Fn9881(m, a+880, a+432, a+416)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = n
	F = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[21]))))
	cg = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = F
	br = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = br
	Fn10157(m, a+1168, a+400, 180392, 5334648)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bt
	G = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[21]))))
	ch = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = G
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bu
	Fn10157(m, a+880, a+384, 183536, 5334720)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = l
	H = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[19]))))
	ci = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = H
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bx
	Fn9870(m, a+880, a+368, a+352, a+336)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bz
	cj = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = cj
	I = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = I
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bA
	Fn10157(m, a+1024, a+320, 179528, 5334792)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ck = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = ck
	J = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = J
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bB
	Fn10157(m, a+992, a+304, 183536, 5334864)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bH
	Fn9870(m, a+976, a+288, a+272, a+256)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 2
	o = int32(*(*uint8)(unsafe.Add(b, _consts[23])))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(o<<1)+uint32(_consts[24]))))
	h = o * 12
	f = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[25])))
	aw = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[26])))
	if uint32(aw) <= uint32(f) {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[25]))) = f + p
	ax = *(*int32)(unsafe.Add(b, _consts[27]))
	ay = 72
	*(*uint8)(unsafe.Add(b, uint32(ax+int32(uint32(f)>>4)))) = uint8(ay)
	e = f
i:
	q = 0
	aA = *(*int32)(unsafe.Add(b, _consts[2]))
	g = aA + e
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = av
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(b, uint32(g))) = q
	bI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bJ
	Fn10109(m, e, 0, a+240)
	b = m.M
	cl = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = cl
	K = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = K
	bK = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bK
	Fn10157(m, a+944, a+224, 188632, 5334936)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bM
	Fn10157(m, a+928, a+208, 699728, 5335008)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bS
	Fn9870(m, a+864, a+192, a+176, a+160)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bU
	Fn10112(m, e, 1, a+144)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_convert_i32_u(e)
	L = 72
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = L
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = b1
	Fn9876(m, a+896, a+128, a+112, a+96, a+80)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cb
	Fn9933(m, l0, a+64, a+48, a+32, a+16, a)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto g
f:
	if s == 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aR
	X = Fn10003(m, a+768)
	b = m.M
	if X == 0 {
		goto b
	}
	goto d
h:
	az = Fn10019(m, p, 72)
	b = m.M
	e = az
	goto i
}
func Fn2002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, O, f, k, P, Q, R, S, T int32
	var U, l, j, V, n, e, W, X, o, Y, Z, p, d, aa, ab, q int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var c, al, am, an, ao, ap, aq, ar, as, at, au, g, r, av, s, t int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, u, v, w, aH, aI int64
	var aJ, aK, x, aL, aM, aN, aO, aP, y, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, z, A, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be int64
	var h, bf, bg, B, i, C, D, E, F, bh, bi, bj, bk float64
	_ = O
	G = m.G0
	b = G - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+672)) < 131073 {
		goto b
	}
	Fn8678(m, b+672)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	c = 0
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
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	Fn10157(m, b+656, b+384, 433832, 5279784)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	Fn10157(m, b+640, b+368, 183536, 5279856)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	Fn10157(m, b+624, b+352, 593888, 5279928)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	Fn9900(m, b+480, b+336, b+320)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+480))
	g = *(*int64)(unsafe.Add(a, uint32(b)+488))
	O = base.B2i32(g == 0)
	if g == 0 {
		goto c
	}
	if g != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
e:
	m.G0 = b + 2720
	return
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l1)
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	k = f + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1120)))
	bf = *(*float64)(unsafe.Add(a, uint32(k)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	av = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	Fn10157(m, b+480, b+304, 487464, 5280000)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	Fn10157(m, b+592, b+288, 183536, 5280072)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	Fn10157(m, b+480, b+272, 368, 5280144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(bg) != 0 {
		goto g
	}
	B = float64(0)
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if S == 7 {
		goto i
	}
	i = float64(1)
j:
	C = float64(0)
	if base.F64_gt(i, C)|base.F64_lt(i, C) != 0 {
		F = i
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto l
	}
	D = float64(0)
m:
	if g == 0 {
		goto n
	}
	E = float64(1)
o:
	F = E
k:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = F
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	Fn1984(m, b+560, l1, b+256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if aC&4294967167 != 67 {
		goto p
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aE
q:
	u = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4694217835109416960
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4694217972548370432
	l = b + 480
	Fn10143(m, l, 3, b+432)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+480))
	j = Fn10106(m, 0, 2)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	Fn10157(m, l, b+224, 128032, 5280216)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	n = 3
	Fn9120(m, b+528, n)
	a = m.M
	bj = *(*float64)(unsafe.Add(a, uint32(b)+528))
	e = f + base.I32_trunc_sat_f64_u(bj)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aK)
	W = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(W)
	X = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if o != 0 {
		goto r
	}
	Y = Fn10115(m, 695128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(Y)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	Fn9394(m, b+480, b+208, 2456952, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
s:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	Fn10112(m, j, 0, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+j))) = 1
	p = 4
	Fn9120(m, b+512, p)
	a = m.M
	bk = *(*float64)(unsafe.Add(a, uint32(b)+512))
	d = f + base.I32_trunc_sat_f64_u(bk)
	aa = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aH)
	ab = 1864
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(ab)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694217422792556544
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	if q != 0 {
		goto t
	}
	ac = Fn10115(m, 695168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(ac)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	Fn9394(m, b+480, b+160, 2457024, b+144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
u:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	Fn9876(m, b+480, b+128, b+112, b+96, b+80)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	Fn10157(m, b+480, b+64, 183536, 5280288)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Fn5769(m, b+496, l1, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn10157(m, b+480, b+32, 128032, 5280360)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a8
	ai = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if ai == 0 {
		goto f
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn9166(m, b+480, b+16, 128032, b, 5280432, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto e
g:
	B = float64(1)
	goto h
i:
	i = B
	goto j
l:
	D = float64(1)
	goto m
n:
	E = D
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	Fn9072(m, b+480, b+240)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto u
}
func Fn2925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, b, aC, aD, aE, aF, aG, E, h, i, aH, j, w, aI, F, G int32
	var H, aJ, I, k, l, aK, n, x, aL, J, K, L, aM, aN, y, z int32
	var N, O, e, P, Q, R, S, aO, aP, aQ, T, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, U, V, a3, a4, a5, a6, a7, a8, o int32
	var p, W, a9, g, q, ba, d, X, bb, bc, bd, be, bf, bg, bh, bi int32
	var c, Y, bj, bk, Z, bl, bm, aa, ab, bn, bo, bp, bq, f, ac, r int64
	var br, s, bs, bt, bu, bv, bw, bx, by, bz, bA, t, bB, bC, bD, bE int64
	var bF, bG, bH, bI, ad, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, u, b1, b2, b3, b4, b5, b6, ae, b7 int64
	var b8, b9, A, ca, cb, cc, af, ag, ah, ai, aj, ak, al, am, cd, ce int64
	var an, cf, cg, ao, ch, ci, v, cj, ck, cl, cm, cn, co, cp, cq, ap int64
	var cr, cs, ct, cu, aq, ar, cv, cw, cx, cy, cz, cA, as, at, au, cB int64
	var cC, cD int64
	var av, cE, cF, cG, cH, cI, B, C, cJ, aw, ax, ay, D, cK, az, aA float64
	aB = m.G0
	b = aB - 3168
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+1120)) < 131073 {
		goto d
	}
	Fn8678(m, b+1120)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	c = 0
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
	aE = *(*int32)(unsafe.Add(a, _consts[30]))
	if aE != 0 {
		av = float64(87792)
		goto o
	}
	aF = Fn9354(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	av = base.F64_convert_i32_u(aF)
o:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto e
	}
	if Y != 7 {
		goto p
	}
	cE = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cE) == 0 {
		goto e
	}
p:
	E = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	cF = *(*float64)(unsafe.Add(a, uint32(l1)))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bj == 7 {
		goto q
	}
	i = E
r:
	if i == 0 {
		j = E
		goto s
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(h+i)+6)))
	j = aH
s:
	if j == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+j<<2&28)+uint32(_consts[31])))
	if int32(uint32(w)>>16) != j {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h+i)+12))
	F = h + aI
	G = w & 65535
	H = G << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bk
	cG = *(*float64)(unsafe.Add(a, uint32(F+H+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cG
t:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aa
	I = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	cH = *(*float64)(unsafe.Add(a, uint32(l1)))
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn == 7 {
		goto u
	}
	l = I
v:
	if l == 0 {
		n = I
		goto w
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(k+l)+6)))
	n = aK
w:
	if n == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(k+n<<2&28)+uint32(_consts[32])))
	if int32(uint32(x)>>16) != n {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k+l)+12))
	J = k + aL
	K = x & 65535
	L = K << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bo
	cI = *(*float64)(unsafe.Add(a, uint32(J+L+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cI
x:
	f = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	ac = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f
	if f != 0 {
		goto y
	}
z:
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	z = aN
A:
	N = Fn10106(m, 0, 2)
	a = m.M
	O = z + N
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = -536561674354688
	e = z
	r = 72
	C = base.F64_convert_i32_u(N)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = r
	br = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = br
	P = 0
	Q = Fn10106(m, P, 2)
	a = m.M
	R = e + Q
	*(*int32)(unsafe.Add(a, uint32(R))) = P
	s = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = s
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bs
	if s == 0 {
		goto i
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	S = base.I32_trunc_sat_f64_u(cJ)
	if s != 7 {
		goto B
	}
	if S == 0 {
		goto i
	}
B:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = Fn10113(m, aP+6155, aO)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(aQ)
	T = base.I32_wrap_i64(s)
	if T == 81 {
		goto C
	}
	if T != 72 {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+S)+12))
	if aR == 0 {
		goto E
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bu
	Fn10157(m, b+992, b+544, 97256, 5559648)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bA
	Fn9870(m, b+1008, b+528, b+512, b+496)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
F:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bG
j:
	ay = base.F64_convert_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ay
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b9
	Fn9212(m, b+960, b+368, b+352)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = av
	U = 0
	V = Fn10106(m, U, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+V))) = U
	D = base.F64_convert_i32_u(V)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	ca = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cc
	Fn9212(m, b+960, b+336, b+320)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if a4 == 0 {
		goto G
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ag
	ah = 4681420344395825152
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	Fn9303(m, b+960, b+304, b+288, -2121884290)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ak
	al = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ce
	Fn9870(m, b+1072, b+272, b+256, b+240)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
H:
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	o = Fn10049(m, a8, 72)
	a = m.M
	p = e + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	W = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ci
	Fn10109(m, o, W, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(o)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	cj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ck
	Fn9301(m, b+960, b+176, b+160)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cm
	g = b + 784
	q = b + 144
	ba = m.G0
	d = ba - 48
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if X == 6 {
		goto I
	}
	if X != 33 {
		goto J
	}
	cn = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = co
	Fn8721(m, d+32, d+16)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = cq
	Fn8779(m, g, d)
	a = m.M
k:
	m.G0 = d + 48
	ap = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(ap+-1) {
		goto K
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto b
	}
l:
	Fn10017(m, 42, 243456)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
y:
	B = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	if f != 7 {
		e = y
		r = f
		C = B
		goto h
	}
	if base.I32_trunc_sat_f64_u(B) != 0 {
		e = y
		r = f
		C = B
		goto h
	}
	z = y
	goto A
f:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bm
	Fn9162(m, b+960, b+720, 459608, 5559504)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto t
e:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Z
	goto z
q:
	i = base.I32_trunc_sat_f64_u(cF)
	goto r
u:
	l = base.I32_trunc_sat_f64_u(cH)
	goto v
g:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bq
	Fn9162(m, b+960, b+704, 439728, 5559576)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto x
m:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b6
	goto j
c:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = u
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	Fn9106(m, b+1008, b+592, b+576, b+560)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto m
i:
	Fn10017(m, 42, 97192)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bU
	Fn10157(m, b+976, b+432, 97256, 6299952)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b0
	Fn9870(m, b+1024, b+416, b+400, b+384)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
C:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bI
	Fn8778(m, b+928, b+688)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(ad+-1) {
		goto L
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+928))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto n
	}
	goto c
E:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = t
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	Fn8733(m, b+1008, b+480, b+464, b+448)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto F
n:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bM
	Fn10157(m, b+992, b+656, 97256, 5559720)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bS
	Fn9870(m, b+1008, b+640, b+624, b+608)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto m
L:
	if ad == 0 {
		goto c
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bK
	aV = Fn10003(m, b+672)
	a = m.M
	if aV == 0 {
		goto c
	}
	goto n
G:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cg
	ao = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	Fn9192(m, b+1072, b+224, b+208)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto H
I:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	cK = *(*float64)(unsafe.Add(a, uint32(q)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+base.I32_trunc_sat_f64_u(cK))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(bd)>>4) & 1)
	goto k
J:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto k
b:
	Fn9120(m, b+960, 4)
	a = m.M
	ct = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cu
	aq = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	Fn9303(m, b+768, b+112, b+96, 132808088)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	Fn9306(m, b+960, b+80, b+64)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = D
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	cD = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	Fn9894(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.G0 = b + 3168
	return
K:
	if ap == 0 {
		goto l
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cs
	be = Fn10003(m, b+128)
	a = m.M
	if be == 0 {
		goto l
	}
	goto b
	goto b
}
func Fn2943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aQ, b, aR, aS, F, c, f, aT, g, w, aU, G, H, I, aV, aW int32
	var aX, J, h, aY, i, x, aZ, K, L, N, a0, a1, O, j, a2, k int32
	var y, a3, P, Q, R, a4, a5, S, l, a6, n, z, a7, T, U, V int32
	var a8, a9, ba, W, o, bb, p, A, bc, X, Y, Z, bd, be, bf, B int32
	var q, bg, aa, r, bh, s, C, bi, ab, ac, ad, bj, bk, bl, ae, t int32
	var bm, u, D, bn, af, ag, ah, bo, bp, bq int32
	var d, br, bs, bt, bu, bv, bw, ai, aj, ak, al, bx, by, am, bz, bA int64
	var bB, bC, bD, bE, an, ao, bF, bG, bH, bI, bJ, bK, ap, aq, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, ar, as, at, au, bT, bU, bV, bW, av, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, aw, b6, b7, ax, b8, b9, ca, cb int64
	var cc, cd, ay, ce, cf, cg, ch, az, aA, ci, cj, ck, cl, cm, cn, aB int64
	var co, cp, cq, cr, cs, ct, aC, aD, aE, aF, cu, cv, cw, cx, aG, cy int64
	var cz int64
	var cA, cB, E, aH, aI, cC, cD, cE, cF, cG, cH, aJ, aK, cI, cJ, cK float64
	var v, aL, cL, cM, aM, aN, cN, cO, aO, aP, e float64
	_ = bg
	aQ = m.G0
	b = aQ - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+816)) < 131073 {
		goto g
	}
	Fn8678(m, b+816)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
g:
	d = 0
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
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bs
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	cA = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bt == 7 {
		goto q
	}
	f = F
r:
	if f == 0 {
		g = F
		goto s
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aT
s:
	if g == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[34])))
	if int32(uint32(w)>>16) != g {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	G = c + aU
	H = w & 65535
	I = H << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bu
	cB = *(*float64)(unsafe.Add(a, uint32(G+I+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cB
t:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ak
	al = 4637300241308057600
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	Fn9870(m, b+688, b+544, b+528, b+512)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(am+-1) {
		goto u
	}
	E = float64(0)
	aH = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(aH, E)|base.F64_lt(aH, E) == 1 {
		goto i
	}
	e = E
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2864
	return
a:
	return
q:
	f = base.I32_trunc_sat_f64_u(cA)
	goto r
h:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bw
	Fn9162(m, b+704, b+560, 267832, 3380064)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto t
i:
	J = 0
	cC = *(*float64)(unsafe.Add(a, uint32(l1)))
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bB == 7 {
		goto v
	}
	h = J
w:
	if h == 0 {
		i = J
		goto x
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aY
x:
	if i == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[35])))
	if int32(uint32(x)>>16) != i {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	K = c + aZ
	L = x & 65535
	N = L << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bC
	cD = *(*float64)(unsafe.Add(a, uint32(K+N+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cD
y:
	an = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = an
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	Fn9881(m, b+768, b+464, b+448)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	O = 0
	cE = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bH == 7 {
		goto z
	}
	j = O
A:
	if j == 0 {
		k = O
		goto B
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a2
B:
	if k == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[36])))
	if int32(uint32(y)>>16) != k {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	P = c + a3
	Q = y & 65535
	R = Q << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bI
	cF = *(*float64)(unsafe.Add(a, uint32(P+R+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cF
C:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ap
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bL
	Fn9870(m, b+752, b+416, b+400, b+384)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	S = 0
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bP == 7 {
		goto D
	}
	l = S
E:
	if l == 0 {
		n = S
		goto F
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a6
F:
	if n == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[37])))
	if int32(uint32(z)>>16) != n {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	T = c + a7
	U = z & 65535
	V = U << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bQ
	cH = *(*float64)(unsafe.Add(a, uint32(T+V+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cH
G:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	au = 4687777995505532928
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bT
	Fn9876(m, b+656, b+352, b+336, b+320, b+304)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(av+-1) {
		goto H
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto m
	}
b:
	aa = 0
	cL = *(*float64)(unsafe.Add(a, uint32(l1)))
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ce == 7 {
		goto I
	}
	r = aa
J:
	if r == 0 {
		s = aa
		goto K
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bh
K:
	if s == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[38])))
	if int32(uint32(C)>>16) != s {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ab = c + bi
	ac = C & 65535
	ad = ac << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cf
	cM = *(*float64)(unsafe.Add(a, uint32(ab+ad+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cM
L:
	az = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	cm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cn
	Fn9876(m, b+608, b+160, b+144, b+128, b+112)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(aB+-1) {
		goto M
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) != 1 {
		goto e
	}
f:
	e = float64(1)
	goto c
u:
	aI = float64(0)
	if am == 0 {
		e = aI
		goto c
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bA
	aX = Fn10003(m, b+496)
	a = m.M
	if aX == 0 {
		e = aI
		goto c
	}
	goto i
v:
	h = base.I32_trunc_sat_f64_u(cC)
	goto w
j:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
	Fn9162(m, b+704, b+480, 264848, 3380136)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto y
z:
	j = base.I32_trunc_sat_f64_u(cE)
	goto A
k:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bK
	Fn9162(m, b+704, b+432, 264936, 3380208)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto C
D:
	l = base.I32_trunc_sat_f64_u(cG)
	goto E
l:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bS
	Fn9162(m, b+704, b+368, 267848, 3380280)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto G
d:
	e = float64(0)
	goto c
m:
	W = 0
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bZ == 7 {
		goto N
	}
	o = W
O:
	if o == 0 {
		p = W
		goto P
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bb
P:
	if p == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[39])))
	if int32(uint32(A)>>16) != p {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	X = c + bc
	Y = A & 65535
	Z = Y << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b0
	cJ = *(*float64)(unsafe.Add(a, uint32(X+Z+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cJ
Q:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if b5 != 1 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	cK = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_add(cK, float64(2))
S:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ca
	Fn9870(m, b+704, b+224, b+208, b+192)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if ay != 1 {
		goto T
	}
	if base.F64_eq(v, float64(61)) != 0 {
		goto b
	}
	if base.F64_eq(v, float64(58)) != 0 {
		goto b
	}
	if base.F64_eq(v, float64(59)) != 0 {
		goto b
	}
	goto d
H:
	if av == 0 {
		goto b
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	ba = Fn10003(m, b+288)
	a = m.M
	if ba == 0 {
		goto b
	}
	goto m
N:
	o = base.I32_trunc_sat_f64_u(cI)
	goto O
o:
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b2
	Fn9162(m, b+704, b+272, 264816, 3380352)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto Q
R:
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aw
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b7
	ax = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	Fn9558(m, b+720, b+256, b+240)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto S
T:
	B = base.I32_trunc_sat_f64_u(v)
	q = base.I32_wrap_i64(ay)
	bg = base.B2i32(q != 1)
	if q != 1 {
		goto U
	}
	if B == 61 {
		goto b
	}
U:
	if q != 1 {
		goto V
	}
	if B == 58 {
		goto b
	}
V:
	aL = float64(0)
	if q != 1 {
		e = aL
		goto c
	}
	if B != 59 {
		e = aL
		goto c
	}
	goto b
I:
	r = base.I32_trunc_sat_f64_u(cL)
	goto J
n:
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ch
	Fn9162(m, b+704, b+176, 293528, 3380424)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto L
e:
	ae = 0
	cN = *(*float64)(unsafe.Add(a, uint32(l1)))
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cq == 7 {
		goto W
	}
	t = ae
X:
	if t == 0 {
		u = ae
		goto Y
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bm
Y:
	if u == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[40])))
	if int32(uint32(D)>>16) != u {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	af = c + bn
	ag = D & 65535
	ah = ag << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cr
	cO = *(*float64)(unsafe.Add(a, uint32(af+ah+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cO
Z:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	aF = 4683253230279327744
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	Fn9876(m, b+592, b+64, b+48, b+32, b+16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(aG+-1) {
		goto aa
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto f
	}
	goto d
M:
	if aB == 0 {
		goto e
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	bl = Fn10003(m, b+96)
	a = m.M
	if bl != 0 {
		goto f
	}
	goto e
W:
	t = base.I32_trunc_sat_f64_u(cN)
	goto X
p:
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ct
	Fn9162(m, b+704, b+80, 267848, 3380496)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto Z
aa:
	if aG == 0 {
		goto d
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = cz
	bq = Fn10003(m, b)
	a = m.M
	if bq != 0 {
		goto f
	}
	goto d
	goto d
}
func Fn3283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, w, aN, aO, k int64
	var x, K, L, n, aP, N, aQ, aR, aS, aT, aU, O, aV, aW, aX, aY int64
	var aZ, a0, a1, P, d, Q, R, a2, a3, a4, a5, o, a6, a7, a8, a9 int64
	var p, S, ba, bb, bc, bd, be, bf, bg, T, bh, U, q, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, V, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var W, e, X, Y, bA, bB, bC, bD, bE, bF, bG, bH, Z, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var aa int64
	var b1, b, ab, y, z, b2, ac, b3, ad, b4, r, b5, b6, A, b7, ae int32
	var b8, b9, s, ca, cb, cc, af, B, ag, cd, ah, ai, aj, ce, C, cf int32
	var cg, D, f, ch, E, F, ci, cj, ck, ak, al, am, cl, cm, t, cn int32
	var co, cp, cq, cr, an, G, ao, cs, ap, aq, ar, ct, H, cu, cv, I int32
	var u, cw, v, J, cx, cy, cz, as, at, cA, cB, au, g, av, cC, cD int32
	var h, i, l, cE, aw, cF, ax, ay, cG, cH int32
	var cI, cJ, cK, cL, az, aA, cM, cN, cO, cP, cQ, aB, aC, cR, cS, cT float64
	_ = b6
	c = 0
	b1 = m.G0
	b = b1 - 752
	m.G0 = b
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
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ab != 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= z {
		goto o
	}
	w = -2251799813685248
p:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	A = z
g:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aO
	if A < 2 {
		x = -2251799813685248
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	k = *(*int64)(unsafe.Add(a, uint32(l1+b7)+176))
	if 18444492273895866367 < uint64(k) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = L
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
	s = b9 + y
	cI = *(*float64)(unsafe.Add(a, uint32(s)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cI
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(s)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aP
	cJ = *(*float64)(unsafe.Add(a, uint32(s)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cJ
	N = int64(*(*uint8)(unsafe.Add(a, uint32(s)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	aR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	Fn9876(m, b+576, b+432, b+416, b+400, b+384)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	Fn9115(m, b+656, b+368)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = O
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cc != 1 {
		D = b8
		f = y
		goto r
	}
	af = y
s:
	B = l1 + 64
t:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ag
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if cd == ag {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if aV == 38 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 1
w:
	C = B
x:
	aW = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aX
	cf = *(*int32)(unsafe.Add(a, _consts[41]))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cg == 1 {
		goto t
	}
	D = cf
	f = af
r:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	Fn9150(m, b+624, b+352, b+336, D)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	cL = *(*float64)(unsafe.Add(a, uint32(b)+656))
	F = E + base.I32_trunc_sat_f64_u(cL)
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(ci) < 3 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if 2 < uint32(cj) {
		goto z
	}
y:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = P
c:
	R = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(R+-1) {
		goto A
	}
	al = 1
	az = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == al {
		goto j
	}
	h = f
	i = al
b:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = bO
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = i
	bP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = bU
	*(*int32)(unsafe.Add(a, uint32(l1)+248)) = h
	bV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l1)+232)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = bY
	l = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if l == 0 {
		goto e
	}
	cE = 0
	aw = *(*int32)(unsafe.Add(a, _consts[42]))
	if aw == cE {
		goto e
	}
	if uint32(l) < uint32(aw) {
		goto B
	}
	cF = *(*int32)(unsafe.Add(a, _consts[43]))
	ax = int32(uint32(l) >> 5)
	ay = cF + ax&134217472 + ax&224
	bZ = *(*int64)(unsafe.Add(a, uint32(ay)))
	b0 = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	if bZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(b0^-1) == 0 {
		goto e
	}
B:
	cG = *(*int32)(unsafe.Add(a, _consts[44]))
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(l)>>9)))) = uint8(cH)
e:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
f:
	m.G0 = b + 752
	return
k:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	Fn9150(m, b+592, b+80, b+64, I)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bz
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	J = v + base.I32_trunc_sat_f64_u(cQ)
	cx = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(cx) < 3 {
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if 2 < uint32(cy) {
		goto D
	}
C:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
d:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(Y+-1) {
		goto E
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto l
	}
	h = u
	i = 2
	goto b
m:
	G = l1 + 64
F:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ao
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if cs == ao {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	br = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if br == 38 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 1
I:
	H = G
J:
	bs = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bt
	cu = *(*int32)(unsafe.Add(a, _consts[41]))
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cv == 2 {
		goto F
	}
	I = cu
	u = an
	goto k
n:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aM
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	switch ab + -1 {
	case 0:
		af = ad
		goto s
	case 1:
		an = ad
		goto m
	default:
	}
	b4 = m.G0
	r = b4 - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(r))) = 33554836
	b5 = *(*int32)(unsafe.Add(a, _consts[45]))
	b6 = Fn9991(m, b5, 33554854, r)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	j = *(*int64)(unsafe.Add(a, uint32(l1+b2)+168))
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
		A = z
		goto g
	}
	if j&4398046511104 == 0 {
		w = j
		goto p
	}
	ac = b + 720
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	A = b3
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto i
q:
	if k&4398046511104 == 0 {
		x = k
		goto h
	}
	ae = b + 592
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	goto i
a:
	return
u:
	ce = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = ce
	goto w
v:
	cK = *(*float64)(unsafe.Add(a, uint32(B)))
	ah = base.I32_trunc_sat_f64_u(cK)
	if ah != 0 {
		goto K
	}
	ai = 2
L:
	*(*int32)(unsafe.Add(a, _consts[41])) = ai
	if ah != 0 {
		goto M
	}
	aj = l1 + 48
N:
	C = aj
	goto x
K:
	ai = 1
	goto L
M:
	aj = B
	goto N
z:
	ck = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d = *(*int64)(unsafe.Add(a, uint32(E+ck)+16))
	if d == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		ak = b + 544
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
j:
	if D != 2 {
		goto O
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto f
A:
	am = 1
	if R == 0 {
		h = f
		i = am
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	cl = Fn10003(m, b+320)
	a = m.M
	if cl == 0 {
		h = f
		i = am
		goto b
	}
	goto j
O:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = o
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	Fn9870(m, b+704, b+304, b+288, b+272)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	t = E + f
	cM = *(*float64)(unsafe.Add(a, uint32(t)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cM
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = p
	S = int64(*(*uint8)(unsafe.Add(a, uint32(t)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	ba = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	Fn9933(m, b+592, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(t)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cN
	T = int64(*(*uint8)(unsafe.Add(a, uint32(t)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	Fn10157(m, b+592, b+176, 513744, 4431624)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cO
	U = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = U
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	bi = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	Fn9876(m, b+496, b+160, b+144, b+128, b+112)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	Fn9115(m, b+592, b+96)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bq
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = V
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cr != 2 {
		I = 0
		u = f
		goto k
	}
	an = f
	goto m
G:
	ct = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = ct
	goto I
H:
	cP = *(*float64)(unsafe.Add(a, uint32(G)))
	ap = base.I32_trunc_sat_f64_u(cP)
	if ap != 0 {
		goto P
	}
	aq = 2
Q:
	*(*int32)(unsafe.Add(a, _consts[41])) = aq
	if ap != 0 {
		goto R
	}
	ar = l1 + 48
S:
	H = ar
	goto J
P:
	aq = 1
	goto Q
R:
	ar = G
	goto S
D:
	cz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e = *(*int64)(unsafe.Add(a, uint32(v+cz)+16))
	if e == 0 {
		X = 0
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		as = b + 464
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
l:
	if I != 2 {
		goto T
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	goto f
E:
	at = 2
	if Y == 0 {
		h = u
		i = at
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	cA = Fn10003(m, b+48)
	a = m.M
	if cA == 0 {
		h = u
		i = at
		goto b
	}
	goto l
T:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	cR = *(*float64)(unsafe.Add(a, uint32(b)+624))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	Fn10157(m, b+592, b+32, 485000, 4431696)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+592))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	au = 2
	Fn9120(m, b+608, au)
	a = m.M
	cT = *(*float64)(unsafe.Add(a, uint32(b)+608))
	g = v + base.I32_trunc_sat_f64_u(cT)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bH)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cS
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cR
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(au)
	av = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	if av != 0 {
		goto U
	}
	cC = Fn10115(m, 518208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(cC)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	bI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	Fn9394(m, b+592, b+16, 2314824, b)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
V:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto f
U:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(av)
	goto V
}
func Fn3330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var av, b, aw, ax, x, c, f, ay, g, p, az, y, z, A, aA, aB int32
	var aC, B, aD, aE, aF, aG, aH, aI, aJ, C, h, aK, i, q, aL, D int32
	var E, F, aM, aN, aO, aP, aQ, aR, G, aS, aT, H, aU, aV, aW, I int32
	var j, aX, k, r, aY, J, K, L, aZ, a0, N, l, a1, n, s, a2 int32
	var O, P, Q, a3, a4, a5, a6 int32
	var d, a7, a8, a9, ba, bb, bc, t, u, R, S, bd, be, bf, bg, v int64
	var T, bh, bi, bj, bk, w, bl, bm, bn, bo, bp, U, bq, br, bs, V int64
	var bt, bu, W, bv, bw, bx, by, bz, bA, bB, X, Y, bC, bD, e, Z int64
	var aa, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, ab, ac, ad, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, ae, af, o, bY, bZ, b0, ag, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, ah, ai, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, aj, ak, cj, ck, al, am, cl, cm, cn, co, cp, cq, an int64
	var cr, cs, ct, ao, ap, cu, aq, ar, as, cv, cw, cx, cy, at, au, cz float64
	var cA, cB, cC float64
	av = m.G0
	b = av - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aw-(b+784)) < 131073 {
		goto e
	}
	Fn8678(m, b+784)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a8
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 7 {
		goto l
	}
	f = x
m:
	if f == 0 {
		g = x
		goto n
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ay
n:
	if g == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[47])))
	if int32(uint32(p)>>16) != g {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	y = c + az
	z = p & 65535
	A = z << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ba
	cs = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cs
o:
	t = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = t
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = R
	Fn9870(m, b+640, b+544, b+528, b+512)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bg
	Fn10157(m, b+768, b+496, 132024, 3970536)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if v == 0 {
		goto p
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+768))
	B = base.I32_trunc_sat_f64_u(ct)
	if v != 7 {
		goto g
	}
	if B != 0 {
		goto g
	}
p:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = T
q:
	w = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	bl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bl
	if 1 < uint64(w+-1) {
		goto r
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto h
	}
b:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ce
	N = 0
	cB = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto s
	}
	l = N
t:
	if l == 0 {
		n = N
		goto u
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a1
u:
	if n == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[48])))
	if int32(uint32(s)>>16) != n {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	O = c + a2
	P = s & 65535
	Q = P << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cg
	cC = *(*float64)(unsafe.Add(a, uint32(O+Q+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cC
v:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aj
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	Fn10157(m, b+640, b+48, 127048, 3971112)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = am
	cl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cn
	Fn9870(m, b+640, b+32, b+16, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a6 == 0 {
		goto w
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
x:
	m.G0 = b + 2832
	return
a:
	return
l:
	f = base.I32_trunc_sat_f64_u(cr)
	goto m
f:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	Fn9162(m, b+640, b+560, 445000, 3970464)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto o
g:
	if base.I32_wrap_i64(v) != 72 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	aD = *(*int32)(unsafe.Add(a, uint32(c+B)))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aD)
z:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bk
	goto q
y:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bi
	Fn9872(m, b+736, b+480)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto z
h:
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	Fn10157(m, b+640, b+448, 127048, 3970608)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = U
	bq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bq
	if base.I32_wrap_i64(U) != 72 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	cu = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aH = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cu))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aH)
B:
	V = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(V+-1) {
		goto C
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto d
	}
D:
	as = float64(2)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = as
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bx
	C = 0
	cv = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if by == 7 {
		goto F
	}
	h = C
G:
	if h == 0 {
		i = C
		goto H
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aK
H:
	if i == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[49])))
	if int32(uint32(q)>>16) != i {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	D = c + aL
	E = q & 65535
	F = E << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	cw = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cw
I:
	X = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = X
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	Fn10157(m, b+688, b+384, 132024, 3970752)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	Z = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aa
	bE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	bI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	Fn9924(m, b+640, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bL
	Fn10157(m, b+640, b+272, 132024, 3970824)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bN
	ab = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if base.I32_wrap_i64(ab) != 4 {
		goto J
	}
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	Fn9070(m, b+640, 1, b+240, b+224)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bR
K:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bX
	Fn9878(m, b+640, b+208, b+192)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	Fn10157(m, b+640, b+176, 127232, 3970896)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o
	bY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bY
	if o == 0 {
		goto c
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+688))
	H = base.I32_trunc_sat_f64_u(cy)
	if o != 7 {
		goto L
	}
	if H == 0 {
		goto c
	}
L:
	if base.I32_wrap_i64(o) != 72 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	aU = *(*int32)(unsafe.Add(a, uint32(c+H)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(aU)
N:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(ag+-1) {
		goto O
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+672))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		goto c
	}
	goto b
r:
	if w == 0 {
		goto b
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bn
	aF = Fn10003(m, b+464)
	a = m.M
	if aF == 0 {
		goto b
	}
	goto h
A:
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bs
	Fn9872(m, b+752, b+432)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto B
d:
	as = float64(1)
	goto E
C:
	if V == 0 {
		goto d
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	aJ = Fn10003(m, b+416)
	a = m.M
	if aJ != 0 {
		goto D
	}
	goto d
F:
	h = base.I32_trunc_sat_f64_u(cv)
	goto G
j:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bB
	Fn9162(m, b+640, b+400, 444672, 3970680)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto I
J:
	if ab == 1 {
		G = b + 720
		goto P
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bT
	Fn9067(m, b+640, b+256)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	G = b + 640
P:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	cx = *(*float64)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_add(cx, float64(-1))
	goto K
c:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b4
	I = 0
	cz = *(*float64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 7 {
		goto Q
	}
	j = I
R:
	if j == 0 {
		k = I
		goto S
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aX
S:
	if k == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[50])))
	if int32(uint32(r)>>16) != k {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	J = c + aY
	K = r & 65535
	L = K << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b6
	cA = *(*float64)(unsafe.Add(a, uint32(J+L+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cA
T:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b9
	Fn9870(m, b+640, b+112, b+96, b+80)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
M:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	Fn9872(m, b+672, b+160)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto N
O:
	if ag == 0 {
		goto c
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	aW = Fn10003(m, b+144)
	a = m.M
	if aW != 0 {
		goto b
	}
	goto c
Q:
	j = base.I32_trunc_sat_f64_u(cz)
	goto R
k:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	Fn9162(m, b+640, b+128, 444216, 3970968)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto T
s:
	l = base.I32_trunc_sat_f64_u(cB)
	goto t
i:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	Fn9162(m, b+640, b+64, 444672, 3971040)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto v
w:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto x
}
func Fn3744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var as, b, at, au, av, d, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var z, aG, q, aH, aI, aJ, aK, aL, aM, r, aN, aO int32
	var c, aP, aQ, aR, s, aS, aT, aU, aV, l, aW, aX, aY, A, aZ, a0 int64
	var a1, a2, a3, B, C, D, a4, a5, a6, a7, E, a8, f, a9, ba, F int64
	var bb, bc, bd, be, bf, n, G, bg, bh, bi, bj, bk, bl, bm, bn, H int64
	var bo, bp, I, bq, br, J, bs, bt, K, L, bu, N, o, bv, bw, bx int64
	var p, O, P, Q, R, by, t, S, T, U, V, bz, u, W, X, Y int64
	var Z, bA, v, aa, ab, ac, bB, w, ad, ae, af, ag, bC, x, ah, ai int64
	var aj, ak, bD, y, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var al, bQ, bR, am, bS, bT, an, bU, bV, ao int64
	var bW, ap, aq, bX, bY, e, bZ, b0, ar, b1, b2, b3, b4, g, h, i float64
	var j, k, b5, b6, b7 float64
	as = m.G0
	b = as - 3040
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+992)) < 131073 {
		goto k
	}
	Fn8678(m, b+992)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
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
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	d = av + l1
	bW = *(*float64)(unsafe.Add(a, uint32(d)+24))
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bW
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aR
	Fn10157(m, b+944, b+528, 588144, 4521696)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	aS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	if 1 < uint64(s+-1) {
		goto x
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		goto b
	}
l:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aV
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
	aW = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	Fn9870(m, b+976, b+496, b+480, b+464)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if A == 1 {
		B = A
		goto y
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a0
	Fn9067(m, b+752, b+448)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l5))) = a2
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	B = a3
y:
	if base.I32_wrap_i64(B) != 4 {
		goto z
	}
	C = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	Fn9085(m, b+736, b+432)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a7
	Fn9070(m, b+752, 0, b+416, b+400)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l5))) = a8
	bX = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = bX
	f = E
A:
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	Fn10157(m, b+752, b+384, 585704, 4521768)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	bb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bb
	if f != 1 {
		goto m
	}
	if F != 1 {
		goto m
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_gt(e, bZ) != 0 {
		goto n
	}
B:
	ar = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ar
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = base.I64_extend_i32_u(z) & 255
	bj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if bj != 1 {
		goto o
	}
	if z&255 != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_add(ar, b1)
c:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = br
C:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	bs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bt
	K = 4687689759697403904
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	Fn9233(m, b+880, b+272, b+256)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = b3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	bu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	Fn10157(m, b+848, b+240, 585336, 4521840)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = b4
	N = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	bv = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	Fn9870(m, b+752, b+224, b+208, b+192)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	g = *(*float64)(unsafe.Add(a, uint32(b)+752))
	O = *(*int64)(unsafe.Add(a, uint32(b)+760))
	P = O + -1
	if 3 < uint64(P) {
		goto d
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	Q = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(Q) {
		goto E
	}
	R = Q
F:
	t = R
p:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = t
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	T = S + -1
	if 3 < uint64(T) {
		goto e
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto G
	}
	U = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(U) {
		goto H
	}
	V = U
I:
	u = V
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	X = W + -1
	if 3 < uint64(X) {
		goto f
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto J
	}
	Y = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Y) {
		goto K
	}
	Z = Y
L:
	v = Z
r:
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v
	aa = f + -1
	if 3 < uint64(aa) {
		goto g
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto M
	}
	ab = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ab) {
		goto N
	}
	ac = ab
O:
	w = ac
s:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	j = *(*float64)(unsafe.Add(a, uint32(l6)))
	ad = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ae = ad + -1
	if 3 < uint64(ae) {
		goto h
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto P
	}
	af = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(af) {
		goto Q
	}
	ag = af
R:
	x = ag
t:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = x
	k = *(*float64)(unsafe.Add(a, uint32(l7)))
	ah = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto i
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto S
	}
	aj = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(aj) {
		goto T
	}
	ak = aj
U:
	y = ak
u:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	bE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	Fn9895(m, b+816, b+176, b+160, b+144, 6, b+576)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if bK != 1 {
		goto v
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if bL != 1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_add(b5, b6)
j:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bT
w:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = an
	bU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	ao = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	Fn9233(m, l0, b+64, b+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
V:
	m.G0 = b + 3040
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693299468022317056
	goto l
x:
	if s == 0 {
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	ax = Fn10003(m, b+512)
	a = m.M
	if ax != 0 {
		goto l
	}
	goto b
z:
	bY = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_add(bY, float64(1))
	f = 1
	goto A
n:
	b0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = b0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	bg = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto V
m:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	aD = Fn10149(m, b+368, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 1 {
		goto B
	}
	goto n
o:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	Fn9558(m, b+912, b+336, b+320)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if q < 6 {
		goto c
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(b2) == 0) != 0 {
		goto c
	}
	if q|128 == 195 {
		goto c
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	bo = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	I = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	Fn9293(m, b+896, b+304, b+288)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto C
d:
	t = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto p
D:
	if base.F64_ge(g, float64(0)) == 0 {
		goto W
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
W:
	by = Fn9997(m, g)
	a = m.M
	t = by
	goto p
E:
	R = 9221120237041090560
	goto F
e:
	u = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
G:
	if base.F64_ge(h, float64(0)) == 0 {
		goto X
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
X:
	bz = Fn9997(m, h)
	a = m.M
	u = bz
	goto q
H:
	V = 9221120237041090560
	goto I
f:
	v = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto r
J:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
Y:
	bA = Fn9997(m, i)
	a = m.M
	v = bA
	goto r
K:
	Z = 9221120237041090560
	goto L
g:
	w = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto s
M:
	if base.F64_ge(e, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto g
	}
Z:
	bB = Fn9997(m, e)
	a = m.M
	w = bB
	goto s
N:
	ac = 9221120237041090560
	goto O
h:
	x = ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto t
P:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto h
	}
aa:
	bC = Fn9997(m, j)
	a = m.M
	x = bC
	goto t
Q:
	ag = 9221120237041090560
	goto R
i:
	y = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto u
S:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto i
	}
ab:
	bD = Fn9997(m, k)
	a = m.M
	y = bD
	goto u
T:
	ak = 9221120237041090560
	goto U
v:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	Fn9558(m, b+800, b+128, b+112)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if r < 6 {
		goto j
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(b7) == 0) != 0 {
		goto j
	}
	if r|128 == 195 {
		goto j
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = al
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	am = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	Fn9293(m, b+784, b+96, b+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn4420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ay, b, az, aA, aB, aC, aD, aE, F, c, d, aF, l, u, aG, G int32
	var H, I, J, aH, aI, aJ, n, v, aK, K, L, N, O, aL, aM, aN int32
	var aO, o, w, aP, P, Q, R, S, aQ, aR, aS, aT, p, x, aU, T int32
	var U, V, W, aV, X, aW, aX, i, q, aY, f, Y, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, r, y, a7, Z, aa, ab, ac, a8, a9, ba, bb int32
	var e, ad, bc, bd, be, bf, z, bg, bh, bi, bj, g, bk, bl, ae, bm int64
	var bn, bo, bp, bq, br, bs, bt, A, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, s, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, af, bU, bV, bW, bX, bY, bZ, b0, t, b1, b2, b3, b4 int64
	var b5, b6, b7, ag, b8, b9, ca, cb, ah, cc, cd, ce, cf, ai, cg, ch int64
	var ci, cj, ck, cl, cm, cn, aj, ak, al, co, B, am, an, ao, cp, C int64
	var ap, aq, cq, cr, ar, cs, ct, cu, cv, cw, cx int64
	var as, at, cy, au, av, h, cz, cA, cB, cC, cD, D, cE, cF, cG, E float64
	var cH, j, k, cI, aw, ax, cJ float64
	ay = m.G0
	b = ay - 2720
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+624)) < 131073 {
		goto f
	}
	Fn8678(m, b+624)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ad+-1) {
		goto z
	}
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 264056)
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
g:
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	Fn10157(m, b+2704, b+464, 262312, 3005376)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cy
	if 1 < uint64(z+-1) {
		goto A
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+592))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto b
	}
i:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	Fn10157(m, b+592, b+432, 97528, 3005448)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if base.I32_wrap_i64(g) == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = h
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == 7 {
		goto C
	}
	d = F
D:
	if d == 0 {
		l = F
		goto E
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	l = aF
E:
	if l == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[51])))
	if int32(uint32(u)>>16) != l {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+600))
	aG = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	G = c + aG
	H = u & 65535
	I = 3
	J = H << (uint(I) % 32)
	cz = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(G+J+u&65528)+8)) = cz
	*(*uint8)(unsafe.Add(a, uint32(G+H+J&524224))) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < uint32(I) {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bt
	Fn10157(m, b+2704, b+384, 3152, 3005592)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = h
	if d != 0 {
		goto F
	}
	n = 0
G:
	if n == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[52])))
	if int32(uint32(v)>>16) != n {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	K = c + aK
	L = v & 65535
	N = 3
	O = L << (uint(N) % 32)
	cA = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(K+O+v&65528)+8)) = cA
	*(*uint8)(unsafe.Add(a, uint32(K+L+O&524224))) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < uint32(N) {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bE
	Fn10157(m, b+576, b+336, 128016, 3005736)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if bF != 1 {
		goto n
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if bG != 1 {
		goto n
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+592))
	cC = *(*float64)(unsafe.Add(a, uint32(b)+576))
	s = 1
	D = base.F64_add(cB, cC)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = D
	if d != 0 {
		goto I
	}
	o = 0
J:
	if o == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[53])))
	if int32(uint32(w)>>16) != o {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	P = c + aP
	Q = w & 65535
	R = 3
	S = Q << (uint(R) % 32)
	*(*float64)(unsafe.Add(a, uint32(P+S+w&65528)+8)) = D
	*(*uint8)(unsafe.Add(a, uint32(P+Q+S&524224))) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < uint32(R) {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bT
	Fn10157(m, b+2704, b+256, 128040, 3005880)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if bV != 1 {
		goto q
	}
	if af != 1 {
		goto q
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+592))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+576))
	t = 1
	E = base.F64_add(cE, cF)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = E
	if d != 0 {
		goto L
	}
	p = 0
M:
	if p == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[54])))
	if int32(uint32(x)>>16) != p {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	T = c + aU
	U = x & 65535
	V = 3
	W = U << (uint(V) % 32)
	*(*float64)(unsafe.Add(a, uint32(T+W+x&65528)+8)) = E
	*(*uint8)(unsafe.Add(a, uint32(T+U+W&524224))) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < uint32(V) {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l1)
	X = c + l1
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(X)+608)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b5
	cH = *(*float64)(unsafe.Add(a, uint32(X)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cH
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	Fn10157(m, b+2704, b+176, 262944, 3006024)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	j = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b9
	Fn10157(m, b+2704, b+160, 262960, 3006096)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cb
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	k = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	i = b + 512
	q = b + 144
	aY = m.G0
	f = aY - 48
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if Y == 6 {
		goto N
	}
	if Y != 33 {
		goto O
	}
	cc = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cd
	Fn8721(m, f+32, f+16)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = cf
	Fn8779(m, i, f)
	a = m.M
t:
	m.G0 = f + 48
	ai = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(ai+-1) {
		goto P
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto u
	}
v:
	Fn10017(m, 42, 243456)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if ad == 0 {
		goto h
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bd
	aB = Fn10003(m, b+480)
	a = m.M
	if aB == 0 {
		goto h
	}
	goto g
b:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 0
	goto i
A:
	if z == 0 {
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bh
	aD = Fn10003(m, b+448)
	a = m.M
	if aD != 0 {
		goto i
	}
	goto b
B:
	Fn10017(m, 42, 96824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	d = base.I32_trunc_sat_f64_u(h)
	goto D
j:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	Fn9166(m, b+2704, b+416, 97528, b+400, 3005520, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto k
F:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	n = aJ
	goto G
l:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	Fn9166(m, b+2704, b+368, 3152, b+352, 3005664, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto m
n:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	Fn9558(m, b+2704, b+320, b+304)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	s = bL
	D = cD
	goto H
I:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	o = aO
	goto J
o:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bP
	Fn9166(m, b+2704, b+288, 128016, b+272, 3005808, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto p
q:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bZ
	Fn9558(m, b+2704, b+240, b+224)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	t = b0
	E = cG
	goto K
L:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	p = aT
	goto M
r:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	Fn9166(m, b+2704, b+208, 128040, b+192, 3005952, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto s
N:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	cI = *(*float64)(unsafe.Add(a, uint32(q)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+base.I32_trunc_sat_f64_u(cI))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(a1)>>4) & 1)
	goto t
O:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto t
u:
	Fn9120(m, b+560, 4)
	a = m.M
	ci = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	Fn10157(m, b+544, b+112, 376, 3006168)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	Fn9306(m, b+2704, b+96, b+80)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aj = ag + -1
	if 3 < uint64(aj) {
		goto c
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto Q
	}
	ak = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ak) {
		goto R
	}
	al = ak
S:
	B = al
w:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	am = ah + -1
	if 3 < uint64(am) {
		goto d
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto T
	}
	an = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(an) {
		goto U
	}
	ao = an
V:
	C = ao
x:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	ap = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	cq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn9895(m, b+528, b+64, b+48, b+32, 2, b+496)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = h
	if d != 0 {
		goto W
	}
	r = 0
X:
	if r == 0 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[55])))
	if int32(uint32(y)>>16) != r {
		goto y
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	a7 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	Z = c + a7
	aa = y & 65535
	ab = 3
	ac = aa << (uint(ab) % 32)
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(Z+ac+y&65528)+8)) = cJ
	*(*uint8)(unsafe.Add(a, uint32(Z+aa+ac&524224))) = uint8(ar)
	if uint32(base.I32_wrap_i64(ar)) < uint32(ab) {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cx
	m.G0 = b + 2720
	return
P:
	if ai == 0 {
		goto v
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ch
	a2 = Fn10003(m, b+128)
	a = m.M
	if a2 == 0 {
		goto v
	}
	goto u
c:
	B = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto w
Q:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto c
	}
Y:
	co = Fn9997(m, j)
	a = m.M
	B = co
	goto w
R:
	al = 9221120237041090560
	goto S
d:
	C = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto x
T:
	if base.F64_ge(k, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto d
	}
Z:
	cp = Fn9997(m, k)
	a = m.M
	C = cp
	goto x
U:
	ao = 9221120237041090560
	goto V
W:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	r = a6
	goto X
y:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cv
	Fn9166(m, b+2704, b+16, 128032, b, 3006240, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aE, b, aF, aG, r, c, F, G, f, e, aH, H, aI, g, s, aJ int32
	var I, J, K, aK, aL, aM, aN, aO, aP, aQ, h, i, L, aR, aS, j int32
	var t, aT, N, O, P, aU, aV, aW, aX, k, u, aY, Q, R, S, aZ int32
	var a0, a1, T, l, a2, n, v, a3, U, V, W, a4, a5, a6, a7, X int32
	var o, a8, p, w, a9, Y, Z, aa, ba, bb, bc, bd, be, bf int32
	var d, bg, bh, bi, bj, bk, bl, x, y, bm, bn, bo, bp, ab, bq, br int64
	var q, bs, bt, ac, ad, ae, af, ag, ah, bu, bv, bw, bx, by, bz, bA int64
	var bB, ai, bC, bD, bE, bF, bG, bH, bI, bJ, z, A, aj, ak, bK, bL int64
	var al, bM, bN, bO, bP, bQ, am, an, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, B, C, b1, b2, b3, b4, ao, b5, b6, ap, b7, b8, b9, ca int64
	var cb, cc, cd, ce, D, E, aq, ar, cf, cg, as, at, ch, ci, cj, ck int64
	var cl, cm, cn, co int64
	var cp, cq, au, av, cr, cs, aw, ax, ct, cu, cv, ay, az, aA, aB, cw float64
	var cx, aC, aD float64
	aE = m.G0
	b = aE - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aF-(b+864)) < 131073 {
		goto g
	}
	Fn8678(m, b+864)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
g:
	d = 0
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
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	F = Fn10106(m, r, 2)
	a = m.M
	G = c + F
	*(*int32)(unsafe.Add(a, uint32(G))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = -4616189618054758400
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(F)
	cp = *(*float64)(unsafe.Add(a, uint32(l1)))
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bg == 7 {
		goto s
	}
	f = r
t:
	e = c + f
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
u:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bi
	H = 0
	if f == H {
		g = H
		goto v
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	g = aI
v:
	if g == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+3490008+g<<2&28)))
	if int32(uint32(s)>>16) != g {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = c + aJ
	J = s & 65535
	K = J << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bj
	cq = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cq
w:
	x = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bp
	Fn9870(m, b+688, b+544, b+528, b+512)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(ab+-1) {
		goto x
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+688))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto b
	}
c:
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(at+-1) {
		goto y
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l5)))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto d
	}
e:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
i:
	m.G0 = b + 2912
	return
a:
	return
s:
	f = base.I32_trunc_sat_f64_u(cp)
	goto t
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bW
	T = 0
	cu = *(*float64)(unsafe.Add(a, uint32(l1)))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bX == 7 {
		goto B
	}
	l = T
C:
	if l == 0 {
		n = T
		goto D
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a2
D:
	if n == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[56])))
	if int32(uint32(v)>>16) != n {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	U = c + a3
	V = v & 65535
	W = V << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bY
	cv = *(*float64)(unsafe.Add(a, uint32(U+W+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cv
E:
	B = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b4
	Fn9870(m, b+592, b+176, b+160, b+144)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(ao+-1) {
		goto F
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+592))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto c
	}
k:
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ap+-1) {
		goto G
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l4)))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto l
	}
f:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto i
h:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bl
	Fn9162(m, b+704, b+560, 305272, 3490008)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto w
b:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = -4616189618054758400
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	Fn9881(m, b+768, b+480, b+464)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if ac == 0 {
		goto H
	}
	if ac != 7 {
		goto m
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(cr) != 0 {
		goto m
	}
H:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto i
x:
	if ab == 0 {
		goto b
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = br
	aM = Fn10003(m, b+496)
	a = m.M
	if aM != 0 {
		goto c
	}
	goto b
m:
	aO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aO == 0 {
		goto I
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = af
	ag = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ah
	Fn9303(m, b+784, b+448, b+432, -378767545)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bz
	Fn9870(m, b+816, b+416, b+400, b+384)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
J:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bG
	if f != 0 {
		goto K
	}
	j = 0
L:
	if j == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+3490080+j<<2&28)))
	if int32(uint32(t)>>16) != j {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = c + aT
	O = t & 65535
	P = O << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bH
	cs = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cs
M:
	z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = z
	aj = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	Fn9870(m, b+624, b+304, b+288, b+272)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(al+-1) {
		goto N
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto o
	}
p:
	goto A
I:
	h = Fn10049(m, aH, 72)
	a = m.M
	i = c + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	L = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	bA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bB
	Fn10109(m, h, L, b+368)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(h)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	bC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	Fn9301(m, b+704, b+352, b+336)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto J
K:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	j = aS
	goto L
n:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bJ
	Fn9162(m, b+704, b+320, 264544, 3490080)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto M
o:
	if f != 0 {
		goto O
	}
	k = 0
P:
	if k == 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+3490152+k<<2&28)))
	if int32(uint32(u)>>16) != k {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = c + aY
	R = u & 65535
	S = R << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bO
	ct = *(*float64)(unsafe.Add(a, uint32(Q+S+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ct
Q:
	am = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	Fn10157(m, b+736, b+224, 245552, 3490224)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bS
	Fn10157(m, b+720, b+208, 45288, 3490296)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bU
	goto u
N:
	if al == 0 {
		goto p
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	aW = Fn10003(m, b+256)
	a = m.M
	if aW == 0 {
		goto p
	}
	goto o
O:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	k = aX
	goto P
q:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	Fn9162(m, b+704, b+240, 245536, 3490152)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto Q
B:
	l = base.I32_trunc_sat_f64_u(cu)
	goto C
j:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b0
	Fn9162(m, b+704, b+192, 305272, 3490368)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto E
F:
	if ao == 0 {
		goto k
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b6
	a6 = Fn10003(m, b+128)
	a = m.M
	if a6 != 0 {
		goto c
	}
	goto k
l:
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ca
	X = 0
	cw = *(*float64)(unsafe.Add(a, uint32(l1)))
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cb == 7 {
		goto R
	}
	o = X
S:
	if o == 0 {
		p = X
		goto T
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a8
T:
	if p == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[57])))
	if int32(uint32(w)>>16) != p {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Y = c + a9
	Z = w & 65535
	aa = Z << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cc
	cx = *(*float64)(unsafe.Add(a, uint32(Y+aa+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cx
U:
	D = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = D
	aq = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	Fn9870(m, b+704, b+32, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto f
G:
	if ap == 0 {
		goto f
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	a7 = Fn10003(m, b+64)
	a = m.M
	if a7 == 0 {
		goto f
	}
	goto l
R:
	o = base.I32_trunc_sat_f64_u(cw)
	goto S
r:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	Fn9162(m, b+704, b+48, 268080, 3490440)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto U
d:
	bd = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if bd == 0 {
		goto z
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cm
	Fn9166(m, b+704, b+96, 3152, b+80, 3490512, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto e
y:
	if at == 0 {
		goto e
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	bc = Fn10003(m, b+112)
	a = m.M
	if bc == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn5047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, az, aA, aB, aC, aD, aE, aF, aG, q, aH, aI, k, r, aJ int64
	var aK, aL, aM, aN, B, aO, aP, aQ, aR, aS, aT, C, n, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, D, a3, a4, a5, a6, a7, a8, a9, E, d int64
	var F, G, ba, bb, bc, bd, o, be, bf, bg, bh, bi, bj, bk, bl, H int64
	var bm, bn, bo, bp, bq, br, bs, I, e, J, K, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, L, bJ, bK, N, bL int64
	var bM, bN, bO, O, P, Q, g, R, S, T, U, bP, bQ int64
	var bR, b, V, bS, s, bT, W, bU, bV, p, bW, bX, t, bY, X, bZ int32
	var b0, b1, h, b2, b3, b4, b5, b6, u, Y, b7, Z, aa, ab, b8, v int32
	var b9, ca, w, cb, ac, x, cc, cd, ce, ad, ae, af, ag, cf, cg, ch int32
	var ci, y, ah, cj, ai, aj, ak, ck, z, cl, cm, al, cn, am, A, co int32
	var cp, cq, an, ao, ap, cr, f, i, l, cs, aq, ct, ar, as, cu, cv int32
	var cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, at, au, cI, cJ, av, aw, ax, ay float64
	_ = bX
	c = 0
	bR = m.G0
	b = bR - 800
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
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
	V = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if V != 0 {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= s {
		goto q
	}
	q = -2251799813685248
r:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	t = s
h:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aI
	if t < 2 {
		r = -2251799813685248
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	k = *(*int64)(unsafe.Add(a, uint32(l1+bY)+176))
	if 18444492273895866367 < uint64(k) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
j:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	Fn10157(m, b+624, b+432, 3152, 4433424)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = 0
	cB = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+632))
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	h = b1 + bS
	cC = *(*float64)(unsafe.Add(a, uint32(h)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cB
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = B
	aO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	Fn10157(m, b+720, b+416, 6328, 4433496)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	Fn9164(m, b+624, b+400, b+384)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_ne(cD, float64(0)) != 0 {
		goto t
	}
	cE = *(*float64)(unsafe.Add(a, uint32(h)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cE
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(h)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aT
	cF = *(*float64)(unsafe.Add(a, uint32(h)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cF
	C = int64(*(*uint8)(unsafe.Add(a, uint32(h)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = C
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	aU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	Fn9876(m, b+528, b+368, b+352, b+336, b+320)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	Fn9115(m, b+624, b+304)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a2
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if b6 != 1 {
		w = b0
		goto u
	}
v:
	u = l1 + 64
w:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = Y
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if b7 == Y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if a3 == 38 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 1
z:
	v = u
A:
	a4 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a5
	b9 = *(*int32)(unsafe.Add(a, _consts[41]))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ca == 1 {
		goto w
	}
	w = b9
u:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	Fn9150(m, b+688, b+288, b+272, w)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+720))
	x = ac + base.I32_trunc_sat_f64_u(cH)
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(cc) < 3 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 2 < uint32(cd) {
		goto C
	}
B:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
c:
	G = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(G+-1) {
		goto D
	}
	ae = 1
	at = *(*float64)(unsafe.Add(a, uint32(b)+496))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == ae {
		goto k
	}
	f = b + 688
	i = ae
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = i
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = bG
	l = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if l == 0 {
		goto f
	}
	cs = 0
	aq = *(*int32)(unsafe.Add(a, _consts[42]))
	if aq == cs {
		goto f
	}
	if uint32(l) < uint32(aq) {
		goto E
	}
	ct = *(*int32)(unsafe.Add(a, _consts[43]))
	ar = int32(uint32(l) >> 5)
	as = ct + ar&134217472 + ar&224
	bH = *(*int64)(unsafe.Add(a, uint32(as)))
	bI = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if bH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(bI^-1) == 0 {
		goto f
	}
E:
	cu = *(*int32)(unsafe.Add(a, _consts[44]))
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(l)>>9)))) = uint8(cv)
f:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
g:
	m.G0 = b + 800
	return
l:
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Q
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	S = 4692649656650301440
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	U = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	Fn9118(m, b+608, b+80, b+64, b+48, b+32)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	Fn10015(m, b+16)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	Fn10157(m, b+704, b+112, 149184, 4433568)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(N+-1) {
		goto F
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) != 1 {
		goto d
	}
	goto l
m:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	Fn9150(m, b+640, b+160, b+144, al)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+672))
	A = am + base.I32_trunc_sat_f64_u(cJ)
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(co) < 3 {
		goto G
	}
	cp = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if 2 < uint32(cp) {
		goto H
	}
G:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = I
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(K+-1) {
		goto I
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto n
	}
	f = b + 640
	i = 2
	goto b
o:
	y = l1 + 64
J:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ah
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if cj == ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if bm == 38 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 1
M:
	z = y
N:
	bn = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bo
	cl = *(*int32)(unsafe.Add(a, _consts[41]))
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cm == 2 {
		goto J
	}
	al = cl
	goto m
p:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aG
	switch V + -1 {
	case 0:
		goto v
	case 1:
		goto o
	default:
	}
	bV = m.G0
	p = bV - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(p))) = 33554836
	bW = *(*int32)(unsafe.Add(a, _consts[45]))
	bX = Fn9991(m, bW, 33554854, p)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	j = *(*int64)(unsafe.Add(a, uint32(l1+bT)+168))
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = j
		t = s
		goto h
	}
	if j&4398046511104 == 0 {
		q = j
		goto r
	}
	W = b + 768
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	t = bU
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto j
s:
	if k&4398046511104 == 0 {
		r = k
		goto i
	}
	X = b + 624
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	goto j
a:
	return
x:
	b8 = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = b8
	goto z
y:
	cG = *(*float64)(unsafe.Add(a, uint32(u)))
	Z = base.I32_trunc_sat_f64_u(cG)
	if Z != 0 {
		goto O
	}
	aa = 2
P:
	*(*int32)(unsafe.Add(a, _consts[41])) = aa
	if Z != 0 {
		goto Q
	}
	ab = l1 + 48
R:
	v = ab
	goto A
O:
	aa = 1
	goto P
Q:
	ab = u
	goto R
C:
	ce = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = *(*int64)(unsafe.Add(a, uint32(ac+ce)+16))
	if d == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		ad = b + 496
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
k:
	if w != 2 {
		goto S
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto g
D:
	af = 1
	ag = b + 688
	if G == 0 {
		f = ag
		i = af
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	cf = Fn10003(m, b+256)
	a = m.M
	if cf == 0 {
		f = ag
		i = af
		goto b
	}
	goto k
S:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	be = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	bg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	Fn9876(m, b+480, b+240, b+224, b+208, b+192)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	Fn9115(m, b+672, b+176)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ci != 2 {
		al = 0
		goto m
	}
	goto o
K:
	ck = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = ck
	goto M
L:
	cI = *(*float64)(unsafe.Add(a, uint32(y)))
	ai = base.I32_trunc_sat_f64_u(cI)
	if ai != 0 {
		goto T
	}
	aj = 2
U:
	*(*int32)(unsafe.Add(a, _consts[41])) = aj
	if ai != 0 {
		goto V
	}
	ak = l1 + 48
W:
	z = ak
	goto N
T:
	aj = 1
	goto U
V:
	ak = y
	goto W
H:
	cq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = *(*int64)(unsafe.Add(a, uint32(am+cq)+16))
	if e == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = J
		goto e
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
		goto e
	}
	if e&4398046511104 != 0 {
		an = b + 448
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto e
n:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto g
I:
	ao = 2
	ap = b + 640
	if K == 0 {
		f = ap
		i = ao
		goto b
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	cr = Fn10003(m, b+128)
	a = m.M
	if cr == 0 {
		f = ap
		i = ao
		goto b
	}
	goto n
d:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	Fn10157(m, b+624, b, 3152, 4433640)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto g
F:
	if N == 0 {
		goto d
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	cx = Fn10003(m, b+96)
	a = m.M
	if cx != 0 {
		goto l
	}
	goto d
	goto d
}
func Fn5327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aO, b, aP, aQ, C, c, f, aR, g, u, aS, D, E, F, aT, G int32
	var h, aU, i, v, aV, H, I, J, aW, aX, K, j, aY, k, w, aZ int32
	var L, N, O, a0, a1, a2, a3, a4, P, l, a5, n, x, a6, Q, R int32
	var S, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, T, o, bh, p, y int32
	var bi, U, V, W, bj, bk, bl, X, e, bm, q, z, bn, Y, Z, aa int32
	var ab, bo, ac, r, bp, s, A, bq, ad, ae, af, br, bs, bt, bu, bv int32
	var d, bw, bx, by, bz, ag, ah, bA, bB, bC, bD, ai, aj, bE, bF, bG int64
	var bH, ak, al, bI, bJ, bK, bL, bM, bN, am, bO, bP, bQ, bR, bS, bT int64
	var an, ao, bU, bV, bW, bX, bY, bZ, ap, b0, b1, b2, b3, aq, ar, as int64
	var at, b4, b5, au, b6, b7, b8, b9, ca, cb, cc, cd, av, aw, ax, ay int64
	var ce, cf, cg, ch, az, aA, ci, cj, ck, cl, cm, aB, cn, co, cp, cq int64
	var cr, cs, ct, cu, B, cv, cw, cx, aC, aD, cy, cz, cA, cB, aE int64
	var cC, cD, cE, cF, cG, cH, aF, aG, cI, cJ, aH, aI, aJ, aK, aL, aM float64
	var cK, cL, cM, cN, cO, cP, cQ, t, aN float64
	aO = m.G0
	b = aO - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aP-(b+608)) < 131073 {
		goto f
	}
	Fn8678(m, b+608)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	d = 0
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
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	cC = *(*float64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bw == 7 {
		goto q
	}
	f = C
r:
	if f == 0 {
		g = C
		goto s
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aR
s:
	if g == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[58])))
	if int32(uint32(u)>>16) != g {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	D = c + aS
	E = u & 65535
	F = E << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bx
	cD = *(*float64)(unsafe.Add(a, uint32(D+F+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = cD
t:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	G = 0
	cE = *(*float64)(unsafe.Add(a, uint32(l2)))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bA == 7 {
		goto u
	}
	h = G
v:
	if h == 0 {
		i = G
		goto w
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aU
w:
	if i == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[59])))
	if int32(uint32(v)>>16) != i {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	H = c + aV
	I = v & 65535
	J = I << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bB
	cF = *(*float64)(unsafe.Add(a, uint32(H+J+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = cF
x:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	aX = Fn10129(m, b+432, 130592, 3)
	a = m.M
	if aX != 0 {
		goto y
	}
	K = 0
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bE == 7 {
		goto z
	}
	j = K
A:
	if j == 0 {
		k = K
		goto B
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aY
B:
	if k == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[60])))
	if int32(uint32(w)>>16) != k {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	L = c + aZ
	N = w & 65535
	O = N << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bF
	cH = *(*float64)(unsafe.Add(a, uint32(L+O+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = cH
C:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak
	a1 = Fn10129(m, b+400, 136208, 10)
	a = m.M
	if a1 == 0 {
		goto b
	}
y:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bJ
	Fn10157(m, b+560, b+384, 105664, 4187400)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bN
	Fn9881(m, b+496, b+368, b+352)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(am+-1) {
		goto D
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) != 1 {
		goto b
	}
e:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b3
	Fn10157(m, b+2656, b+224, 428544, 4187616)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aq
c:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = as
E:
	at = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(at+-1) {
		goto F
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto j
	}
d:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	T = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ce == 7 {
		goto G
	}
	o = T
H:
	if o == 0 {
		p = T
		goto I
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bh
I:
	if p == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[61])))
	if int32(uint32(y)>>16) != p {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	U = c + bi
	V = y & 65535
	W = V << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cf
	cL = *(*float64)(unsafe.Add(a, uint32(U+W+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = cL
J:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	Fn9870(m, b+512, b+128, b+112, b+96)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if bl == 0 {
		goto K
	}
	X = 0
	cM = *(*float64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cm == 7 {
		goto L
	}
	e = X
M:
	if e == 0 {
		q = X
		goto N
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	q = bm
N:
	if q == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[62])))
	if int32(uint32(z)>>16) != q {
		goto l
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bn = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	Y = c + bn
	Z = z & 65535
	aa = 3
	ab = Z << (uint(aa) % 32)
	cN = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(Y+ab+z&65528)+8)) = cN
	*(*uint8)(unsafe.Add(a, uint32(Y+Z+ab&524224))) = uint8(aB)
	if uint32(base.I32_wrap_i64(aB)) < uint32(aa) {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	ac = 0
	cO = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cr == 7 {
		goto O
	}
	r = ac
P:
	if r == 0 {
		s = ac
		goto Q
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bp
Q:
	if s == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[63])))
	if int32(uint32(A)>>16) != s {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ad = c + bq
	ae = A & 65535
	af = ae << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cs
	cP = *(*float64)(unsafe.Add(a, uint32(ad+af+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = cP
R:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cv
	if base.B2i32(B == 0) == 0 {
		goto S
	}
	t = float64(1)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = t
	aN = float64(0)
	if base.F64_gt(t, aN)|base.F64_lt(t, aN) != 0 {
		goto U
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cx
	Fn10157(m, b+2656, b+32, 127168, 4188048)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	cy = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cz
	Fn9881(m, b+2656, b+16, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
U:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bu == 0 {
		goto V
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cB
W:
	m.G0 = b + 2672
	return
a:
	return
q:
	f = base.I32_trunc_sat_f64_u(cC)
	goto r
g:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bz
	Fn9162(m, b+2656, b+464, 428544, 4187184)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto t
u:
	h = base.I32_trunc_sat_f64_u(cE)
	goto v
h:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bD
	Fn9162(m, b+2656, b+448, 130592, 4187256)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto x
b:
	P = 0
	cI = *(*float64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bQ == 7 {
		goto X
	}
	l = P
Y:
	if l == 0 {
		n = P
		goto Z
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a5
Z:
	if n == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[64])))
	if int32(uint32(x)>>16) != n {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	Q = c + a6
	R = x & 65535
	S = R << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bR
	cJ = *(*float64)(unsafe.Add(a, uint32(Q+S+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = cJ
aa:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	a8 = Fn10129(m, b+304, 142088, 12)
	a = m.M
	if a8 == 0 {
		goto c
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bV
	Fn10157(m, b+544, b+288, 107568, 4187544)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bZ
	Fn9881(m, b+480, b+272, b+256)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(ap+-1) {
		goto ab
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto e
	}
	goto c
z:
	j = base.I32_trunc_sat_f64_u(cG)
	goto A
i:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bH
	Fn9162(m, b+2656, b+416, 430920, 4187328)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto C
D:
	if am == 0 {
		goto b
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bP
	a4 = Fn10003(m, b+336)
	a = m.M
	if a4 != 0 {
		goto e
	}
	goto b
X:
	l = base.I32_trunc_sat_f64_u(cI)
	goto Y
o:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bT
	Fn9162(m, b+2656, b+320, 130592, 4187472)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto aa
ab:
	if ap == 0 {
		goto c
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b1
	bb = Fn10003(m, b+240)
	a = m.M
	if bb == 0 {
		goto c
	}
	goto e
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(au+-1) {
		goto ac
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto d
	}
p:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b9
	Fn10157(m, b+576, b+176, 268120, 4187688)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cd
	Fn10157(m, b+2656, b+160, 428544, 4187760)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	goto E
F:
	if at == 0 {
		goto d
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	bd = Fn10003(m, b+208)
	a = m.M
	if bd == 0 {
		goto d
	}
	goto j
ac:
	if au == 0 {
		goto p
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b7
	be = Fn10003(m, b+192)
	a = m.M
	if be != 0 {
		goto d
	}
	goto p
G:
	o = base.I32_trunc_sat_f64_u(cK)
	goto H
k:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	Fn9162(m, b+2656, b+144, 463384, 4187832)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto J
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	e = base.I32_trunc_sat_f64_u(cM)
	goto M
l:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	Fn9166(m, b+2656, b+80, 268120, b+64, 4187904, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto m
O:
	r = base.I32_trunc_sat_f64_u(cO)
	goto P
n:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cu
	Fn9162(m, b+2656, b+48, 268120, 4187976)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto R
S:
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+576))
	t = base.F64_convert_i32_u(base.B2i32(B == 7) & base.B2i32(base.I32_trunc_sat_f64_u(cQ) == 0))
	goto T
V:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto W
}
func Fn5760(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aI, b, aJ, aK, G, f, H, p, aL, I, q, aM, c, J, aN, aO int32
	var K, aP, r, aQ, aR, aS, L, aT, aU, aV, aW, e, k, aX, N, O int32
	var s, aY, aZ, a0, P, a1, a2, Q, t, a3, a4, a5, R, a6, a7, a8 int32
	var a9, S, ba, T, u, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, l int32
	var n, U, V, bl int32
	var d, W, X, bm, bn, bo, bp, g, bq, br, bs, bt, h, Y, Z, bu int64
	var bv, bw, bx, by, bz, bA, bB, aa, v, bC, ab, bD, bE, ac, w, x int64
	var ad, bF, bG, ae, af, y, ag, o, i, bH, z, ah, bI, bJ, A, ai int64
	var aj, bK, bL, ak, al, am, an, j, bM, B, ao, bN, ap, aq, bO, bP int64
	var bQ, C, bR, bS, bT, bU, bV, bW, bX, bY, ar, bZ, b0, b1, b2, as int64
	var at, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, au, cf, cg int64
	var ch, ci, cj, av, aw, ax, ay, az, aA, ck, cl, cm, cn, co, cp, cq int64
	var cr, aB, cs, ct, cu, cv, cw int64
	var cx, cy, aC, aD, cz, D, cA, cB, aE, cC, E, cD, aF, cE, F, aG float64
	var aH, cF, cG float64
	aI = m.G0
	b = aI - 2832
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aJ-(b+768)) < 131073 {
		goto l
	}
	Fn8678(m, b+768)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
l:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	G = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	H = Fn10106(m, G, 2)
	a = m.M
	p = f + H
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(H)
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = W
	cx = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if X == W {
		goto s
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bn
	Fn9115(m, b+736, b+496)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bp
	Fn10116(m, b+480)
	a = m.M
s:
	I = base.I32_trunc_sat_f64_u(cx)
	q = f + I
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	c = 0
b:
	if X != 72 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if J <= c {
		goto e
	}
	if uint32(J) <= uint32(c) {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aN) <= uint32(c) {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+aO+c<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = g
g:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bC
	if base.I32_wrap_i64(v) != 0 {
		ac = v
		goto v
	}
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(I)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	bD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bD
	Fn9424(m, b+720, b+416, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	ac = bE
v:
	e = c + 1
	w = ac
w:
	D = *(*float64)(unsafe.Add(a, uint32(b)+720))
	k = base.I32_wrap_i64(w)
	if k&-129 == 67 {
		c = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = D
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	if uint32(k+-80) < 12 {
		ai = x
		goto m
	}
	ad = 0
	if k == 72 {
		o = ad
		goto n
	}
	if k == 195 {
		o = ad
		goto n
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	Fn9115(m, b+2816, b+400)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	Fn10116(m, b+384)
	a = m.M
	cA = *(*float64)(unsafe.Add(a, uint32(b)+720))
	N = base.I32_trunc_sat_f64_u(cA)
	y = *(*int64)(unsafe.Add(a, uint32(b)+728))
	ag = y & 4294967295
	if ag != 0 {
		goto o
	}
	if N != 0 {
		goto o
	}
	o = y
n:
	if k != 72 {
		ai = o
		goto m
	}
	O = base.I32_trunc_sat_f64_u(D)
	s = f + O
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if aY == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aZ == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+a0)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto x
	}
	A = 1
	E = base.F64_reinterpret_i64(i)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = E
	al = o
y:
	am = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = am
	if k != 72 {
		goto z
	}
	Q = base.I32_trunc_sat_f64_u(D)
	t = f + Q
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(a3) < 2 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(a4) < 2 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+a5)+8))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto A
	}
	F = base.F64_reinterpret_i64(j)
	C = 1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = F
	S = 0
	ar = al
B:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b0
	if ar != 0 {
		goto C
	}
	if S == 0 {
		goto D
	}
C:
	Fn10117(m)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b2
	Fn9116(m, b+2816, b+240)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
D:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+688))
	at = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if at != 1 {
		goto E
	}
	if as != 1 {
		c = e
		goto b
	}
	if base.F64_ne(aH, aG) != 0 {
		c = e
		goto b
	}
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if bd != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	cF = *(*float64)(unsafe.Add(a, uint32(b)+640))
	be = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cF))))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(be)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = au
	cf = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if cf != au {
		goto H
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(cG, float64(0)) == 0 {
		c = e
		goto b
	}
I:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bi == 0 {
		goto J
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aw
	ax = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	Fn9303(m, b+2816, b+112, b+96, -378767545)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	ck = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	Fn9870(m, b+2816, b+80, b+64, b+48)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		co = *(*int64)(unsafe.Add(a, uint32(b)+2824))
		*(*int64)(unsafe.Add(a, uint32(b)+728)) = co
		cp = *(*int64)(unsafe.Add(a, uint32(b)+2816))
		*(*int64)(unsafe.Add(a, uint32(b)+720)) = cp
		c = e
		goto b
	}
a:
	return
f:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aa
	goto g
e:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bx != 0 {
		goto K
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(cz) == 0 {
		goto L
	}
K:
	Fn10117(m)
	a = m.M
	by = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	Fn9116(m, b+2816, b+432)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
L:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if aV == 0 {
		goto M
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
N:
	m.G0 = b + 2832
	return
t:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = br
	Fn9207(m, b+2816, b+464)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bt
	cy = *(*float64)(unsafe.Add(a, uint32(b)+736))
	r = f + base.I32_trunc_sat_f64_u(cy)
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aQ) < 3 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aR) <= 2 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+aS)+16))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
j:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(Z+-1) {
		goto P
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto k
	}
	goto e
u:
	if g&4398046511104 != 0 {
		K = b + 2816
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
i:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Y
	goto j
O:
	if h&4398046511104 != 0 {
		L = b + 608
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
k:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	e = c
	w = bw
	goto w
P:
	if Z == 0 {
		goto k
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bv
	aT = Fn10003(m, b+448)
	a = m.M
	if aT != 0 {
		goto e
	}
	goto k
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto N
o:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
	Fn9207(m, b+672, b+352)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bW
	Fn9207(m, b+2816, b+336)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bY
	S = base.B2i32(ag == 0) | base.B2i32(N != 0)
	ar = y
	goto B
m:
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	bK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bL
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	Fn9878(m, b+656, b+320, b+304)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	al = ai
	goto y
c:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(O)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	bI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bI
	Fn9424(m, b+2816, b+368, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	cC = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	A = bJ
	E = cC
	goto p
x:
	if i&4398046511104 == 0 {
		goto Q
	}
	P = b + 2816
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	z = bH
	aE = cB
R:
	if base.I32_wrap_i64(z) != 0 {
		A = z
		E = aE
		goto p
	}
	goto c
Q:
	z = int64(uint64(i)>>43) & 255
	aE = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto R
r:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	F = cE
	C = bQ
	goto q
z:
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ap
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aq
	bO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	Fn9878(m, b+2816, b+288, b+272)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto r
d:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(Q)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	bN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	Fn9424(m, b+2816, b+256, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto r
A:
	if j&4398046511104 == 0 {
		goto S
	}
	R = b + 2816
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	aF = cD
	B = bM
T:
	if base.I32_wrap_i64(B) != 0 {
		F = aF
		C = B
		goto q
	}
	goto d
S:
	aF = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	B = int64(uint64(j)>>43) & 255
	goto T
E:
	T = base.I32_wrap_i64(as)
	u = base.I32_wrap_i64(at)
	if u&-129 != 67 {
		goto U
	}
	if T&-129 == 67 {
		goto V
	}
U:
	if u != T {
		c = e
		goto b
	}
	if u != 4 {
		goto W
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	bb = Fn10146(m, b+224, b+208)
	a = m.M
	if bb != 0 {
		c = e
		goto b
	}
	goto h
V:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ca
	bc = Fn10130(m, b+192, b+176)
	a = m.M
	if bc == 0 {
		c = e
		goto b
	}
	goto h
W:
	if base.I32_trunc_sat_f64_u(aH) != base.I32_trunc_sat_f64_u(aG) {
		c = e
		goto b
	}
	goto h
F:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cc
	Fn9872(m, b+2816, b+160)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ce
	goto G
H:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cj
	bg = Fn10149(m, b+144, b+128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 1 {
		c = e
		goto b
	}
	goto I
J:
	l = Fn10049(m, aM, 72)
	a = m.M
	n = f + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	U = 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + U
	V = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	cq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	Fn10109(m, l, V, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(l)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	cs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = cu
	Fn9301(m, b+2816, b+U, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cw
	c = e
	goto b
}
func Fn6140(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var af, a, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, j, as int32
	var at, au, k, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var l, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var c, aV, aW, aX, aY, aZ, a0, a1, a2, n, d, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, o, bc, bd, be, bf, bg, bh, bi, bj, e, p, q int64
	var r, s, t, bk, bl, bm, bn, f, bo, bp, bq, br, bs, bt, bu, bv int64
	var u, bw, bx, v, w, x, y, by, bz, bA, bB, z, A, B, C, bC int64
	var bD, bE, bF, bG, bH, g, bI, bJ, bK, bL, bM, bN, D, E, F, G int64
	var H, I, bO, bP, J, bQ, bR, K, bS, bT, bU, bV, L, bW, bX, N int64
	var O, P, Q, R, S, bY, bZ, T, U, V, W, b0, b1, b2, b3, b4 int64
	var b5, X, b6, b7, Y, b8, b9, ca, cb, cc, cd, ce, Z, aa, h, i int64
	var cf, cg int64
	var ch, ci, cj, ck, ab, ac, cl, ad, ae float64
	af = m.G0
	a = af - 3344
	m.G0 = a
	if 33030144 <= uint32(a+1280) {
		goto d
	}
	ag = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ag-(a+1280)) < 131073 {
		goto d
	}
	Fn8678(m, a+1280)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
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
	aV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aW
	Fn10157(m, a+1264, a+800, 183536, 4683336)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aY
	Fn5507(m, a+1248, l1, a+784)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = a0
	Fn10157(m, a+1232, a+768, 183536, 4683408)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a2
	Fn10157(m, a+1216, a+752, 97528, 4683480)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(b, _consts[1]))
	an = Fn10113(m, am+7339, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_convert_i32_u(an)
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = n
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = d
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = a5
	Fn6141(m, a+1184, a+736, l1, a+720, a+704, a+688)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if a6 != 1 {
		goto e
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	if a7 != 1 {
		goto e
	}
	ch = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	ci = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3328)) = base.F64_add(ci, ch)
n:
	be = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bf
	Fn9072(m, a+1040, a+640)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bj
	Fn10157(m, a+3328, a+624, 430584, 4683552)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = e
	p = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = p
	if e == 0 {
		goto f
	}
	ck = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	j = base.I32_trunc_sat_f64_u(ck)
	if e != 7 {
		goto p
	}
	if j == 0 {
		goto f
	}
p:
	as = 0
	at = *(*int32)(unsafe.Add(b, _consts[1]))
	au = Fn10113(m, at+7274, as)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = base.F64_convert_i32_u(au)
	k = base.I32_wrap_i64(e)
	if k == 81 {
		goto q
	}
	if k != 72 {
		goto r
	}
	av = 0
	aw = *(*int32)(unsafe.Add(b, _consts[2]))
	ax = *(*int32)(unsafe.Add(b, uint32(aw+j)+12))
	if ax == av {
		goto s
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = q
	Fn10157(m, a+1136, a+464, 97256, 4683768)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = s
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bn
	Fn9870(m, a+1168, a+448, a+432, a+416)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
t:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bt
g:
	l = *(*int32)(unsafe.Add(b, uint32(a)+1192))
	if l == 81 {
		goto u
	}
	if l != 72 {
		goto v
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(b, _consts[2]))
	cl = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	aK = *(*int32)(unsafe.Add(b, uint32(aJ+base.I32_trunc_sat_f64_u(cl))+12))
	if aK == aI {
		goto w
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	Fn10157(m, a+1120, a+160, 97264, 4683912)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = F
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = H
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bP
	Fn9870(m, a+1152, a+144, a+128, a+112)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
x:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bT
h:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if ca&4294967167 != 67 {
		goto y
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = cc
i:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aa
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = h
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = i
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = h
	Fn10143(m, l0, 5, a+816)
	b = m.M
	m.G0 = a + 3344
	return
a:
	return
e:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bb
	Fn9558(m, a+3328, a+672, a+656)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(b, uint32(a)+3328))
	o = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = o
	*(*float64)(unsafe.Add(b, uint32(a)+3328)) = cj
	if o&4294967167 != 67 {
		goto n
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bd
	goto o
j:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bN
	goto g
b:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = g
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = g
	Fn9106(m, a+1168, a+512, a+496, a+480)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto j
f:
	Fn10017(m, 42, 97192)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	z = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = z
	Fn10157(m, a+1104, a+352, 97256, 6269568)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = B
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bF
	Fn9870(m, a+3328, a+336, a+320, a+304)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bH
	goto g
q:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bv
	Fn8778(m, a+1008, a+608)
	b = m.M
	u = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if 1 < uint64(u+-1) {
		goto z
	}
	ab = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto k
	}
	goto b
s:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = f
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f
	Fn8733(m, a+1168, a+400, a+384, a+368)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto t
k:
	v = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = v
	Fn10157(m, a+1136, a+576, 97256, 4683840)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = x
	by = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bB
	Fn9870(m, a+1168, a+560, a+544, a+528)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
z:
	if u == 0 {
		goto b
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bx
	aB = Fn10003(m, a+592)
	b = m.M
	if aB == 0 {
		goto b
	}
	goto k
l:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = b9
	goto h
c:
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = X
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = b7
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = X
	Fn9179(m, a+1152, a+192, a+176)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto l
v:
	T = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = T
	Fn10157(m, a+1088, a+64, 97264, 6269640)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	V = 0
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = W
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = b3
	Fn9870(m, a+3328, a+48, a+32, a+16)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = b5
	goto h
u:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bV
	Fn8778(m, a+944, a+288)
	b = m.M
	L = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if 1 < uint64(L+-1) {
		goto A
	}
	ad = *(*float64)(unsafe.Add(b, uint32(a)+944))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto m
	}
	goto c
w:
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = J
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bR
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	Fn9192(m, a+1152, a+96, a+80)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto x
m:
	N = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = N
	Fn10157(m, a+1120, a+256, 97264, 4683984)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = R
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bZ
	Fn9870(m, a+1152, a+240, a+224, a+208)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto l
A:
	if L == 0 {
		goto c
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bX
	aO = Fn10003(m, a+272)
	b = m.M
	if aO == 0 {
		goto c
	}
	goto m
y:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a))) = ce
	Fn9072(m, a+3328, a)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn7743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var aX, b, aY, aZ, c, r, a0, f, s, a1, d, J, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, K, g, bb, t, z, bc, L, N, O, P, bd int32
	var Q, h, be, u, A, bf, R, S, T, U, bg, bh, bi, bj, V, i int32
	var bk, v, B, bl, W, X, Y, Z, bm, bn, bo, aa, j, bp, w, C int32
	var bq, ab, ac, ad, br, bs, bt, bu, bv, ae, k, bw, x, D, bx, af int32
	var ag, ah, ai, by, bz, aj, l, bA, y, E, bB, ak, al, am, bC, bD int32
	var bE, bF int32
	var e, an, bG, bH, bI, ao, bJ, bK, bL, bM, bN, ap, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, aq, ar, as, at, bW, F, au, av, aw, ax, bX, G int64
	var ay, az, aA, aB, bY, H, aC, aD, aE, aF, bZ, I, aG, aH, b0, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, aI, b9, ca, cb, cc, cd, aJ, ce, cf int64
	var cg, ch, aK, ci, cj, ck, cl, cm, cn, co, aL, cp, cq, cr, cs, aM int64
	var ct, cu, cv, cw, cx, aN, cy, cz, cA, cB, cC, cD, cE, aO, cF, cG int64
	var cH, cI, aP, cJ, cK, cL, cM, cN, cO, cP, aQ int64
	var cQ, cR, cS, cT, aR, aS, n, o, p, q, cU, cV, cW, cX, aT, aU float64
	var cY, cZ, c0, aV, aW, c1, c2, c3 float64
	aX = m.G0
	b = aX - 2704
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aY-(b+608)) < 131073 {
		goto i
	}
	Fn8678(m, b+608)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	r = c + l2
	an = int64(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	cQ = *(*float64)(unsafe.Add(a, uint32(r)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = an
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	Fn9164(m, b+2688, b+464, b+448)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	if base.F64_ne(cR, float64(0)) != 0 {
		goto C
	}
	cS = *(*float64)(unsafe.Add(a, uint32(r)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cS
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	f = b + 512
	s = b + 144
	a1 = m.G0
	d = a1 - 48
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if J == 6 {
		goto D
	}
	if J != 33 {
		goto E
	}
	bK = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bL
	Fn8721(m, d+32, d+16)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bN
	Fn8779(m, f, d)
	a = m.M
j:
	m.G0 = d + 48
	ap = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(ap+-1) {
		goto F
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto k
	}
l:
	Fn10017(m, 42, 243456)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 2704
	return
C:
	ba = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ba == 0 {
		goto G
	}
	K = 0
	cU = *(*float64)(unsafe.Add(a, uint32(l4)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if b8 == 7 {
		goto H
	}
	g = K
I:
	if g == 0 {
		t = K
		goto J
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	t = bb
J:
	if t == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[65])))
	if int32(uint32(z)>>16) != t {
		goto m
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	L = c + bc
	N = z & 65535
	O = 3
	P = N << (uint(O) % 32)
	cV = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(L+P+z&65528)+8)) = cV
	*(*uint8)(unsafe.Add(a, uint32(L+N+P&524224))) = uint8(aI)
	if uint32(base.I32_wrap_i64(aI)) < uint32(O) {
		goto n
	}
	Fn10056(m, g)
	a = m.M
n:
	Q = 0
	cW = *(*float64)(unsafe.Add(a, uint32(l4)))
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cd == 7 {
		goto K
	}
	h = Q
L:
	if h == 0 {
		u = Q
		goto M
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	u = be
M:
	if u == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[66])))
	if int32(uint32(A)>>16) != u {
		goto o
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	R = c + bf
	S = A & 65535
	T = 3
	U = S << (uint(T) % 32)
	cX = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(R+U+A&65528)+8)) = cX
	*(*uint8)(unsafe.Add(a, uint32(R+S+U&524224))) = uint8(aJ)
	if uint32(base.I32_wrap_i64(aJ)) < uint32(T) {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	aK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aK+-1) {
		goto N
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l6)))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	aM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aM
	aa = 0
	c0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ct == aM {
		goto O
	}
	j = aa
P:
	if j == 0 {
		w = aa
		goto Q
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	w = bp
Q:
	if w == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[67])))
	if int32(uint32(C)>>16) != w {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ab = c + bq
	ac = C & 65535
	ad = ac << 3
	*(*int64)(unsafe.Add(a, uint32(ab+ad+C&65528)+8)) = 0
	br = 7
	*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))) = uint8(br)
	Fn10056(m, j)
	a = m.M
c:
	aN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(aN+-1) {
		goto R
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l7)))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 0
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aP
	aj = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cJ == aP {
		goto S
	}
	l = aj
T:
	if l == 0 {
		y = aj
		goto U
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	y = bA
U:
	if y == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[68])))
	if int32(uint32(E)>>16) != y {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ak = c + bB
	al = E & 65535
	am = al << 3
	*(*int64)(unsafe.Add(a, uint32(ak+am+E&65528)+8)) = 0
	bC = 7
	*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))) = uint8(bC)
	Fn10056(m, l)
	a = m.M
d:
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE == 0 {
		goto V
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cP
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	cT = *(*float64)(unsafe.Add(a, uint32(s)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+base.I32_trunc_sat_f64_u(cT))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(a4)>>4) & 1)
	goto j
E:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto j
k:
	Fn9120(m, b+576, 4)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	Fn10157(m, b+560, b+112, 376, 4349256)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	Fn9306(m, b+2688, b+96, b+80)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ar = aq + -1
	if 3 < uint64(ar) {
		goto e
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto W
	}
	as = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(as) {
		goto X
	}
	at = as
Y:
	F = at
w:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = F
	o = *(*float64)(unsafe.Add(a, uint32(l6)))
	au = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	av = au + -1
	if 3 < uint64(av) {
		goto f
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto Z
	}
	aw = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(aw) {
		goto aa
	}
	ax = aw
ab:
	G = ax
x:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	p = *(*float64)(unsafe.Add(a, uint32(l7)))
	ay = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto g
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ac
	}
	aA = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aA) {
		goto ad
	}
	aB = aA
ae:
	H = aB
y:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = H
	q = *(*float64)(unsafe.Add(a, uint32(l8)))
	aC = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	aD = aC + -1
	if 3 < uint64(aD) {
		goto h
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto af
	}
	aE = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(aE) {
		goto ag
	}
	aF = aE
ah:
	I = aF
z:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	aG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	Fn9895(m, b+544, b+64, b+48, b+32, 4, b+480)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 == 0 {
		goto ai
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
F:
	if ap == 0 {
		goto l
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	a5 = Fn10003(m, b+128)
	a = m.M
	if a5 == 0 {
		goto l
	}
	goto k
e:
	F = aq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto w
W:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto e
	}
aj:
	bW = Fn9997(m, n)
	a = m.M
	F = bW
	goto w
X:
	at = 9221120237041090560
	goto Y
f:
	G = au<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto x
Z:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto f
	}
ak:
	bX = Fn9997(m, o)
	a = m.M
	G = bX
	goto x
aa:
	ax = 9221120237041090560
	goto ab
g:
	H = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto y
ac:
	if base.F64_ge(p, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto g
	}
al:
	bY = Fn9997(m, p)
	a = m.M
	H = bY
	goto y
ad:
	aB = 9221120237041090560
	goto ae
h:
	I = aC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto z
af:
	if base.F64_ge(q, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto h
	}
am:
	bZ = Fn9997(m, q)
	a = m.M
	I = bZ
	goto z
ag:
	aF = 9221120237041090560
	goto ah
ai:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	goto b
an:
	Fn10017(m, 42, 96824)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
H:
	g = base.I32_trunc_sat_f64_u(cU)
	goto I
m:
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cc
	Fn9166(m, b+2688, b+432, 427536, b+416, 4349328, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto n
K:
	h = base.I32_trunc_sat_f64_u(cW)
	goto L
o:
	ce = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ch
	Fn9166(m, b+2688, b+400, 3152, b+384, 4349400, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto p
q:
	bi = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bi == 0 {
		goto an
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cn
	Fn9166(m, b+2688, b+352, 5336, b+336, 4349472, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	V = 0
	cY = *(*float64)(unsafe.Add(a, uint32(l4)))
	co = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if co == 7 {
		goto ao
	}
	i = V
ap:
	if i == 0 {
		v = V
		goto aq
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	v = bk
aq:
	if v == 0 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[69])))
	if int32(uint32(B)>>16) != v {
		goto A
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	W = c + bl
	X = B & 65535
	Y = 3
	Z = X << (uint(Y) % 32)
	cZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(W+Z+B&65528)+8)) = cZ
	*(*uint8)(unsafe.Add(a, uint32(W+X+Z&524224))) = uint8(aL)
	if uint32(base.I32_wrap_i64(aL)) < uint32(Y) {
		goto c
	}
	Fn10056(m, i)
	a = m.M
	goto c
N:
	if aK == 0 {
		goto r
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cj
	bh = Fn10003(m, b+368)
	a = m.M
	if bh == 0 {
		goto r
	}
	goto q
ao:
	i = base.I32_trunc_sat_f64_u(cY)
	goto ap
A:
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cs
	Fn9166(m, b+2688, b+320, 487968, b+304, 4349544, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
O:
	j = base.I32_trunc_sat_f64_u(c0)
	goto P
s:
	cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cx
	Fn9166(m, b+2688, b+288, 487968, b+272, 4349616, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto c
t:
	bu = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if bu == 0 {
		goto ar
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cD
	Fn9166(m, b+2688, b+240, 487968, b+224, 4349688, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ae = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	cE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cE == 7 {
		goto as
	}
	k = ae
at:
	if k == 0 {
		x = ae
		goto au
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	x = bw
au:
	if x == 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[70])))
	if int32(uint32(D)>>16) != x {
		goto B
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	af = c + bx
	ag = D & 65535
	ah = 3
	ai = ag << (uint(ah) % 32)
	c2 = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(af+ai+D&65528)+8)) = c2
	*(*uint8)(unsafe.Add(a, uint32(af+ag+ai&524224))) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < uint32(ah) {
		goto d
	}
	Fn10056(m, k)
	a = m.M
	goto d
R:
	if aN == 0 {
		goto u
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cz
	bt = Fn10003(m, b+256)
	a = m.M
	if bt == 0 {
		goto u
	}
	goto t
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	k = base.I32_trunc_sat_f64_u(c1)
	goto at
B:
	cF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cI
	Fn9166(m, b+2688, b+208, 5336, b+192, 4349760, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto d
S:
	l = base.I32_trunc_sat_f64_u(c3)
	goto T
v:
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cN
	Fn9166(m, b+2688, b+176, 5336, b+160, 4349832, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto d
V:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto b
}
func Fn7745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, az, w, f, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, x, y, s, i, aP, aQ, aR, aS, e, z, aT int32
	var j, aU, aV, A, aW, aX, aY, aZ, h, k, a0, d, B, a1, a2, a3 int32
	var a4, a5, a6, l, a7, a8, a9 int32
	var c, ba, bb, bc, n, bd, be, bf, bg, C, bh, bi, bj, bk, bl, o int64
	var bm, bn, bo, bp, D, bq, br, bs, bt, bu, E, F, p, bv, bw, G int64
	var bx, by, bz, bA, t, bB, bC, bD, bE, H, bF, bG, bH, bI, bJ, I int64
	var J, K, L, N, bK, bL, bM, O, P, bN, bO, bP, bQ, bR, Q, R int64
	var q, bS, bT, S, bU, bV, bW, bX, bY, T, U, g, bZ, b0, V, W int64
	var X, Y, Z, aa, b1, b2, b3, b4, ab, b5, b6, ac, b7, b8, b9, ca int64
	var cb, cc, ad, cd, ce, cf, cg, ae, af, ch, ci, cj, ck, ag, ah, ai int64
	var aj, cl, u, ak, al, cm, cn, co, cp, am int64
	var cq, an, ao, cr, ap, aq, cs, ar, as, v, at, ct, cu, au, av, r float64
	var cv, aw float64
	ax = m.G0
	b = ax - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+1280)) < 131073 {
		goto f
	}
	Fn8678(m, b+1280)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	c = 0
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
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	f = w + l1
	cq = *(*float64)(unsafe.Add(a, uint32(f)+248))
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = cq
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bc
	Fn10157(m, b+1248, b+680, 97168, 4438320)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bg
	Fn9870(m, b+1072, b+664, b+648, b+632)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(C+-1) {
		goto o
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto c
	}
b:
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bA
	Fn10157(m, b+3328, b+440, 368, 4438536)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	t = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = v
	if 1 < uint64(t+-1) {
		goto p
	}
	at = float64(0)
	if base.F64_gt(v, at)|base.F64_lt(v, at) == 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = 4692669310420647936
q:
	N = int64(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	ct = *(*float64)(unsafe.Add(a, uint32(f)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = ct
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bM
	Fn10157(m, b+3328, b+376, 6328, 4438680)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = O
	aO = 5
	x = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[24]))))
	s = x * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25])))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[26])))
	if uint32(aP) <= uint32(i) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25]))) = i + y
	aQ = *(*int32)(unsafe.Add(a, _consts[27]))
	aR = 72
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(i)>>4)))) = uint8(aR)
	e = i
s:
	z = 0
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	j = aT + e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if bN&4294967167 != 67 {
		goto t
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bP
u:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = R
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4692669722737508352
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 4692669997615415296
	Fn10143(m, b+928, 3, b+880)
	a = m.M
	bS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bT
	Fn10112(m, e, 0, b+344)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q
	S = 4692671234565996544
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	Fn10112(m, e, 1, b+328)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if bU&4294967167 != 67 {
		goto v
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bW
w:
	T = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = U
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4692671372004950016
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4692672471516577792
	A = 3
	Fn10143(m, b+848, A, b+800)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b0
	Fn10112(m, e, 2, b+296)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g
	V = 4692671234565996544
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	Fn10112(m, e, A, b+280)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	W = 4692672746394484736
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	Fn10112(m, e, 4, b+264)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(e)
	aW = *(*int32)(unsafe.Add(a, uint32(w+e)+12))
	if aW == 0 {
		goto x
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Fn10157(m, b+1088, b+248, 97264, 4438752)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	aa = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b4
	Fn9870(m, b+1120, b+232, b+216, b+200)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
y:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	h = b + 720
	k = b + 152
	a0 = m.G0
	d = a0 - 48
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if B == 6 {
		goto z
	}
	if B != 33 {
		goto A
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ca
	Fn8721(m, d+32, d+16)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = cc
	Fn8779(m, h, d)
	a = m.M
i:
	m.G0 = d + 48
	ad = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(ad+-1) {
		goto B
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+720))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243456)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	m.G0 = b + 3344
	return
c:
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bj
	cr = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = cr
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bl
	Fn10157(m, b+1216, b+600, 511736, 4438392)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = o
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bp
	Fn9870(m, b+1040, b+584, b+568, b+552)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(D+-1) {
		goto C
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		goto e
	}
	goto b
o:
	if C == 0 {
		goto c
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	aC = Fn10003(m, b+616)
	a = m.M
	if aC != 0 {
		goto b
	}
	goto c
e:
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bs
	cs = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = cs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bu
	Fn10157(m, b+3328, b+520, 511752, 4438464)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = F
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = E
	Fn9870(m, b+1008, b+504, b+488, b+472)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(G+-1) {
		goto D
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto b
	}
	goto d
C:
	if D == 0 {
		goto e
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = br
	aF = Fn10003(m, b+536)
	a = m.M
	if aF != 0 {
		goto b
	}
	goto e
D:
	if G == 0 {
		goto d
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = by
	aI = Fn10003(m, b+456)
	a = m.M
	if aI == 0 {
		goto d
	}
	goto b
g:
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	Fn10157(m, b+3328, b+408, 368, 4438608)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = H
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bF
	if H&4294967167 != 67 {
		goto E
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bH
F:
	I = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = K
	L = 4683926956029247488
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = L
	Fn10143(m, b+1232, 3, b+944)
	a = m.M
	goto q
p:
	if t == 0 {
		goto h
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bC
	aK = Fn10003(m, b+424)
	a = m.M
	if aK == 0 {
		goto h
	}
	goto g
E:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bJ
	Fn9072(m, b+3328, b+392)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto F
r:
	aS = Fn10019(m, y, 72)
	a = m.M
	e = aS
	goto s
t:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	Fn9072(m, b+3328, b+360)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto u
v:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bY
	Fn9072(m, b+3328, b+312)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto w
x:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b6
	ac = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	Fn9192(m, b+1120, b+184, b+168)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	cu = *(*float64)(unsafe.Add(a, uint32(k)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+base.I32_trunc_sat_f64_u(cu))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(a3)>>4) & 1)
	goto i
A:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto i
j:
	Fn9120(m, b+1104, 4)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cg
	Fn10157(m, b+3328, b+120, 376, 4438824)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = af
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	Fn9306(m, b+3328, b+104, b+88)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	l = b + 72
	ag = *(*int64)(unsafe.Add(a, uint32(l)+8))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto l
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto G
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l)))
	if 18444492273895866367 < uint64(ai) {
		goto H
	}
	aj = ai
I:
	u = aj
m:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	Fn9895(m, b+704, b+56, b+40, b+24, 1, b+696)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	Fn10015(m, b+8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if ad == 0 {
		goto k
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ce
	a4 = Fn10003(m, b+136)
	a = m.M
	if a4 == 0 {
		goto k
	}
	goto j
n:
	u = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aw)) | -2251799813685248
	goto m
l:
	cv = *(*float64)(unsafe.Add(a, uint32(l)))
	aw = cv
	goto n
G:
	r = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_ge(r, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		aw = r
		goto n
	}
J:
	cl = Fn9997(m, r)
	a = m.M
	u = cl
	goto m
H:
	aj = 9221120237041090560
	goto I
}
func Fn8856(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, z, K, aO, aP, aQ, aR, aS, aT, aU, aV, aW, L, aX, aY, N int64
	var aZ, a0, a1, a2, O, P, a3, a4, a5, a6, a7, a8, a9, Q, R, ba int64
	var bb, bc, bd, be, bf, A, bg, bh, bi, bj, bk, bl, bm, bn, bo, S int64
	var T, bp, bq, br, bs, bt, bu, bv, bw, B, U, g, V, W, X, Y int64
	var bx, by, Z, bz, aa, bA, bB, bC, bD, C, bE, bF, bG, ab, ac, bH int64
	var bI, bJ, ad, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, ae, af int64
	var ag, bV, bW, bX, bY int64
	var bZ, b, D, b0, ah, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, f, cd, ai, ce, cf, E, cg, F, ch, ci, cj, aj, ck, cl, cm int32
	var p, ak, cn, q, r, l, al, am, n, G, an, ao, H, ap, aq, ar int32
	var I, co, as, cp, cq, cr, cs, at, s, ct, o, au, av, aw, cu, ax int32
	var cv, cw, ay, az, cx, cy, cz, aA, cA, aB, aC, aD, cB, cC int32
	var aE, cD, cE, cF, aF, aG, cG, t, aH, u, h, e, cH, cI, cJ, i float64
	var J, aI, aJ, v, aK, aL, j, cK, w, k, cL, cM, x, aM, aN, y float64
	var cN, c float64
	d = 0
	bZ = m.G0
	b = bZ - 720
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
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	D = base.I32_wrap_i64(z)
	if D&-129 == 67 {
		goto g
	}
	if D < 6 {
		goto g
	}
	K = z & 4294967295
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(K == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aE) == 0) != 0 {
		goto g
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aO&4294967167 != 67 {
		goto w
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aQ
x:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aU
	if D != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aE
	if K != 9 {
		goto c
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	Fn8778(m, b+704, b+496)
	a = m.M
	cD = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ah = base.I32_trunc_sat_f64_u(cD)
	if ah == 0 {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b1+ah))))
	if b2 != 0 {
		goto c
	}
y:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	N = 4676441755745255424
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	Fn8791(m, b+688, b+480, b+464)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if b4 != 6 {
		goto c
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(cE) != 94680 {
		goto c
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn8841(m, l0, b+16, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
h:
	m.G0 = b + 720
	return
g:
	Fn10017(m, 42, 51176)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aS
	Fn9072(m, b+704, b+512)
	a = m.M
	b0 = m.ExcPending
	if b0 == 0 {
		goto x
	}
a:
	return
c:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	P = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = P
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	Fn8791(m, b+608, b+448, b+432)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if a5&4294967167 != 67 {
		goto z
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a7
A:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	Fn9226(m, b+704, b+400, 103)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_ne(cF, float64(0)) != 0 {
		goto B
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	Fn9580(m, l0, b+48, b+32)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto h
z:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a9
	Fn9072(m, b+704, b+416)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto A
B:
	be = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	Fn9226(m, b+704, b+384, 117)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	bg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bg
	if 1 < uint64(A+-1) {
		goto C
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) != 1 {
		goto i
	}
m:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cd != 9 {
		goto n
	}
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = f + base.I32_trunc_sat_f64_u(cG)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+20)))
	if ce != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 0
D:
	E = Fn10106(m, 0, 4)
	a = m.M
j:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	Fn9580(m, b+704, b+288, b+272)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+704))
	B = *(*int64)(unsafe.Add(a, uint32(b)+712))
	U = B & 4294967295
	if U != 7 {
		goto E
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = t
o:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	bx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = by
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	Fn9290(m, b+528, b+256, b+240)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
G:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bz
	aa = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	if aa&4294967167 != 67 {
		goto H
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bB
I:
	C = *(*int64)(unsafe.Add(a, uint32(b)+712))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	bE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	Fn10120(m, b+704, E, b+208)
	a = m.M
	p = f + base.I32_trunc_sat_f64_u(aH)
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if ak != -1 {
		I = ak
		goto p
	}
	u = float64(0)
	cn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	r = *(*int32)(unsafe.Add(a, uint32(f+(cn-q)+-4)))
	if r < 0 {
		e = u
		goto d
	}
	l = base.I32_wrap_i64(C)
	if 83 <= l {
		goto J
	}
	n = 1
k:
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if -1 < G {
		goto K
	}
	if r < q {
		e = u
		goto d
	}
	h = base.F64_floor(base.F64_div(base.F64_convert_i32_s(r-q), base.F64_convert_i32_u(n)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto q
	}
	H = base.I32_trunc_sat_f64_s(h)
L:
	if H < 0 {
		e = u
		goto d
	}
	ap = H
M:
	e = base.F64_convert_i32_u(ap)
d:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto r
	}
	I = base.I32_trunc_sat_f64_s(e)
p:
	if I != 0 {
		goto j
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bG
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if co != 9 {
		goto s
	}
	cH = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = f + base.I32_trunc_sat_f64_u(cH)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(as)+20)))
	if cp != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	cq = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cq)
N:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bJ
	ad = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	if base.I32_wrap_i64(ad) != 1 {
		goto O
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+576))
	i = cI
P:
	J = float64(0)
	if base.F64_gt(i, J)|base.F64_lt(i, J) != 1 {
		j = J
		goto e
	}
	if base.F64_eq(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		v = i
		goto Q
	}
	aI = float64(0)
	aJ = base.F64_trunc(i)
	if base.F64_eq(aJ, aI) != 0 {
		j = aI
		goto e
	}
	v = aJ
Q:
	aK = float64(0)
	if base.F64_le(v, aK) != 0 {
		j = aK
		goto e
	}
	aL = float64(9.007199254740991e+15)
	if base.F64_gt(v, aL) != 0 {
		j = aL
		goto e
	}
	j = v
e:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = j
	cK = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(cK, float64(0)) != 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_add(j, float64(1))
S:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bU
	ae = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cz != 9 {
		goto b
	}
	cN = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = f + base.I32_trunc_sat_f64_u(cN)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+20)))
	if cA != 0 {
		goto b
	}
	if ae&4294967295 != 1 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto b
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto T
	}
	if base.F64_lt(base.F64_div(float64(1), c), float64(0)) != 0 {
		goto b
	}
T:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aD = base.I32_trunc_sat_f64_s(c)
U:
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = aD
	goto j
i:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bk
	Fn9226(m, b+704, b+352, 118)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	goto m
C:
	if A == 0 {
		goto i
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	cb = Fn10003(m, b+368)
	a = m.M
	if cb != 0 {
		goto m
	}
	goto i
n:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = S
	T = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = T
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	br = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bs
	Fn9292(m, b+688, b+336, b+320, b+304)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto D
f:
	W = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	goto G
u:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = V
	goto f
F:
	ck = *(*int32)(unsafe.Add(a, uint32(f+E)))
	if ck != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
E:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = t
	if U != 72 {
		goto o
	}
	F = f + base.I32_trunc_sat_f64_u(t)
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if ch == 0 {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ci == 0 {
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+cj)))
	if g == 0 {
		goto u
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
		goto f
	}
	if g&4398046511104 != 0 {
		aj = b + 688
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
V:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(E)
	goto h
H:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bD
	Fn9072(m, b+704, b+224)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto I
J:
	if !(85 <= uint32(l)) {
		n = 2
		goto k
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto k
	}
	if l == 90 {
		goto W
	}
	al = 8
X:
	if l == 89 {
		goto Y
	}
	am = al
Z:
	n = am
	goto k
W:
	al = 4
	goto X
Y:
	am = 2
	goto Z
q:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aa
	}
	an = 2147483647
ab:
	if base.F64_ne(h, h) != 0 {
		goto ac
	}
	ao = an
ad:
	H = ao
	goto L
K:
	if G*n+q <= r {
		ap = G
		goto M
	}
	e = u
	goto d
aa:
	an = -2147483648
	goto ab
ac:
	ao = 0
	goto ad
r:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ae
	}
	aq = 2147483647
af:
	if base.F64_ne(e, e) != 0 {
		goto ag
	}
	ar = aq
ah:
	I = ar
	goto p
ae:
	aq = -2147483648
	goto af
ag:
	ar = 0
	goto ah
s:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	ac = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	Fn9290(m, b+688, b+192, b+176)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto N
O:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	Fn9062(m, b+704, b+160)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+704))
	i = cJ
	goto P
R:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	at = b + 688
	s = b + 144
	ct = m.G0
	o = ct - 16
	m.G0 = o
	w = *(*float64)(unsafe.Add(a, uint32(b+128)))
	k = base.F64_add(w, float64(1))
	cL = *(*float64)(unsafe.Add(a, uint32(b+112)))
	if base.F64_eq(cL, float64(0)) != 0 {
		y = k
		goto l
	}
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	cM = *(*float64)(unsafe.Add(a, uint32(s)))
	av = base.I32_trunc_sat_f64_u(cM)
	aw = *(*int32)(unsafe.Add(a, uint32(au+av)))
	if aw != -1 {
		ax = aw
		goto ai
	}
	bS = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bT
	cu = Fn9182(m, o)
	a = m.M
	ax = cu
ai:
	if base.F64_ge(k, base.F64_convert_i32_s(ax)) != 0 {
		y = k
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cv != 67 {
		y = k
		goto l
	}
	x = base.F64_add(base.F64_add(w, w), base.F64_convert_i32_u(av))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto v
	}
	ay = base.I32_trunc_sat_f64_s(x)
aj:
	az = au + ay
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(az)+6)))
	if uint32((cx+8192)&65535) < 64512 {
		goto ak
	}
	aM = base.F64_add(w, float64(2))
al:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(az)+4)))
	if cy&64512 != 55296 {
		goto am
	}
	aN = aM
an:
	y = aN
l:
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(at))) = y
	m.G0 = o + 16
	goto S
v:
	cw = Fn10005(m, x)
	a = m.M
	ay = cw
	goto aj
ak:
	aM = k
	goto al
am:
	aN = k
	goto an
b:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = af
	ag = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ag
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	bX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	Fn9292(m, b+688, b+96, b+80, b+64)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto j
t:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ao
	}
	aB = 2147483647
ap:
	if base.F64_ne(c, c) != 0 {
		goto aq
	}
	aC = aB
ar:
	aD = aC
	goto U
ao:
	aB = -2147483648
	goto ap
aq:
	aC = 0
	goto ar
}
func Fn9069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, aT, aU, aV, aW, N, aX, aY, aZ, O, P, a0, a1, Q, a2, a3 int64
	var a4, a5, a6, R, a7, a8, a9, ba, bb, bc, bd, S, be, bf, bg, bh int64
	var bi, bj, bk, bl, T, U, bm, bn, s, t, bo, bp, bq, br, n, V int64
	var q, W, X, Y, bs, bt, bu, bv, bw, bx, by, Z, aa, bz, bA, ab int64
	var ac, bB, bC, ad, u, ae, af, ag, ah, ai, bD, bE, aj, ak, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, al, bN, bO, bP, am, an, bQ, bR, bS, bT int64
	var bU int64
	var bV, b, bW, e, ao, ap, v, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, aq, ar, o, b8, as, at, au, b9, ca, w, x, y, z, cb int32
	var cc, p, r, cd, c, av, ce, cf, cg, ch, ci, A, B, aw, ax, ay int32
	var cj, ck, cl, cm, C, az, cn, aA, D, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, aB, cz, aC, cA, aD, aE, E, cB int32
	var cC, cD, cE, j, F, aF, aG, h, cF, cG, k, G, aH, aI, l, f float64
	var H, I, J, aJ, K, aK, cH, aL, cI, i, cJ, cK, aM, cL, cM, aN float64
	var aO, aP, aQ, aR, L, aS, g, cN float64
	d = 0
	bV = m.G0
	b = bV - 864
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bW != 13 {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	cC = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = base.I32_trunc_sat_f64_u(cC)
	ap = e + ao
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	if v <= -1 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bX != 1 {
		goto r
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = cD
s:
	F = float64(0)
	if base.F64_gt(j, F)|base.F64_lt(j, F) != 1 {
		h = F
		goto d
	}
	if base.F64_ne(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	h = j
d:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = h
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bZ != 0 {
		goto u
	}
	l = base.F64_convert_i32_u(v)
c:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = l
	f = base.F64_convert_i32_u(v)
	if base.F64_lt(h, float64(0)) == 0 {
		I = h
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	H = base.F64_add(h, f)
	*(*float64)(unsafe.Add(a, uint32(l2))) = H
	if base.F64_lt(H, float64(0)) == 0 {
		I = H
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	I = float64(0)
g:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	b2 = Fn10148(m, b+576, b+560)
	a = m.M
	if b2 != 1 {
		J = I
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = f
	J = f
v:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = P
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	b3 = Fn10148(m, b+544, b+528)
	a = m.M
	if b3 != -1 {
		K = l
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = f
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	Fn10147(m, b+832, b+512, b+496)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a6
	aJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_lt(aJ, float64(0)) == 0 {
		K = aJ
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	K = float64(0)
h:
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = f
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	b4 = Fn10148(m, b+480, b+464)
	a = m.M
	if b4 != 1 {
		aK = K
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = f
	aK = f
w:
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	b5 = Fn10148(m, b+448, b+432)
	a = m.M
	if b5 != 1 {
		goto x
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(S) != 4 {
		goto y
	}
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	Fn9070(m, b+816, 1, b+400, b+384)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
z:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bl
	cI = *(*float64)(unsafe.Add(a, uint32(b)+832))
	i = cI
A:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto i
	}
	o = base.I32_trunc_sat_f64_s(i)
B:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = T
	U = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = U
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	Fn9303(m, b+800, b+368, b+352, -1793307432)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = s
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	as = base.I32_trunc_sat_f64_u(cJ)
	at = 1
	t = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	if t != s {
		goto j
	}
	if as != 0 {
		goto j
	}
	x = 0
	y = 0
	z = at
k:
	if z|x&base.B2i32(y == 87752) == 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_s(o)
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	W = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = X
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bs
	cb = Fn8868(m, b+304, b+288, b+272)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 13
	aM = base.F64_convert_i32_s(cb)
	*(*float64)(unsafe.Add(a, uint32(l0))) = aM
	aQ = aM
D:
	aC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aC <= -1 {
		goto E
	}
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = al
	aR = base.F64_convert_i32_u(aC)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aR
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	cA = Fn10148(m, b+48, b+32)
	a = m.M
	if cA != -1 {
		goto l
	}
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	L = base.F64_sub(aR, J)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = L
	aS = base.F64_convert_i32_s(o)
	if base.F64_lt(L, aS) != 0 {
		goto F
	}
	g = aS
G:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = g
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto m
	}
	E = base.I32_trunc_sat_f64_s(g)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ao + 8)
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	Fn10147(m, b+848, b+16, b)
	a = m.M
	bT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bU
	if E == 0 {
		goto l
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+832))
	base.MemoryCopy(m, e+base.I32_trunc_sat_f64_u(aQ)+8, e+base.I32_trunc_sat_f64_u(cN), E)
l:
	m.G0 = b + 864
	return
n:
	if o <= aB {
		aQ = aN
		goto D
	}
	Fn10017(m, 42, 61512)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	aB = cy
	goto n
I:
	Fn10017(m, 42, 61392)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn10017(m, 42, 61336)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 61280)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 61232)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 61112)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 61048)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 60976)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aU
	Fn9062(m, b+848, b+608)
	a = m.M
	bY = m.ExcPending
	if bY == 0 {
		cE = *(*float64)(unsafe.Add(a, uint32(b)+848))
		j = cE
		goto s
	}
a:
	return
t:
	aF = float64(0)
	aG = base.F64_trunc(j)
	if base.F64_eq(aG, aF) != 0 {
		h = aF
		goto d
	}
	h = aG
	goto d
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 != 1 {
		goto M
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l3)))
	k = cF
N:
	G = float64(0)
	if base.F64_gt(k, G)|base.F64_lt(k, G) != 1 {
		l = G
		goto c
	}
	if base.F64_ne(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto O
	}
	l = k
	goto c
M:
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aW
	Fn9062(m, b+848, b+592)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+848))
	k = cG
	goto N
O:
	aH = float64(0)
	aI = base.F64_trunc(k)
	if base.F64_eq(aI, aH) != 0 {
		l = aH
		goto c
	}
	l = aI
	goto c
x:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 0
	i = float64(0)
	goto A
y:
	if S == 1 {
		aL = aK
		goto P
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bj
	Fn9067(m, b+848, b+416)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aL = cH
P:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_sub(aL, J)
	goto z
i:
	if base.F64_lt(i, float64(0)) != 0 {
		goto Q
	}
	aq = 2147483647
R:
	if base.F64_ne(i, i) != 0 {
		goto S
	}
	ar = aq
T:
	o = ar
	goto B
Q:
	aq = -2147483648
	goto R
S:
	ar = 0
	goto T
j:
	au = base.I32_wrap_i64(t)
	if au&-129 == 67 {
		goto e
	}
	if au < 6 {
		goto e
	}
	if base.B2i32(t == 7)&base.B2i32(as == 0) != 0 {
		goto e
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	b9 = 0
	bq = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = br
	Fn9290(m, b+848, b+336, b+320)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = n
	V = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	cK = *(*float64)(unsafe.Add(a, uint32(b)+784))
	w = base.I32_trunc_sat_f64_u(cK)
	if n == 0 {
		x = b9
		y = w
		z = at
		goto k
	}
	x = base.B2i32(base.I32_wrap_i64(n) == 6)
	y = w
	z = base.B2i32(n == 7) & base.B2i32(w == 0)
	goto k
C:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	p = b + 848
	r = b + 256
	cd = m.G0
	c = cd - 48
	m.G0 = c
	av = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if av == 6 {
		goto U
	}
	if av != 33 {
		goto V
	}
	bv = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bw
	Fn8721(m, c+32, c+16)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = by
	Fn8779(m, p, c)
	a = m.M
o:
	m.G0 = c + 48
	cM = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_eq(cM, float64(0)) != 0 {
		goto L
	}
	ch = 7
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	A = Fn10049(m, ci, ch)
	a = m.M
	B = e + A
	*(*int64)(unsafe.Add(a, uint32(B))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	aw = A + 16
	ax = 2147483647
	if uint32(aw) < uint32(ax) {
		goto W
	}
	ay = ax
X:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ay
	Z = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(A)
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	Fn9303(m, b+848, b+240, b+224, 132808088)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ac
	bB = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	Fn9306(m, b+848, b+208, b+192)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ad = base.I64_reinterpret_f64(base.F64_convert_i32_s(o))
	if 18444492273895866367 < uint64(ad) {
		goto Y
	}
	u = ad
Z:
	if u == 0 {
		goto aa
	}
	ae = u
ab:
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))) = 2
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))) = 9012490654449665
	af = 4701760622314913792
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = af
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn9894(m, l0, b+176, b+160, b+144, b+128)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cm != 13 {
		goto K
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l0)))
	C = e + base.I32_trunc_sat_f64_u(aN)
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	if az <= -1 {
		goto J
	}
	cn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if cn&2147483647 == 2147483646 {
		goto I
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l0)))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ak != 1 {
		goto ac
	}
	if aj != 1 {
		goto b
	}
	if base.F64_ne(aO, aP) != 0 {
		goto b
	}
f:
	Fn10017(m, 42, 61456)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	cL = *(*float64)(unsafe.Add(a, uint32(r)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+base.I32_trunc_sat_f64_u(cL))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(int32(uint32(cg)>>4) & 1)
	goto o
V:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto o
W:
	ay = aw
	goto X
Y:
	u = 9221120237041090560
	goto Z
aa:
	ae = -2243003720663040
	goto ab
ac:
	aA = base.I32_wrap_i64(aj)
	D = base.I32_wrap_i64(ak)
	if D&-129 != 67 {
		goto ad
	}
	if aA&-129 == 67 {
		goto ae
	}
ad:
	if D != aA {
		aB = az
		goto n
	}
	if D != 4 {
		goto af
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	co = Fn10146(m, b+112, b+96)
	a = m.M
	if co != 0 {
		goto b
	}
	goto f
af:
	if base.I32_trunc_sat_f64_u(aO) != base.I32_trunc_sat_f64_u(aP) {
		goto b
	}
	goto f
ae:
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	cp = Fn10130(m, b+80, b+64)
	a = m.M
	if cp != 0 {
		goto f
	}
	goto b
E:
	Fn10017(m, 42, 61048)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	g = L
	goto G
m:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ag
	}
	aD = 2147483647
ah:
	if base.F64_ne(g, g) != 0 {
		goto ai
	}
	aE = aD
aj:
	E = aE
	goto H
ag:
	aD = -2147483648
	goto ah
ai:
	aE = 0
	goto aj
}
